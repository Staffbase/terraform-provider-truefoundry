// Copyright 2026, Staffbase SE and contributors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
//
// You may obtain a copy of the License at
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package client_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Staffbase/terraform-provider-truefoundry/internal/client"
)

// A dry run must not consume an ID: the real create afterwards gets the ID
// the dry run previewed.
func TestGatewayInstallationDryRunDoesNotConsumeID(t *testing.T) {
	c, mock := newTestClient(t)
	ctx := context.Background()
	manifest := client.GatewayInstallationManifest{
		Type: "gateway-installation", Name: "gateway-eu", URL: "https://gateway.example.com", Enabled: true,
	}

	preview, err := c.Apply(ctx, manifest, true)
	if err != nil {
		t.Fatalf("dry-run Apply: %v", err)
	}
	if n := mock.GatewayInstallationCount(); n != 0 {
		t.Fatalf("dry run persisted %d installations, want 0", n)
	}
	created, err := c.Apply(ctx, manifest, false)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if created.Data.ID != preview.Data.ID {
		t.Errorf("created ID %q, want the dry run's %q", created.Data.ID, preview.Data.ID)
	}

	got, err := c.GetGatewayInstallation(ctx, created.Data.ID)
	if err != nil || got.Name != "gateway-eu" || got.Manifest.URL != "https://gateway.example.com" || got.IsDefault {
		t.Fatalf("GetGatewayInstallation = %+v, %v", got, err)
	}
	token, err := c.GatewayInstallationToken(ctx, "gateway-eu")
	if err != nil || token == "" {
		t.Fatalf("GatewayInstallationToken = %q, %v", token, err)
	}
	if err := c.DeleteGatewayInstallation(ctx, created.Data.ID); err != nil {
		t.Fatalf("DeleteGatewayInstallation: %v", err)
	}
	if _, err := c.GetGatewayInstallation(ctx, created.Data.ID); !client.IsNotFound(err) {
		t.Fatalf("GetGatewayInstallation after delete error = %v, want 404", err)
	}
}

// Unset allowed_ip_cidrs must be omitted from the manifest, not sent as null.
func TestGatewayInstallationManifestOmitsUnsetIPs(t *testing.T) {
	b, err := json.Marshal(client.GatewayInstallationManifest{Type: "gateway-installation", Name: "gateway-eu"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "allowed_ip_cidrs") {
		t.Errorf("manifest %s contains allowed_ip_cidrs", b)
	}
	b, _ = json.Marshal(client.GatewayInstallationManifest{AllowedIPCIDRs: []string{"192.0.2.0/24"}})
	if !strings.Contains(string(b), `"allowed_ip_cidrs":["192.0.2.0/24"]`) {
		t.Errorf("manifest %s lacks allowed_ip_cidrs", b)
	}
}

// The mock rejects malformed allowed_ip_cidrs entries like the provider does.
func TestGatewayInstallationRejectsInvalidIPs(t *testing.T) {
	c, _ := newTestClient(t)
	manifest := client.GatewayInstallationManifest{
		Type: "gateway-installation", Name: "gateway-eu", URL: "https://gateway.example.com",
		AllowedIPCIDRs: []string{"192.0.2.0/24", "not-an-ip"},
	}
	if _, err := c.Apply(context.Background(), manifest, false); err == nil || !strings.Contains(err.Error(), "allowed_ip_cidrs/1") {
		t.Fatalf("Apply error = %v, want allowed_ip_cidrs/1 rejection", err)
	}
}
