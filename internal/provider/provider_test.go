/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/metio/terraform-provider-k8s/internal/provider"
)

func TestProvider_Schema(t *testing.T) {
	ctx := context.Background()
	schemaRequest := fwprovider.SchemaRequest{}
	schemaResponse := &fwprovider.SchemaResponse{}

	provider.New().Schema(ctx, schemaRequest, schemaResponse)

	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("Schema method diagnostics: %+v", schemaResponse.Diagnostics)
	}

	diagnostics := schemaResponse.Schema.ValidateImplementation(ctx)
	if diagnostics.HasError() {
		t.Fatalf("Schema validation diagnostics: %+v", diagnostics)
	}
}

func TestProvider_Configure_UsesConfiguredContext(t *testing.T) {
	testCases := map[string]string{
		"kubeconfig without current-context": `apiVersion: v1
kind: Config
clusters:
- name: c
  cluster:
    server: https://127.0.0.1:6443
users:
- name: u
  user:
    token: t
contexts:
- name: a
  context:
    cluster: c
    user: u
`,
		"current-context with missing cluster": `apiVersion: v1
kind: Config
current-context: broken
clusters:
- name: c
  cluster:
    server: https://127.0.0.1:6443
users:
- name: u
  user:
    token: t
contexts:
- name: a
  context:
    cluster: c
    user: u
- name: broken
  context:
    cluster: missing
    user: u
`,
	}

	for name, kubeconfig := range testCases {
		t.Run(name, func(t *testing.T) {
			for _, env := range []string{"TF_K8S_CONFIG", "TF_K8S_CONTEXT", "TF_K8S_FIELD_MANAGER", "TF_K8S_FORCE_CONFLICTS", "TF_K8S_TIMEOUT", "TF_K8S_OFFLINE"} {
				t.Setenv(env, "")
			}
			kubeconfigPath := filepath.Join(t.TempDir(), "kubeconfig")
			if err := os.WriteFile(kubeconfigPath, []byte(kubeconfig), 0o600); err != nil {
				t.Fatal(err)
			}

			ctx := context.Background()
			p := provider.New()
			schemaResponse := &fwprovider.SchemaResponse{}
			p.Schema(ctx, fwprovider.SchemaRequest{}, schemaResponse)

			objectType := schemaResponse.Schema.Type().TerraformType(ctx).(tftypes.Object)
			raw := tftypes.NewValue(objectType, map[string]tftypes.Value{
				"kubeconfig":      tftypes.NewValue(tftypes.String, kubeconfigPath),
				"context":         tftypes.NewValue(tftypes.String, "a"),
				"field_manager":   tftypes.NewValue(tftypes.String, nil),
				"force_conflicts": tftypes.NewValue(tftypes.Bool, nil),
				"timeout":         tftypes.NewValue(tftypes.Number, nil),
				"offline":         tftypes.NewValue(tftypes.Bool, false),
			})
			request := fwprovider.ConfigureRequest{
				Config: tfsdk.Config{Raw: raw, Schema: schemaResponse.Schema},
			}
			response := &fwprovider.ConfigureResponse{}

			p.Configure(ctx, request, response)

			if response.Diagnostics.HasError() {
				t.Fatalf("Configure diagnostics: %+v", response.Diagnostics)
			}
		})
	}
}
