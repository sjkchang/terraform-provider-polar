// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/polarsource/polar-go/models/components"
)

// polar-go v0.16.0 rejects webhook event names it does not know while decoding
// WebhookEndpoint. Use its request/response models, but decode only the events
// array as strings so newer Polar events survive a Terraform refresh.
// An alias prevents the SDK's endpoint UnmarshalJSON from invoking the strict
// WebhookEventType decoder. All other fields retain their SDK types.
type webhookEndpointFields components.WebhookEndpoint

type webhookEndpointHTTP struct{ *polarHTTP }

func (c *webhookEndpointHTTP) get(ctx context.Context, id string) (*components.WebhookEndpoint, error) {
	return c.request(ctx, http.MethodGet, id, nil)
}

func (c *webhookEndpointHTTP) create(ctx context.Context, body components.WebhookEndpointCreate) (*components.WebhookEndpoint, error) {
	return c.request(ctx, http.MethodPost, "", body)
}

func (c *webhookEndpointHTTP) update(ctx context.Context, id string, body components.WebhookEndpointUpdate) (*components.WebhookEndpoint, error) {
	return c.request(ctx, http.MethodPatch, id, body)
}

func (c *webhookEndpointHTTP) request(ctx context.Context, method, id string, body any) (*components.WebhookEndpoint, error) {
	path := "/v1/webhooks/endpoints"
	if id != "" {
		path += "/" + url.PathEscape(id)
	}
	var endpoint struct {
		webhookEndpointFields
		Events []string `json:"events"`
	}
	if err := c.requestJSON(ctx, method, path, body, &endpoint); err != nil {
		return nil, err
	}
	events := make([]components.WebhookEventType, len(endpoint.Events))
	for i, event := range endpoint.Events {
		events[i] = components.WebhookEventType(event)
	}
	result := components.WebhookEndpoint(endpoint.webhookEndpointFields)
	result.Events = events
	return &result, nil
}
