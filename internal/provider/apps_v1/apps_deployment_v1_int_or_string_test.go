/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package apps_v1_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/metio/terraform-provider-k8s/internal/provider/apps_v1"
	"sigs.k8s.io/yaml"
)

func TestAppsDeploymentV1Manifest_IntOrString(t *testing.T) {
	cases := map[string]any{
		"1":   float64(1),
		"25%": "25%",
	}
	for input, expected := range cases {
		t.Run(input, func(t *testing.T) {
			ctx := context.Background()
			dataSource := apps_v1.NewAppsDeploymentV1Manifest()
			schemaResponse := &fwdatasource.SchemaResponse{}
			dataSource.Schema(ctx, fwdatasource.SchemaRequest{}, schemaResponse)
			if schemaResponse.Diagnostics.HasError() {
				t.Fatalf("schema: %+v", schemaResponse.Diagnostics)
			}
			s := schemaResponse.Schema

			var data apps_v1.AppsDeploymentV1ManifestData
			value, _ := json.Marshal(input)
			if err := json.Unmarshal([]byte(fmt.Sprintf(`{"metadata":{"name":"x","namespace":"y"},"spec":{"selector":{},"template":{},"strategy":{"rollingUpdate":{"maxUnavailable":%s}}}}`, value)), &data); err != nil {
				t.Fatalf("decode model: %v", err)
			}
			data.YAML = types.StringNull()
			config := tfsdk.State{Schema: s}
			if diags := config.Set(ctx, &data); diags.HasError() {
				t.Fatalf("build config: %+v", diags)
			}

			response := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: s, Raw: config.Raw.Copy()}}
			dataSource.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: s, Raw: config.Raw}}, response)
			if response.Diagnostics.HasError() {
				t.Fatalf("read: %+v", response.Diagnostics)
			}

			var rendered types.String
			if diags := response.State.GetAttribute(ctx, path.Root("yaml"), &rendered); diags.HasError() {
				t.Fatalf("read yaml: %+v", diags)
			}
			var manifest map[string]any
			if err := yaml.Unmarshal([]byte(rendered.ValueString()), &manifest); err != nil {
				t.Fatalf("decode yaml: %v", err)
			}
			actual := manifest["spec"].(map[string]any)["strategy"].(map[string]any)["rollingUpdate"].(map[string]any)["maxUnavailable"]
			if fmt.Sprintf("%T %v", actual, actual) != fmt.Sprintf("%T %v", expected, expected) {
				t.Errorf("expected %T %v, got %T %v in\n%s", expected, expected, actual, actual, rendered.ValueString())
			}
		})
	}
}
