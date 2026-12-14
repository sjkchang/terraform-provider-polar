// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	polargo "github.com/polarsource/polar-go"
)

func TestVersionedClientSendsPolarVersion(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Polar-Version")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	client := polargo.New(
		polargo.WithSecurity("token"),
		polargo.WithServerURL(srv.URL),
		polargo.WithClient(&versionedClient{client: srv.Client(), version: defaultAPIVersion}),
	)
	_, _ = client.Organizations.Get(context.Background(), "org-1")

	if got != defaultAPIVersion {
		t.Fatalf("Polar-Version = %q, want %q", got, defaultAPIVersion)
	}
}
