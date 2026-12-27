/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package core_v1_test

import (
	"context"
	"testing"

	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/metio/terraform-provider-k8s/internal/provider/core_v1"
	"sigs.k8s.io/yaml"
)

func persistentVolumeSchema(ctx context.Context, t *testing.T) schema.Schema {
	t.Helper()
	response := &fwdatasource.SchemaResponse{}
	core_v1.NewPersistentVolumeV1Manifest().Schema(ctx, fwdatasource.SchemaRequest{}, response)
	if response.Diagnostics.HasError() {
		t.Fatalf("Schema method diagnostics: %+v", response.Diagnostics)
	}
	return response.Schema
}

// Only metadata is inspected: spec carries namespace attributes of the objects it refers to.
func TestPersistentVolumeV1Manifest_MetadataHasNoNamespace(t *testing.T) {
	metadata, ok := persistentVolumeSchema(t.Context(), t).Attributes["metadata"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatal("metadata is not a single nested attribute")
	}
	if _, found := metadata.Attributes["namespace"]; found {
		t.Error("metadata has a namespace attribute, but PersistentVolume is cluster-scoped")
	}
}

func TestPersistentVolumeV1Manifest_YAMLHasNoNamespace(t *testing.T) {
	ctx := t.Context()
	pvSchema := persistentVolumeSchema(ctx, t)
	empty := tftypes.NewValue(pvSchema.Type().TerraformType(ctx), nil)

	config := tfsdk.State{Schema: pvSchema, Raw: empty}
	if diagnostics := config.SetAttribute(ctx, path.Root("metadata").AtName("name"), "some-name"); diagnostics.HasError() {
		t.Fatalf("Config diagnostics: %+v", diagnostics)
	}

	request := fwdatasource.ReadRequest{Config: tfsdk.Config{Schema: pvSchema, Raw: config.Raw}}
	response := &fwdatasource.ReadResponse{State: tfsdk.State{Schema: pvSchema, Raw: empty}}
	core_v1.NewPersistentVolumeV1Manifest().Read(ctx, request, response)
	if response.Diagnostics.HasError() {
		t.Fatalf("Read method diagnostics: %+v", response.Diagnostics)
	}

	var rendered types.String
	if diagnostics := response.State.GetAttribute(ctx, path.Root("yaml"), &rendered); diagnostics.HasError() {
		t.Fatalf("State diagnostics: %+v", diagnostics)
	}
	var manifest map[string]any
	if err := yaml.Unmarshal([]byte(rendered.ValueString()), &manifest); err != nil {
		t.Fatalf("Unmarshal YAML: %v", err)
	}
	metadata, ok := manifest["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("manifest has no metadata: %s", rendered.ValueString())
	}
	if metadata["name"] != "some-name" {
		t.Errorf("metadata.name = %v, want some-name", metadata["name"])
	}
	if _, found := metadata["namespace"]; found {
		t.Errorf("manifest of a cluster-scoped kind has metadata.namespace: %s", rendered.ValueString())
	}
}
