// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestOrganizationCurrency(t *testing.T) {
	var currency atomic.Value
	currency.Store("cad")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == "PATCH" {
			var body struct {
				Currency string `json:"default_presentment_currency"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if body.Currency != "" {
				currency.Store(body.Currency)
			}
		}
		org := fmt.Sprintf(`{"id":"11111111-1111-4111-8111-111111111111","slug":"test","name":"test","created_at":"2026-10-01T00:00:00Z","default_presentment_currency":%q}`, currency.Load())
		if r.URL.Path == "/v1/organizations/" || r.URL.Path == "/v1/organizations" {
			org = `{"items":[` + org + `],"pagination":{"total_count":1,"max_page":1}}`
		}
		_, _ = fmt.Fprint(w, org)
	}))
	defer server.Close()
	step := func(setting, want string) resource.TestStep {
		return resource.TestStep{Config: `provider "polar" {
 access_token="fake-token"
 server="sandbox"
}
resource "polar_organization" "test" {
` + setting + `
}`, Check: resource.TestCheckResourceAttr("polar_organization.test", "default_presentment_currency", want)}
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: fakePolarProviderFactories(server), Steps: []resource.TestStep{
		step("", "cad"), step(`default_presentment_currency="eur"`, "eur"), step("", "eur"),
	}})
}
