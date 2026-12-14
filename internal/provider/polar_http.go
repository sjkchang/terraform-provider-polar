// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/polarsource/polar-go/models/apierrors"
)

// polarHTTP handles API operations that the pinned SDK cannot represent.
type polarHTTP struct {
	baseURL string
	token   string
	client  *versionedClient
}

func (c *polarHTTP) requestJSON(ctx context.Context, method, path string, body, result any) error {
	endpointURL := strings.TrimRight(c.baseURL, "/") + path
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encoding Polar API request: %w", err)
		}
	}

	// Retry throttling and transient errors. A failed POST may already have
	// created a resource, so only replay a POST after an explicit rate limit.
	deadline := time.Now().Add(120 * time.Second)
	backoff := 500 * time.Millisecond
	for {
		req, err := http.NewRequestWithContext(ctx, method, endpointURL, bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.client.Do(req)
		if err != nil {
			return err
		}
		if retryableStatus(method, resp.StatusCode) && time.Now().Add(backoff).Before(deadline) {
			_, _ = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
			backoff = min(time.Duration(float64(backoff)*1.5), 30*time.Second)
			continue
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound && strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
			var notFound apierrors.ResourceNotFound
			if err := json.NewDecoder(resp.Body).Decode(&notFound); err != nil {
				return fmt.Errorf("decoding Polar API not-found response: %w", err)
			}
			return &notFound
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			message, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
			return apierrors.NewAPIError("Polar API request failed", resp.StatusCode, string(message), resp)
		}
		return json.NewDecoder(resp.Body).Decode(result)
	}
}

func retryableStatus(method string, status int) bool {
	switch status {
	case http.StatusTooManyRequests:
		return true
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return method != http.MethodPost
	default:
		return false
	}
}
