// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/polarsource/polar-go/models/components"
)

// polar-go v0.16.0 does not model max_redemptions_per_customer. Keep its
// polymorphic discount models and add only the missing request/response field.
type discountHTTP struct{ *polarHTTP }

func (c *discountHTTP) get(ctx context.Context, id string) (*timestampedDiscount, error) {
	return c.request(ctx, http.MethodGet, id, nil, types.Int64Null())
}

func (c *discountHTTP) create(ctx context.Context, body components.DiscountCreate, limit types.Int64) (*timestampedDiscount, error) {
	return c.request(ctx, http.MethodPost, "", body, limit)
}

func (c *discountHTTP) update(ctx context.Context, id string, body components.DiscountUpdate, limit types.Int64) (*timestampedDiscount, error) {
	return c.request(ctx, http.MethodPatch, id, body, limit)
}

func (c *discountHTTP) request(ctx context.Context, method, id string, body any, limit types.Int64) (*timestampedDiscount, error) {
	endpointURL := "/v1/discounts/"
	if id != "" {
		endpointURL += url.PathEscape(id)
	}

	if body != nil {
		var fields map[string]json.RawMessage
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encoding discount request: %w", err)
		}
		if err := json.Unmarshal(encoded, &fields); err != nil {
			return nil, fmt.Errorf("decoding discount request fields: %w", err)
		}
		// PATCH must send null when a configured per-customer limit is removed.
		// All other fields retain the SDK's existing omission semantics.
		if method == http.MethodPatch || !limit.IsNull() {
			value, err := json.Marshal(limit.ValueInt64Pointer())
			if err != nil {
				return nil, fmt.Errorf("encoding per-customer redemption limit: %w", err)
			}
			fields["max_redemptions_per_customer"] = value
		}
		body = fields
	}
	var raw json.RawMessage
	if err := c.requestJSON(ctx, method, endpointURL, body, &raw); err != nil {
		return nil, err
	}
	var discount components.Discount
	if err := json.Unmarshal(raw, &discount); err != nil {
		return nil, fmt.Errorf("decoding discount response: %w", err)
	}
	var extra struct {
		MaxRedemptionsPerCustomer *int64 `json:"max_redemptions_per_customer"`
	}
	if err := json.Unmarshal(raw, &extra); err != nil {
		return nil, fmt.Errorf("decoding per-customer redemption limit: %w", err)
	}
	return &timestampedDiscount{Discount: &discount, MaxRedemptionsPerCustomer: extra.MaxRedemptionsPerCustomer}, nil
}
