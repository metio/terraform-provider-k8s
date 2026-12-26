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

func TestFloat64ExclusiveValidators(t *testing.T) {
	t.Parallel()

	type testCase struct {
		validator   validator.Float64
		val         types.Float64
		expectError bool
	}
	tests := map[string]testCase{
		"greater than: fraction above the bound": {
			validator:   Float64GreaterThanValidator(0),
			val:         types.Float64Value(0.5),
			expectError: false,
		},
		"greater than: the bound itself": {
			validator:   Float64GreaterThanValidator(0),
			val:         types.Float64Value(0),
			expectError: true,
		},
		"greater than: below the bound": {
			validator:   Float64GreaterThanValidator(0),
			val:         types.Float64Value(-0.5),
			expectError: true,
		},
		"greater than: null": {
			validator:   Float64GreaterThanValidator(0),
			val:         types.Float64Null(),
			expectError: false,
		},
		"greater than: unknown": {
			validator:   Float64GreaterThanValidator(0),
			val:         types.Float64Unknown(),
			expectError: false,
		},
		"less than: fraction below the bound": {
			validator:   Float64LessThanValidator(1),
			val:         types.Float64Value(0.5),
			expectError: false,
		},
		"less than: the bound itself": {
			validator:   Float64LessThanValidator(1),
			val:         types.Float64Value(1),
			expectError: true,
		},
		"less than: above the bound": {
			validator:   Float64LessThanValidator(1),
			val:         types.Float64Value(1.5),
			expectError: true,
		},
		"less than: null": {
			validator:   Float64LessThanValidator(1),
			val:         types.Float64Null(),
			expectError: false,
		},
		"less than: unknown": {
			validator:   Float64LessThanValidator(1),
			val:         types.Float64Unknown(),
			expectError: false,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			request := validator.Float64Request{
				Path:           path.Root("test"),
				PathExpression: path.MatchRoot("test"),
				ConfigValue:    test.val,
			}
			response := validator.Float64Response{}
			test.validator.ValidateFloat64(context.TODO(), request, &response)

			if !response.Diagnostics.HasError() && test.expectError {
				t.Fatal("expected error, got no error")
			}

			if response.Diagnostics.HasError() && !test.expectError {
				t.Fatalf("got unexpected error: %s", response.Diagnostics)
			}
		})
	}
}
