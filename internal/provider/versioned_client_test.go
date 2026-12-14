// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type versionTransport struct{ version string }

func (tr *versionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tr.version = req.Header.Get("Polar-Version")
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader("{}")),
		Request:    req,
	}, nil
}

func TestConfigureAPIVersion(t *testing.T) {
	ctx := t.Context()
	p := New("test")()
	var schema provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schema)

	for _, tc := range []struct {
		name, env string
		config    types.String
		want      string
	}{
		{"default", "", types.StringNull(), "2026-10"},
		{"environment", "2027-01", types.StringNull(), "2027-01"},
		{"config overrides environment", "2027-01", types.StringValue("2026-12"), "2026-12"},
		{"unused invalid environment", "invalid", types.StringValue("2026-09"), "2026-09"},
		{"malformed environment", "invalid", types.StringNull(), ""},
		{"month zero", "2026-00", types.StringNull(), ""},
		{"month thirteen", "", types.StringValue("2026-13"), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("POLAR_API_VERSION", tc.env)
			state := tfsdk.State{Schema: schema.Schema}
			if diags := state.Set(ctx, PolarProviderModel{
				AccessToken: types.StringValue("token"),
				Server:      types.StringValue("sandbox"),
				APIVersion:  tc.config,
			}); diags.HasError() {
				t.Fatal(diags)
			}
			var resp provider.ConfigureResponse
			p.Configure(ctx, provider.ConfigureRequest{
				Config: tfsdk.Config{Schema: schema.Schema, Raw: state.Raw},
			}, &resp)
			if tc.want == "" {
				if !resp.Diagnostics.HasError() {
					t.Fatal("expected invalid API version diagnostic")
				}
				return
			}
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}

			// Capture the configured SDK request without contacting Polar.
			original := http.DefaultTransport
			tr := &versionTransport{}
			http.DefaultTransport = tr
			t.Cleanup(func() { http.DefaultTransport = original })
			data, ok := resp.ResourceData.(*PolarProviderData)
			if !ok {
				t.Fatalf("unexpected provider data type %T", resp.ResourceData)
			}
			_, _ = data.Client.Organizations.Get(ctx, "org-1")
			if tr.version != tc.want {
				t.Fatalf("Polar-Version = %q, want %q", tr.version, tc.want)
			}
		})
	}
}
