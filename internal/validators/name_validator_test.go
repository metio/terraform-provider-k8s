/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package validators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type nameTestCase struct {
	val         types.String
	expectError bool
}

func runNameTests(t *testing.T, newValidator func() validator.String, tests map[string]nameTestCase) {
	t.Helper()

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			request := validator.StringRequest{
				Path:           path.Root("test"),
				PathExpression: path.MatchRoot("test"),
				ConfigValue:    test.val,
			}
			response := validator.StringResponse{}
			newValidator().ValidateString(context.TODO(), request, &response)

			if !response.Diagnostics.HasError() && test.expectError {
				t.Fatal("expected error, got no error")
			}

			if response.Diagnostics.HasError() && !test.expectError {
				t.Fatalf("got unexpected error: %s", response.Diagnostics)
			}
		})
	}
}

func TestNameValidator(t *testing.T) {
	t.Parallel()

	runNameTests(t, NameValidator, map[string]nameTestCase{
		"valid name": {
			val:         types.StringValue("ok"),
			expectError: false,
		},
		"invalid name": {
			val:         types.StringValue("ok/or/not"),
			expectError: true,
		},
		"colons": {
			val:         types.StringValue("system:aggregate-to-edit"),
			expectError: true,
		},
		"upper case letters": {
			val:         types.StringValue("My-Role"),
			expectError: true,
		},
		"null string": {
			val:         types.StringNull(),
			expectError: false,
		},
		"unknown string": {
			val:         types.StringUnknown(),
			expectError: false,
		},
	})
}

func TestPathSegmentNameValidator(t *testing.T) {
	t.Parallel()

	runNameTests(t, PathSegmentNameValidator, map[string]nameTestCase{
		"subdomain": {
			val:         types.StringValue("ok.example"),
			expectError: false,
		},
		"colons": {
			val:         types.StringValue("system:aggregate-to-edit"),
			expectError: false,
		},
		"upper case letters": {
			val:         types.StringValue("My-Role"),
			expectError: false,
		},
		"underscore": {
			val:         types.StringValue("my_role"),
			expectError: false,
		},
		"current directory": {
			val:         types.StringValue("."),
			expectError: true,
		},
		"parent directory": {
			val:         types.StringValue(".."),
			expectError: true,
		},
		"slash": {
			val:         types.StringValue("a/b"),
			expectError: true,
		},
		"percent sign": {
			val:         types.StringValue("a%b"),
			expectError: true,
		},
		"null string": {
			val:         types.StringNull(),
			expectError: false,
		},
		"unknown string": {
			val:         types.StringUnknown(),
			expectError: false,
		},
	})
}
