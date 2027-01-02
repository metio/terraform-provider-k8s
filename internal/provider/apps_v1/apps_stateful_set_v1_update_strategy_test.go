/*
* SPDX-FileCopyrightText: The terraform-provider-k8s Authors
* SPDX-License-Identifier: 0BSD
 */

package apps_v1_test

import (
	"context"
	"testing"

	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/metio/terraform-provider-k8s/internal/provider/apps_v1"
)

func TestAppsStatefulSetV1Manifest_UpdateStrategyType(t *testing.T) {
	ctx := context.Background()
	schemaResponse := &fwdatasource.SchemaResponse{}
	apps_v1.NewAppsStatefulSetV1Manifest().Schema(ctx, fwdatasource.SchemaRequest{}, schemaResponse)

	spec := schemaResponse.Schema.Attributes["spec"].(schema.SingleNestedAttribute)
	updateStrategy := spec.Attributes["update_strategy"].(schema.SingleNestedAttribute)
	typeAttribute := updateStrategy.Attributes["type"].(schema.StringAttribute)

	tests := map[string]bool{
		"RollingUpdate": true,
		"OnDelete":      true,
		"Recreate":      true,
		"Unknown":       false,
	}
	for value, valid := range tests {
		t.Run(value, func(t *testing.T) {
			request := validator.StringRequest{
				Path:        path.Root("spec").AtName("update_strategy").AtName("type"),
				ConfigValue: types.StringValue(value),
			}
			response := validator.StringResponse{}
			for _, v := range typeAttribute.Validators {
				v.ValidateString(ctx, request, &response)
			}
			if valid == response.Diagnostics.HasError() {
				t.Errorf("value %q: expected valid=%v, got diagnostics %+v", value, valid, response.Diagnostics)
			}
		})
	}
}
