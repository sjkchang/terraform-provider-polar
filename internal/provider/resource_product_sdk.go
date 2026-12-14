// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/polarsource/polar-go/models/components"
)

// --- Build SDK Create request ---
// Products are polymorphic at two levels:
// 1. Recurring vs one-time (determined by recurring_interval being set)
// 2. Price type (fixed/free/custom/metered_unit per price entry)

func buildProductCreateRequest(ctx context.Context, data *ProductResourceModel) (*components.ProductCreate, diag.Diagnostics) {
	var diags diag.Diagnostics

	name := data.Name.ValueString()

	var description *string
	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		d := data.Description.ValueString()
		description = &d
	}

	var visibility *components.ProductVisibility
	if !data.Visibility.IsNull() && !data.Visibility.IsUnknown() {
		v := components.ProductVisibility(data.Visibility.ValueString())
		visibility = &v
	}

	var medias []string
	if !data.Medias.IsNull() && !data.Medias.IsUnknown() {
		d := data.Medias.ElementsAs(ctx, &medias, false)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}
	}

	if !data.RecurringInterval.IsNull() && !data.RecurringInterval.IsUnknown() {
		// Recurring product
		prices, d := pricesToRecurringCreateSDK(data.Prices)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}

		recurring := components.ProductCreateRecurring{

			Name:              name,
			Description:       description,
			Prices:            prices,
			Visibility:        visibility,
			RecurringInterval: components.SubscriptionRecurringInterval(data.RecurringInterval.ValueString()),
			Medias:            medias,
		}

		if !data.RecurringIntervalCount.IsUnknown() {
			recurring.RecurringIntervalCount = data.RecurringIntervalCount.ValueInt64Pointer()
		}
		if !data.TrialInterval.IsNull() {
			ti := components.TrialInterval(data.TrialInterval.ValueString())
			recurring.TrialInterval = &ti
		}
		if !data.TrialIntervalCount.IsNull() {
			tic := data.TrialIntervalCount.ValueInt64()
			recurring.TrialIntervalCount = &tic
		}

		if !data.MetadataJSON.IsNull() && !data.MetadataJSON.IsUnknown() {
			recurring.Metadata = productMetadataFromJSON[components.ProductCreateRecurringMetadata](data.MetadataJSON, &diags)
		} else if !data.Metadata.IsNull() && !data.Metadata.IsUnknown() {
			m, d := metadataToCreateSDK(ctx, data.Metadata, components.CreateProductCreateRecurringMetadataStr)
			diags.Append(d...)
			if diags.HasError() {
				return nil, diags
			}
			recurring.Metadata = m
		}

		result := components.CreateProductCreateProductCreateRecurring(recurring)
		return &result, diags
	}

	// One-time product
	prices, d := pricesToOneTimeCreateSDK(data.Prices)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}

	oneTime := components.ProductCreateOneTime{
		Name:        name,
		Visibility:  visibility,
		Description: description,
		Prices:      prices,
		Medias:      medias,
	}

	if !data.MetadataJSON.IsNull() && !data.MetadataJSON.IsUnknown() {
		oneTime.Metadata = productMetadataFromJSON[components.ProductCreateOneTimeMetadata](data.MetadataJSON, &diags)
	} else if !data.Metadata.IsNull() && !data.Metadata.IsUnknown() {
		m, d := metadataToCreateSDK(ctx, data.Metadata, components.CreateProductCreateOneTimeMetadataStr)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}
		oneTime.Metadata = m
	}

	result := components.CreateProductCreateProductCreateOneTime(oneTime)
	return &result, diags
}

// --- Build SDK Update request ---
// Updates receive the current prices from the API so we can match unchanged
// prices by value and send their existing IDs (avoids unnecessary recreation).

func buildProductUpdateRequest(ctx context.Context, data *ProductResourceModel, currentPrices []components.Prices) (*components.ProductUpdate, diag.Diagnostics) {
	var diags diag.Diagnostics

	name := data.Name.ValueString()
	update := components.ProductUpdate{
		Name: &name,
	}

	if !data.Description.IsNull() && !data.Description.IsUnknown() {
		d := data.Description.ValueString()
		update.Description = &d
	}
	if !data.Visibility.IsNull() && !data.Visibility.IsUnknown() {
		v := components.ProductVisibility(data.Visibility.ValueString())
		update.Visibility = &v
	}

	prices, d := pricesToUpdateSDK(data.Prices, currentPrices)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}
	update.Prices = prices

	if !data.MetadataJSON.IsNull() && !data.MetadataJSON.IsUnknown() {
		update.Metadata = productMetadataFromJSON[components.ProductUpdateMetadata](data.MetadataJSON, &diags)
	} else if !data.Metadata.IsNull() && !data.Metadata.IsUnknown() {
		m, d := metadataToCreateSDK(ctx, data.Metadata, components.CreateProductUpdateMetadataStr)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}
		update.Metadata = m
	}

	if !data.Medias.IsNull() && !data.Medias.IsUnknown() {
		var medias []string
		d := data.Medias.ElementsAs(ctx, &medias, false)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}
		update.Medias = medias
	}

	if !data.TrialInterval.IsNull() {
		ti := components.TrialInterval(data.TrialInterval.ValueString())
		update.TrialInterval = &ti
	}
	if !data.TrialIntervalCount.IsNull() {
		tic := data.TrialIntervalCount.ValueInt64()
		update.TrialIntervalCount = &tic
	}

	isArchived := data.IsArchived.ValueBool()
	update.IsArchived = &isArchived

	return &update, diags
}

// --- Map SDK response to Terraform state ---

// mapProductResponseToState converts the full product API response into the TF model.
func mapProductResponseToState(ctx context.Context, product *components.Product, data *ProductResourceModel, diags *diag.Diagnostics) {
	data.ID = types.StringValue(product.ID)
	data.Name = types.StringValue(product.Name)
	data.IsArchived = types.BoolValue(product.IsArchived)
	data.Visibility = types.StringValue(string(product.Visibility))
	data.RecurringIntervalCount = optionalInt64Value(product.RecurringIntervalCount)
	data.Description = optionalStringValue(product.Description)

	if product.RecurringInterval != nil {
		data.RecurringInterval = types.StringValue(string(*product.RecurringInterval))
	} else {
		data.RecurringInterval = types.StringNull()
	}

	if product.TrialInterval != nil {
		data.TrialInterval = types.StringValue(string(*product.TrialInterval))
	} else {
		data.TrialInterval = types.StringNull()
	}
	data.TrialIntervalCount = optionalInt64Value(product.TrialIntervalCount)

	// Map prices
	data.Prices = sdkPricesToModel(product.Prices, diags)

	// Expose both representations, including on import.
	data.MetadataJSON = productMetadataJSON(product.Metadata, data.MetadataJSON, diags)
	// Map metadata
	data.Metadata = sdkMetadataToMap(ctx, product.Metadata, func(v components.MetadataOutputType) metadataFields {
		return metadataFields{Str: v.Str, Integer: v.Integer, Number: v.Number, Boolean: v.Boolean}
	}, diags)

	// Map benefit_ids — only if the user opted into TF-managed benefits (non-null).
	// If benefit_ids was omitted from config, we leave it null so Terraform
	// doesn't try to manage benefits that were attached via the dashboard.
	if !data.BenefitIDs.IsNull() {
		ids := make([]string, 0, len(product.Benefits))
		for _, b := range product.Benefits {
			if id := benefitID(b); id != "" {
				ids = append(ids, id)
			}
		}
		benefitSet, d := types.SetValueFrom(ctx, types.StringType, ids)
		diags.Append(d...)
		data.BenefitIDs = benefitSet
	}

	// Map medias — only if the user opted into TF-managed medias (non-null).
	// Same pattern as benefit_ids: if omitted from config, leave null to avoid
	// oscillation between null and [] on every plan.
	if !data.Medias.IsNull() {
		mediaIDs := make([]string, len(product.Medias))
		for i, m := range product.Medias {
			mediaIDs[i] = m.ID
		}
		mediaList, d := types.ListValueFrom(ctx, types.StringType, mediaIDs)
		diags.Append(d...)
		data.Medias = mediaList
	}
}

// --- Price conversion helpers ---

func optionalCurrency(p PriceModel) *components.PresentmentCurrency {
	if !p.PriceCurrency.IsNull() && !p.PriceCurrency.IsUnknown() {
		c := components.PresentmentCurrency(p.PriceCurrency.ValueString())
		return &c
	}
	return nil
}

func buildFixedPriceCreate(p PriceModel) components.ProductPriceFixedCreate {
	// Polar represents free prices as fixed prices of zero.
	if p.AmountType.ValueString() == "free" {
		return components.ProductPriceFixedCreate{PriceAmount: 0, TaxBehavior: optionalTaxBehavior(p)}
	}
	return components.ProductPriceFixedCreate{
		PriceAmount:   p.PriceAmount.ValueInt64(),
		PriceCurrency: optionalCurrency(p),
		TaxBehavior:   optionalTaxBehavior(p),
	}
}

func buildCustomPriceCreate(p PriceModel) components.ProductPriceCustomCreate {
	create := components.ProductPriceCustomCreate{
		PriceCurrency: optionalCurrency(p),
		TaxBehavior:   optionalTaxBehavior(p),
	}
	if !p.MinimumAmount.IsNull() {
		v := p.MinimumAmount.ValueInt64()
		create.MinimumAmount = &v
	}
	if !p.MaximumAmount.IsNull() {
		v := p.MaximumAmount.ValueInt64()
		create.MaximumAmount = &v
	}
	if !p.PresetAmount.IsNull() {
		v := p.PresetAmount.ValueInt64()
		create.PresetAmount = &v
	}
	return create
}

func buildMeteredUnitPriceCreate(p PriceModel) components.ProductPriceMeteredUnitCreate {
	create := components.ProductPriceMeteredUnitCreate{
		MeterID:       p.MeterID.ValueString(),
		UnitAmount:    components.CreateUnitAmountStr(p.UnitAmount.ValueString()),
		PriceCurrency: optionalCurrency(p),
		TaxBehavior:   optionalTaxBehavior(p),
	}
	if !p.CapAmount.IsNull() {
		v := p.CapAmount.ValueInt64()
		create.CapAmount = &v
	}
	return create
}

func buildSeatBasedPriceCreate(p PriceModel) components.ProductPriceSeatBasedCreate {
	tiers := make([]components.ProductPriceSeatTier, len(p.SeatTiers))
	for i, t := range p.SeatTiers {
		tier := components.ProductPriceSeatTier{
			MinSeats:     t.MinSeats.ValueInt64(),
			PricePerSeat: t.PricePerSeat.ValueInt64(),
		}
		if !t.MaxSeats.IsNull() {
			v := t.MaxSeats.ValueInt64()
			tier.MaxSeats = &v
		}
		tiers[i] = tier
	}
	return components.ProductPriceSeatBasedCreate{
		PriceCurrency: optionalCurrency(p),
		TaxBehavior:   optionalTaxBehavior(p),
		SeatTiers:     components.ProductPriceSeatTiersInput{Tiers: tiers},
	}
}

func pricesToRecurringCreateSDK(prices []PriceModel) ([]components.ProductCreateRecurringPrices, diag.Diagnostics) {
	var diags diag.Diagnostics
	result := make([]components.ProductCreateRecurringPrices, len(prices))
	for i, p := range prices {
		switch p.AmountType.ValueString() {
		case "fixed", "free":
			result[i] = components.CreateProductCreateRecurringPricesFixed(buildFixedPriceCreate(p))
		case "custom":
			result[i] = components.CreateProductCreateRecurringPricesCustom(buildCustomPriceCreate(p))
		case "metered_unit":
			result[i] = components.CreateProductCreateRecurringPricesMeteredUnit(buildMeteredUnitPriceCreate(p))
		case "seat_based":
			result[i] = components.CreateProductCreateRecurringPricesSeatBased(buildSeatBasedPriceCreate(p))
		default:
			diags.AddError("Unsupported price type", "Price amount_type must be one of: fixed, free, custom, metered_unit, seat_based.")
			return nil, diags
		}
	}
	return result, diags
}

func pricesToOneTimeCreateSDK(prices []PriceModel) ([]components.ProductCreateOneTimePrices, diag.Diagnostics) {
	var diags diag.Diagnostics
	result := make([]components.ProductCreateOneTimePrices, len(prices))
	for i, p := range prices {
		switch p.AmountType.ValueString() {
		case "fixed", "free":
			result[i] = components.CreateProductCreateOneTimePricesFixed(buildFixedPriceCreate(p))
		case "custom":
			result[i] = components.CreateProductCreateOneTimePricesCustom(buildCustomPriceCreate(p))
		case "metered_unit":
			result[i] = components.CreateProductCreateOneTimePricesMeteredUnit(buildMeteredUnitPriceCreate(p))
		case "seat_based":
			result[i] = components.CreateProductCreateOneTimePricesSeatBased(buildSeatBasedPriceCreate(p))
		default:
			diags.AddError("Unsupported price type", "Price amount_type must be one of: fixed, free, custom, metered_unit, seat_based.")
			return nil, diags
		}
	}
	return result, diags
}

// --- Existing price matching for updates ---
// When updating a product, Polar expects either an existing price ID (to keep it)
// or a new price definition (to create it). We match planned prices against
// current API prices by value to determine which can be reused.

type existingPrice struct {
	id   string
	data PriceModel
	used bool // prevents the same API price from being matched twice
}

// extractExistingPrices converts the API price response into matchable structs.
func extractExistingPrices(apiPrices []components.Prices) []*existingPrice {
	var result []*existingPrice
	for _, p := range apiPrices {
		if priceArchived(p.ProductPrice) {
			continue
		}
		if p.ProductPrice == nil {
			continue
		}
		model := sdkProductPriceToModel(p.ProductPrice)
		if model == nil {
			continue
		}
		var id string
		switch {
		case p.ProductPrice.ProductPriceFixed != nil:
			id = p.ProductPrice.ProductPriceFixed.ID
		case p.ProductPrice.ProductPriceFree != nil:
			id = p.ProductPrice.ProductPriceFree.ID
		case p.ProductPrice.ProductPriceCustom != nil:
			id = p.ProductPrice.ProductPriceCustom.ID
		case p.ProductPrice.ProductPriceMeteredUnit != nil:
			id = p.ProductPrice.ProductPriceMeteredUnit.ID
		case p.ProductPrice.ProductPriceSeatBased != nil:
			id = p.ProductPrice.ProductPriceSeatBased.ID
		}
		result = append(result, &existingPrice{id: id, data: *model})
	}
	return result
}

// pricesMatch compares the user-specified fields of two price models.
func pricesMatch(planned, existing PriceModel) bool {
	if !planned.TaxBehavior.IsNull() && !planned.TaxBehavior.IsUnknown() && !planned.TaxBehavior.Equal(existing.TaxBehavior) {
		return false
	}
	if !planned.PriceCurrency.IsNull() && !planned.PriceCurrency.IsUnknown() && !planned.PriceCurrency.Equal(existing.PriceCurrency) {
		return false
	}
	if planned.AmountType.ValueString() == "free" && existing.AmountType.ValueString() == "fixed" {
		return existing.PriceAmount.Equal(types.Int64Value(0))
	}
	if planned.AmountType.ValueString() != existing.AmountType.ValueString() {
		return false
	}
	switch planned.AmountType.ValueString() {
	case "fixed":
		return planned.PriceAmount.Equal(existing.PriceAmount)
	case "free":
		return true
	case "custom":
		return optionalInt64Equal(planned.MinimumAmount, existing.MinimumAmount) &&
			optionalInt64Equal(planned.MaximumAmount, existing.MaximumAmount) &&
			optionalInt64Equal(planned.PresetAmount, existing.PresetAmount)
	case "metered_unit":
		if planned.MeterID.ValueString() != existing.MeterID.ValueString() {
			return false
		}
		if !numericStringsEqual(planned.UnitAmount.ValueString(), existing.UnitAmount.ValueString()) {
			return false
		}
		return optionalInt64Equal(planned.CapAmount, existing.CapAmount)
	case "seat_based":
		if len(planned.SeatTiers) != len(existing.SeatTiers) {
			return false
		}
		for i := range planned.SeatTiers {
			if planned.SeatTiers[i].MinSeats.ValueInt64() != existing.SeatTiers[i].MinSeats.ValueInt64() {
				return false
			}
			if !optionalInt64Equal(planned.SeatTiers[i].MaxSeats, existing.SeatTiers[i].MaxSeats) {
				return false
			}
			if planned.SeatTiers[i].PricePerSeat.ValueInt64() != existing.SeatTiers[i].PricePerSeat.ValueInt64() {
				return false
			}
		}
		return true
	}
	return false
}

func optionalInt64Equal(a, b types.Int64) bool {
	if a.IsNull() && b.IsNull() {
		return true
	}
	if a.IsNull() != b.IsNull() {
		return false
	}
	return a.ValueInt64() == b.ValueInt64()
}

// pricesToUpdateSDK builds the update price list. For each planned price:
// 1. Try to find an existing API price with matching values → reuse its ID
// 2. If no match → create a new price definition.
func pricesToUpdateSDK(planned []PriceModel, currentPrices []components.Prices) ([]components.ProductUpdatePrices, diag.Diagnostics) {
	var diags diag.Diagnostics
	for _, current := range currentPrices {
		if current.ProductPrice == nil || sdkProductPriceToModel(current.ProductPrice) == nil {
			diags.AddError("Unsupported product price", "Cannot safely update a product with unrecognized prices.")
			return nil, diags
		}
	}
	existing := extractExistingPrices(currentPrices)
	result := make([]components.ProductUpdatePrices, len(planned))

	for i, p := range planned {
		// Try to reuse an existing price if values match.
		var matched bool
		for _, ep := range existing {
			if !ep.used && pricesMatch(p, ep.data) {
				ep.used = true
				result[i] = components.CreateProductUpdatePricesExistingProductPrice(
					components.ExistingProductPrice{ID: ep.id},
				)
				matched = true
				break
			}
		}
		if matched {
			continue
		}

		// Create new price
		switch p.AmountType.ValueString() {
		case "fixed", "free":
			result[i] = components.CreateProductUpdatePricesTwo(
				components.CreateTwoFixed(buildFixedPriceCreate(p)),
			)
		case "custom":
			result[i] = components.CreateProductUpdatePricesTwo(
				components.CreateTwoCustom(buildCustomPriceCreate(p)),
			)
		case "metered_unit":
			result[i] = components.CreateProductUpdatePricesTwo(
				components.CreateTwoMeteredUnit(buildMeteredUnitPriceCreate(p)),
			)
		case "seat_based":
			result[i] = components.CreateProductUpdatePricesTwo(
				components.CreateTwoSeatBased(buildSeatBasedPriceCreate(p)),
			)
		default:
			diags.AddError("Unsupported price type", "Price amount_type must be one of: fixed, free, custom, metered_unit, seat_based.")
			return nil, diags
		}
	}
	return result, diags
}

// --- Benefit helpers ---

// extractBenefitIDsFromSet converts a types.Set of benefit IDs to a []string.
func extractBenefitIDsFromSet(ctx context.Context, set types.Set, diags *diag.Diagnostics) []string {
	var ids []string
	d := set.ElementsAs(ctx, &ids, false)
	diags.Append(d...)
	if ids == nil {
		ids = []string{}
	}
	return ids
}

// benefitID extracts the ID string from a components.Benefit union type.
func benefitID(b components.Benefit) string {
	switch {
	case b.BenefitCustom != nil:
		return b.BenefitCustom.ID
	case b.BenefitDiscord != nil:
		return b.BenefitDiscord.ID
	case b.BenefitGitHubRepository != nil:
		return b.BenefitGitHubRepository.ID
	case b.BenefitDownloadables != nil:
		return b.BenefitDownloadables.ID
	case b.BenefitLicenseKeys != nil:
		return b.BenefitLicenseKeys.ID
	case b.BenefitMeterCredit != nil:
		return b.BenefitMeterCredit.ID
	default:
		return ""
	}
}

// --- Response mapping (API → TF state) ---

func sdkPricesToModel(prices []components.Prices, diags *diag.Diagnostics) []PriceModel {
	result := make([]PriceModel, 0, len(prices))
	for _, p := range prices {
		if priceArchived(p.ProductPrice) {
			continue
		}
		if p.ProductPrice == nil {
			diags.AddError("Unsupported product price", "Cannot safely manage a product with a legacy or unrecognized price.")
		} else {
			model := sdkProductPriceToModel(p.ProductPrice)
			if model != nil {
				result = append(result, *model)
			} else {
				diags.AddError(
					"Unknown price type",
					"The API returned an unsupported active price. Refusing to omit it from state, which could archive it on update.",
				)
			}
		}
	}
	return result
}

// nullPriceModel creates a PriceModel with all optional fields set to null.
// The caller then fills in only the fields relevant to the amount_type.
func nullPriceModel(amountType string, currency types.String) PriceModel {
	return PriceModel{
		AmountType:    types.StringValue(amountType),
		PriceCurrency: currency,
		TaxBehavior:   types.StringNull(),
		PriceAmount:   types.Int64Null(),
		MinimumAmount: types.Int64Null(),
		MaximumAmount: types.Int64Null(),
		PresetAmount:  types.Int64Null(),
		MeterID:       types.StringNull(),
		UnitAmount:    types.StringNull(),
		CapAmount:     types.Int64Null(),
		SeatTiers:     nil,
	}
}

// sdkProductPriceToModel converts one SDK price union variant → flat PriceModel.
func sdkProductPriceToModel(price *components.ProductPrice) *PriceModel {
	switch {
	case price.ProductPriceFixed != nil:
		pp := price.ProductPriceFixed
		m := nullPriceModel("fixed", types.StringValue(pp.PriceCurrency))
		m.PriceAmount = types.Int64Value(pp.PriceAmount)
		m.TaxBehavior = taxBehaviorValue(pp.TaxBehavior)
		return &m

	case price.ProductPriceFree != nil:
		m := nullPriceModel("free", types.StringNull())
		m.TaxBehavior = taxBehaviorValue(price.ProductPriceFree.TaxBehavior)
		return &m

	case price.ProductPriceCustom != nil:
		pp := price.ProductPriceCustom
		m := nullPriceModel("custom", types.StringValue(pp.PriceCurrency))
		m.MinimumAmount = types.Int64Value(pp.MinimumAmount)
		m.TaxBehavior = taxBehaviorValue(pp.TaxBehavior)
		m.MaximumAmount = optionalInt64Value(pp.MaximumAmount)
		m.PresetAmount = optionalInt64Value(pp.PresetAmount)
		return &m

	case price.ProductPriceMeteredUnit != nil:
		pp := price.ProductPriceMeteredUnit
		m := nullPriceModel("metered_unit", types.StringValue(pp.PriceCurrency))
		m.MeterID = types.StringValue(pp.MeterID)
		m.TaxBehavior = taxBehaviorValue(pp.TaxBehavior)
		m.UnitAmount = types.StringValue(normalizeDecimalString(pp.UnitAmount))
		m.CapAmount = optionalInt64Value(pp.CapAmount)
		return &m

	case price.ProductPriceSeatBased != nil:
		pp := price.ProductPriceSeatBased
		m := nullPriceModel("seat_based", types.StringValue(pp.PriceCurrency))
		m.TaxBehavior = taxBehaviorValue(pp.TaxBehavior)
		tiers := make([]SeatTierModel, len(pp.SeatTiers.Tiers))
		for i, t := range pp.SeatTiers.Tiers {
			tiers[i] = SeatTierModel{
				MinSeats:     types.Int64Value(t.MinSeats),
				PricePerSeat: types.Int64Value(t.PricePerSeat),
			}
			if t.MaxSeats != nil {
				tiers[i].MaxSeats = types.Int64Value(*t.MaxSeats)
			} else {
				tiers[i].MaxSeats = types.Int64Null()
			}
		}
		m.SeatTiers = tiers
		return &m

	default:
		return nil
	}
}

// normalizeDecimalString strips trailing zeros from a decimal string so that
// API values like "0.500000000000" become "0.5".
func normalizeDecimalString(s string) string {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// numericStringsEqual returns true if two numeric strings represent the same
// value (e.g. "0.50" and "0.5" and "0.500000000000" are all equal).
func numericStringsEqual(a, b string) bool {
	af, aErr := strconv.ParseFloat(a, 64)
	bf, bErr := strconv.ParseFloat(b, 64)
	return aErr == nil && bErr == nil && af == bf
}

// preservePriceFormatting preserves the free alias and restores unit_amount
// formatting when the API value is numerically equivalent. This prevents
// Terraform from detecting spurious diffs due to trailing-zero differences
// (e.g. user writes "0.50", API returns "0.500000000000", normalized to "0.5").
//
// Metered prices are matched by content (via pricesMatch) rather than by index,
// so reordering, inserting, or removing prices won't mis-apply formatting.
func preservePriceFormatting(prices []PriceModel, priorPrices []PriceModel) {
	used := make([]bool, len(priorPrices))
	for i := range prices {
		// Only restore the alias when configured at this list position.
		// Imports and explicit fixed-zero prices retain the API representation.
		if i < len(priorPrices) && priorPrices[i].AmountType.ValueString() == "free" && pricesMatch(priorPrices[i], prices[i]) {
			prices[i].AmountType = types.StringValue("free")
			prices[i].PriceAmount = types.Int64Null()
			prices[i].PriceCurrency = types.StringNull()
			continue
		}
		if prices[i].UnitAmount.IsNull() {
			continue
		}
		for j := range priorPrices {
			if used[j] || priorPrices[j].UnitAmount.IsNull() {
				continue
			}
			if pricesMatch(priorPrices[j], prices[i]) {
				prices[i].UnitAmount = priorPrices[j].UnitAmount
				used[j] = true
				break
			}
		}
	}
}

func optionalTaxBehavior(p PriceModel) *components.TaxBehaviorOption {
	if p.TaxBehavior.IsNull() || p.TaxBehavior.IsUnknown() {
		return nil
	}
	v := components.TaxBehaviorOption(p.TaxBehavior.ValueString())
	return &v
}

func taxBehaviorValue(value *components.TaxBehaviorOption) types.String {
	if value == nil {
		return types.StringNull()
	}
	return types.StringValue(string(*value))
}

func priceArchived(price *components.ProductPrice) bool {
	if price == nil {
		return false
	}
	switch {
	case price.ProductPriceFixed != nil:
		return price.ProductPriceFixed.IsArchived
	case price.ProductPriceFree != nil:
		return price.ProductPriceFree.IsArchived
	case price.ProductPriceCustom != nil:
		return price.ProductPriceCustom.IsArchived
	case price.ProductPriceMeteredUnit != nil:
		return price.ProductPriceMeteredUnit.IsArchived
	case price.ProductPriceSeatBased != nil:
		return price.ProductPriceSeatBased.IsArchived
	}
	return false
}
