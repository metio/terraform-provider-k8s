/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package core_v1_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/metio/terraform-provider-k8s/internal/provider/core_v1"
	"sigs.k8s.io/yaml"
)

func TestPodV1Manifest_SupplementalGroupsRenderAsNumbers(t *testing.T) {
	ctx := t.Context()
	dataSource := core_v1.NewPodV1Manifest()
	schemaResponse := &fwdatasource.SchemaResponse{}
	dataSource.Schema(ctx, fwdatasource.SchemaRequest{}, schemaResponse)
	podSchema := schemaResponse.Schema

	groupsPath := path.Root("spec").AtName("security_context").AtName("supplemental_groups")
	attribute, diagnostics := podSchema.AttributeAtPath(ctx, groupsPath)
	if diagnostics.HasError() {
		t.Fatalf("AttributeAtPath diagnostics: %+v", diagnostics)
	}
	list, ok := attribute.(schema.ListAttribute)
	if !ok {
		t.Fatalf("supplemental_groups is a %T, want a schema.ListAttribute", attribute)
	}

	// Terraform converts the number in the literal [1000] to the element type of the list.
	var group attr.Value
	switch list.ElementType {
	case types.StringType:
		group = types.StringValue("1000")
	case types.Int64Type:
		group = types.Int64Value(1000)
	default:
		t.Fatalf("unexpected element type %s", list.ElementType)
	}

	null := tftypes.NewValue(podSchema.Type().TerraformType(ctx), nil)
	config := tfsdk.State{Schema: podSchema, Raw: null}
	diagnostics.Append(config.SetAttribute(ctx, path.Root("metadata").AtName("name"), "some-name")...)
	diagnostics.Append(config.SetAttribute(ctx, path.Root("metadata").AtName("namespace"), "some-namespace")...)
	diagnostics.Append(config.SetAttribute(ctx, groupsPath, types.ListValueMust(list.ElementType, []attr.Value{group}))...)
	if diagnostics.HasError() {
		t.Fatalf("SetAttribute diagnostics: %+v", diagnostics)
	}

	readResponse := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: podSchema, Raw: null}}
	dataSource.Read(ctx, fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: podSchema, Raw: config.Raw}}, readResponse)
	if readResponse.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %+v", readResponse.Diagnostics)
	}

	var rendered types.String
	if diagnostics := readResponse.State.GetAttribute(ctx, path.Root("yaml"), &rendered); diagnostics.HasError() {
		t.Fatalf("GetAttribute diagnostics: %+v", diagnostics)
	}
	var manifest struct {
		Spec struct {
			SecurityContext struct {
				SupplementalGroups []any `json:"supplementalGroups"`
			} `json:"securityContext"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal([]byte(rendered.ValueString()), &manifest); err != nil {
		t.Fatalf("cannot decode the rendered manifest: %v", err)
	}
	groups := manifest.Spec.SecurityContext.SupplementalGroups
	if len(groups) != 1 {
		t.Fatalf("supplementalGroups = %v, want one element in\n%s", groups, rendered.ValueString())
	}
	if got, ok := groups[0].(float64); !ok || got != 1000 {
		t.Errorf("supplementalGroups[0] = %#v (%T), want the number 1000", groups[0], groups[0])
	}
}
