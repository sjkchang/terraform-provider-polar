// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/polarsource/polar-go/models/components"
)

func TestOrganizationDeprecatedFeatures(t *testing.T) {
	data := OrganizationResourceModel{FeatureSettings: &FeatureSettingsModel{
		SeatBasedPricingEnabled: types.BoolValue(true),
		IssueFundingEnabled:     types.BoolValue(true),
		RevopsEnabled:           types.BoolValue(true),
		WalletsEnabled:          types.BoolValue(true),
	}}
	update, diags := buildOrganizationUpdate(t.Context(), &data)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if update.FeatureSettings != nil {
		t.Error("deprecated settings alone should not send a feature update")
	}
	data.FeatureSettings.MemberModelEnabled = types.BoolValue(false)
	update, diags = buildOrganizationUpdate(t.Context(), &data)
	if diags.HasError() {
		t.Fatal(diags)
	}
	fs := update.FeatureSettings
	if fs == nil || fs.MemberModelEnabled == nil || *fs.MemberModelEnabled {
		t.Fatal("missing explicit false for member_model_enabled")
	}
	if fs.SeatBasedPricingEnabled != nil || fs.IssueFundingEnabled != nil || fs.RevopsEnabled != nil || fs.WalletsEnabled != nil {
		t.Error("deprecated settings sent to Polar")
	}
	enabled := true
	org := components.Organization{FeatureSettings: &components.OrganizationFeatureSettings{MemberModelEnabled: &enabled}}
	mapOrganizationResponseToState(t.Context(), &org, &data, &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	got := data.FeatureSettings
	if !got.MemberModelEnabled.ValueBool() || !got.SeatBasedPricingEnabled.ValueBool() || !got.IssueFundingEnabled.ValueBool() || !got.RevopsEnabled.ValueBool() || !got.WalletsEnabled.ValueBool() {
		t.Errorf("expected member model refresh with deprecated config preserved, got %+v", got)
	}
}
