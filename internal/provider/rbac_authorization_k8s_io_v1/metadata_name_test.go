/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package rbac_authorization_k8s_io_v1_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/metio/terraform-provider-k8s/internal/provider/iam_services_k8s_aws_v1alpha1"
	"github.com/metio/terraform-provider-k8s/internal/provider/rbac_authorization_k8s_io_v1"
)

func metadataNameHasError(t *testing.T, manifest datasource.DataSource, name string) bool {
	t.Helper()
	ctx := context.Background()

	schemaResponse := &datasource.SchemaResponse{}
	manifest.Schema(ctx, datasource.SchemaRequest{}, schemaResponse)
	if schemaResponse.Diagnostics.HasError() {
		t.Fatalf("Schema method diagnostics: %+v", schemaResponse.Diagnostics)
	}

	metadata, ok := schemaResponse.Schema.Attributes["metadata"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("metadata is a %T, want a SingleNestedAttribute", schemaResponse.Schema.Attributes["metadata"])
	}
	attribute, ok := metadata.Attributes["name"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("metadata.name is a %T, want a StringAttribute", metadata.Attributes["name"])
	}

	response := &validator.StringResponse{}
	for _, nameValidator := range attribute.Validators {
		nameValidator.ValidateString(ctx, validator.StringRequest{
			Path:           path.Root("metadata").AtName("name"),
			PathExpression: path.MatchRoot("metadata").AtName("name"),
			ConfigValue:    types.StringValue(name),
		}, response)
	}
	return response.Diagnostics.HasError()
}

func TestMetadataNameFollowsTheRuleOfTheKind(t *testing.T) {
	tests := map[string]struct {
		manifest  datasource.DataSource
		name      string
		wantError bool
	}{
		"cluster role with colons": {
			manifest: rbac_authorization_k8s_io_v1.NewRbacAuthorizationK8SIoClusterRoleV1Manifest(),
			name:     "system:aggregate-to-edit",
		},
		"cluster role with upper case letters": {
			manifest: rbac_authorization_k8s_io_v1.NewRbacAuthorizationK8SIoClusterRoleV1Manifest(),
			name:     "My-Role",
		},
		"cluster role binding with colons": {
			manifest: rbac_authorization_k8s_io_v1.NewRbacAuthorizationK8SIoClusterRoleBindingV1Manifest(),
			name:     "system:basic-user",
		},
		"role with colons": {
			manifest: rbac_authorization_k8s_io_v1.NewRbacAuthorizationK8SIoRoleV1Manifest(),
			name:     "system:controller:bootstrap-signer",
		},
		"role binding with colons": {
			manifest: rbac_authorization_k8s_io_v1.NewRbacAuthorizationK8SIoRoleBindingV1Manifest(),
			name:     "system:controller:bootstrap-signer",
		},
		"cluster role with a slash": {
			manifest:  rbac_authorization_k8s_io_v1.NewRbacAuthorizationK8SIoClusterRoleV1Manifest(),
			name:      "a/b",
			wantError: true,
		},
		"cluster role named like the parent directory": {
			manifest:  rbac_authorization_k8s_io_v1.NewRbacAuthorizationK8SIoClusterRoleV1Manifest(),
			name:      "..",
			wantError: true,
		},
		"role of another API group": {
			manifest:  iam_services_k8s_aws_v1alpha1.NewIamServicesK8SAwsRoleV1Alpha1Manifest(),
			name:      "system:x",
			wantError: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if hasError := metadataNameHasError(t, test.manifest, test.name); hasError != test.wantError {
				t.Errorf("metadata.name %q: error = %t, want %t", test.name, hasError, test.wantError)
			}
		})
	}
}
