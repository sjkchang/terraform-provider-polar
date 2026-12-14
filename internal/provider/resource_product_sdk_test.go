// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/polarsource/polar-go/models/components"
)

func typesStringNull() types.String { return types.StringNull() }

func TestNumericStringsEqual(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"0.5", "0.50", true},
		{"0.5", "0.500000000000", true},
		{"1", "1.0", true},
		{"100", "100", true},
		{"0.50", "0.50", true},
		{"0.5", "0.6", false},
		{"1", "2", false},
		{"abc", "0.5", false},
		{"0.5", "abc", false},
		{"", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.a+"_vs_"+tt.b, func(t *testing.T) {
			got := numericStringsEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("numericStringsEqual(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestNormalizeDecimalString(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"0.500000000000", "0.5"},
		{"0.50", "0.5"},
		{"1.0", "1"},
		{"100", "100"},
		{"0.123456789", "0.123456789"},
		{"abc", "abc"}, // non-numeric passes through unchanged
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := normalizeDecimalString(tt.input)
			if got != tt.want {
				t.Errorf("normalizeDecimalString(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// meteredPrice builds a metered_unit PriceModel for testing.
func meteredPrice(meterID, unitAmount string) PriceModel {
	return PriceModel{
		AmountType:    types.StringValue("metered_unit"),
		MeterID:       types.StringValue(meterID),
		UnitAmount:    types.StringValue(unitAmount),
		PriceCurrency: types.StringNull(),
		PriceAmount:   types.Int64Null(),
		MinimumAmount: types.Int64Null(),
		MaximumAmount: types.Int64Null(),
		PresetAmount:  types.Int64Null(),
		CapAmount:     types.Int64Null(),
	}
}

func TestPreserveUnitAmountFormatting(t *testing.T) {
	tests := []struct {
		name       string
		current    string
		prior      string
		wantResult string
	}{
		{
			name:       "preserves user formatting when numerically equal",
			current:    "0.5",
			prior:      "0.50",
			wantResult: "0.50",
		},
		{
			name:       "keeps current when numerically different",
			current:    "0.6",
			prior:      "0.50",
			wantResult: "0.6",
		},
		{
			name:       "identical values unchanged",
			current:    "0.5",
			prior:      "0.5",
			wantResult: "0.5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prices := []PriceModel{meteredPrice("m1", tt.current)}
			priors := []PriceModel{meteredPrice("m1", tt.prior)}
			preservePriceFormatting(prices, priors)
			got := prices[0].UnitAmount.ValueString()
			if got != tt.wantResult {
				t.Errorf("got %q, want %q", got, tt.wantResult)
			}
		})
	}
}

func TestPreserveUnitAmountFormatting_nullHandling(t *testing.T) {
	// Non-metered prices have null UnitAmount — should not panic
	prices := []PriceModel{{
		AmountType: types.StringValue("free"),
		UnitAmount: typesStringNull(),
	}}
	priors := []PriceModel{{
		AmountType: types.StringValue("free"),
		UnitAmount: typesStringNull(),
	}}
	preservePriceFormatting(prices, priors)

	if !prices[0].UnitAmount.IsNull() {
		t.Error("expected null to remain null")
	}
}

func TestPreserveUnitAmountFormatting_lengthMismatch(t *testing.T) {
	// Fewer priors than current — extra price should be untouched
	prices := []PriceModel{
		meteredPrice("m1", "0.5"),
		meteredPrice("m2", "1.0"),
	}
	priors := []PriceModel{
		meteredPrice("m1", "0.50"),
	}
	preservePriceFormatting(prices, priors)

	if prices[0].UnitAmount.ValueString() != "0.50" {
		t.Errorf("first price: got %q, want %q", prices[0].UnitAmount.ValueString(), "0.50")
	}
	if prices[1].UnitAmount.ValueString() != "1.0" {
		t.Errorf("second price: got %q, want %q (should be untouched)", prices[1].UnitAmount.ValueString(), "1.0")
	}
}

func TestPreserveUnitAmountFormatting_reorder(t *testing.T) {
	// Prices reordered vs prior state — should match by content, not index
	prices := []PriceModel{
		meteredPrice("m2", "1"),
		meteredPrice("m1", "0.5"),
	}
	priors := []PriceModel{
		meteredPrice("m1", "0.50"),
		meteredPrice("m2", "1.00"),
	}
	preservePriceFormatting(prices, priors)

	if got := prices[0].UnitAmount.ValueString(); got != "1.00" {
		t.Errorf("first price (m2): got %q, want %q", got, "1.00")
	}
	if got := prices[1].UnitAmount.ValueString(); got != "0.50" {
		t.Errorf("second price (m1): got %q, want %q", got, "0.50")
	}
}

func TestFreePriceRoundTrip(t *testing.T) {
	free := nullPriceModel("free", types.StringNull())
	plan := []PriceModel{free}
	once, _ := pricesToOneTimeCreateSDK(plan)
	recurring, _ := pricesToRecurringCreateSDK(plan)
	update, _ := pricesToUpdateSDK(plan, nil)
	for name, prices := range map[string]any{"one-time": once, "recurring": recurring, "update": update} {
		raw, err := json.Marshal(prices)
		if err != nil {
			t.Fatal(err)
		}
		var got []struct {
			Type   string `json:"amount_type"`
			Amount *int64 `json:"price_amount"`
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Type != "fixed" || got[0].Amount == nil || *got[0].Amount != 0 {
			t.Errorf("%s: expected fixed zero, got %s", name, raw)
		}
	}
	zero := nullPriceModel("fixed", types.StringValue("usd"))
	zero.PriceAmount = types.Int64Value(0)
	if !pricesMatch(free, zero) {
		t.Error("update would replace the existing zero price")
	}
	paid := zero
	paid.PriceAmount = types.Int64Value(100)
	for _, tc := range []struct{ prior, api, want PriceModel }{
		{free, zero, free}, {zero, zero, zero}, {free, paid, paid},
	} {
		prices := []PriceModel{tc.api}
		preservePriceFormatting(prices, []PriceModel{tc.prior})
		got := prices[0]
		if !got.AmountType.Equal(tc.want.AmountType) || !got.PriceAmount.Equal(tc.want.PriceAmount) {
			t.Errorf("prior %s, API %s: got %s %s", tc.prior.AmountType, tc.api.PriceAmount, got.AmountType, got.PriceAmount)
		}
	}
}

func TestProductVisibilityRoundTrip(t *testing.T) {
	for _, visibility := range []string{"public", "private", "draft"} {
		t.Run(visibility, func(t *testing.T) {
			model := ProductResourceModel{
				Name:              types.StringValue("Subscription"),
				RecurringInterval: types.StringValue("month"),
				Visibility:        types.StringValue(visibility),
			}
			created, createDiags := buildProductCreateRequest(t.Context(), &model)
			if createDiags.HasError() {
				t.Fatal(createDiags)
			}
			if got := created.ProductCreateRecurring.Visibility; got == nil || string(*got) != visibility {
				t.Fatalf("create visibility = %v, want %s", got, visibility)
			}

			updated, updateDiags := buildProductUpdateRequest(t.Context(), &model, nil)
			if updateDiags.HasError() {
				t.Fatal(updateDiags)
			}
			if got := updated.Visibility; got == nil || string(*got) != visibility {
				t.Fatalf("update visibility = %v, want %s", got, visibility)
			}

			response := &components.Product{ID: "product-id", Name: "Subscription", Visibility: components.ProductVisibility(visibility)}
			var readDiags diag.Diagnostics
			mapProductResponseToState(t.Context(), response, &model, &readDiags)
			if readDiags.HasError() || model.Visibility.ValueString() != visibility {
				t.Fatalf("read visibility = %s, diagnostics = %v", model.Visibility.ValueString(), readDiags)
			}
		})
	}
}

func TestArchivedPricesExcluded(t *testing.T) {
	prices := []components.Prices{{ProductPrice: &components.ProductPrice{ProductPriceFixed: &components.ProductPriceFixed{ID: "old", IsArchived: true}}}}
	var diags diag.Diagnostics
	if got := sdkPricesToModel(prices, &diags); len(got) != 0 || diags.HasError() {
		t.Error("archived price leaked into state")
	}
	if got := extractExistingPrices(prices); len(got) != 0 {
		t.Error("archived price eligible for reuse")
	}
}

func TestFreeTaxAndRecurringCount(t *testing.T) {
	free := nullPriceModel("free", types.StringNull())
	free.TaxBehavior = types.StringValue("location")
	for _, count := range []types.Int64{types.Int64Unknown(), types.Int64Value(3)} {
		model := ProductResourceModel{RecurringInterval: types.StringValue("month"), RecurringIntervalCount: count, Prices: []PriceModel{free}}
		created, diags := buildProductCreateRequest(t.Context(), &model)
		if diags.HasError() {
			t.Fatal(diags)
		}
		rec := created.ProductCreateRecurring
		if count.IsUnknown() && rec.RecurringIntervalCount != nil || !count.IsUnknown() && (rec.RecurringIntervalCount == nil || *rec.RecurringIntervalCount != 3) {
			t.Fatalf("unexpected count for %s", count)
		}
		fixed := rec.Prices[0].ProductPriceFixedCreate
		if fixed == nil || fixed.TaxBehavior == nil || *fixed.TaxBehavior != "location" || fixed.PriceAmount != 0 {
			t.Fatal("expected free fixed price with location tax")
		}
	}
	if _, d := pricesToUpdateSDK(nil, []components.Prices{{}}); !d.HasError() {
		t.Fatal("unrecognized price must block updates")
	}
}
