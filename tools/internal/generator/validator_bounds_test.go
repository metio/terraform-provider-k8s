/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package generator

import (
	"context"
	"go/constant"
	"go/token"
	gotypes "go/types"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/stretchr/testify/assert"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
)

func pointerTo[T any](value T) *T {
	return &value
}

func TestCrdv1ExclusiveNumberBoundsAreStrict(t *testing.T) {
	imports := &AdditionalImports{}
	extractor := &crdv1ValidatorExtractor{
		property: &apiextensionsv1.JSONSchemaProps{
			Type:             "number",
			Minimum:          pointerTo(0.0),
			ExclusiveMinimum: true,
			Maximum:          pointerTo(1.0),
			ExclusiveMaximum: true,
		},
		imports: imports,
	}

	assert.Equal(t, []string{
		"validators.Float64GreaterThanValidator(0)",
		"validators.Float64LessThanValidator(1)",
	}, upstreamValidators(extractor))
	assert.False(t, imports.Float64Validator, "the strict validators do not use the float64validator package")
}

func TestCrdv1InclusiveNumberBoundsAreInclusive(t *testing.T) {
	imports := &AdditionalImports{}
	extractor := &crdv1ValidatorExtractor{
		property: &apiextensionsv1.JSONSchemaProps{
			Type:    "number",
			Minimum: pointerTo(0.5),
			Maximum: pointerTo(1.5),
		},
		imports: imports,
	}

	assert.Equal(t, []string{
		"float64validator.AtLeast(0.5)",
		"float64validator.AtMost(1.5)",
	}, upstreamValidators(extractor))
	assert.True(t, imports.Float64Validator)
}

func TestCrdv1ExclusiveIntegerBoundsAreShifted(t *testing.T) {
	extractor := &crdv1ValidatorExtractor{
		property: &apiextensionsv1.JSONSchemaProps{
			Type:             "integer",
			Minimum:          pointerTo(0.0),
			ExclusiveMinimum: true,
			Maximum:          pointerTo(10.0),
			ExclusiveMaximum: true,
		},
		imports: &AdditionalImports{},
	}

	assert.Equal(t, []string{
		"int64validator.AtLeast(1)",
		"int64validator.AtMost(9)",
	}, upstreamValidators(extractor))
}

func TestCrdv1StringLengthsCountCharacters(t *testing.T) {
	extractor := &crdv1ValidatorExtractor{
		property: &apiextensionsv1.JSONSchemaProps{
			Type:      "string",
			MinLength: pointerTo(int64(2)),
			MaxLength: pointerTo(int64(3)),
		},
		imports: &AdditionalImports{},
	}

	assert.Equal(t, []string{
		"stringvalidator.UTF8LengthAtLeast(2)",
		"stringvalidator.UTF8LengthAtMost(3)",
	}, upstreamValidators(extractor))
}

func TestOpenapiv2ExclusiveNumberBoundsAreStrict(t *testing.T) {
	imports := &AdditionalImports{}
	extractor := &openapiv2ValidatorExtractor{
		property: &base.Schema{
			Type:             []string{"number"},
			Minimum:          pointerTo(0.0),
			ExclusiveMinimum: &base.DynamicValue[bool, float64]{A: true},
			Maximum:          pointerTo(1.0),
			ExclusiveMaximum: &base.DynamicValue[bool, float64]{A: true},
		},
		imports: imports,
	}

	assert.Equal(t, []string{
		"validators.Float64GreaterThanValidator(0)",
		"validators.Float64LessThanValidator(1)",
	}, upstreamValidators(extractor))
	assert.False(t, imports.Float64Validator, "the strict validators do not use the float64validator package")
}

func TestOpenapiv2BoundsWithoutExclusiveFieldsAreInclusive(t *testing.T) {
	tests := map[string][]string{
		"integer": {"int64validator.AtLeast(0)", "int64validator.AtMost(5)"},
		"number":  {"float64validator.AtLeast(0)", "float64validator.AtMost(5)"},
	}
	for propertyType, expected := range tests {
		t.Run(propertyType, func(t *testing.T) {
			extractor := &openapiv2ValidatorExtractor{
				property: &base.Schema{
					Type:    []string{propertyType},
					Minimum: pointerTo(0.0),
					Maximum: pointerTo(5.0),
				},
				imports: &AdditionalImports{},
			}

			assert.Equal(t, expected, upstreamValidators(extractor))
		})
	}
}

func TestOpenapiv2StringLengthsCountCharacters(t *testing.T) {
	extractor := &openapiv2ValidatorExtractor{
		property: &base.Schema{
			Type:      []string{"string"},
			MinLength: pointerTo(int64(2)),
			MaxLength: pointerTo(int64(3)),
		},
		imports: &AdditionalImports{},
	}

	assert.Equal(t, []string{
		"stringvalidator.UTF8LengthAtLeast(2)",
		"stringvalidator.UTF8LengthAtMost(3)",
	}, upstreamValidators(extractor))
}

func TestUTF8LengthAcceptsMultiByteCharacters(t *testing.T) {
	request := validator.StringRequest{
		Path:           path.Root("test"),
		PathExpression: path.MatchRoot("test"),
		ConfigValue:    types.StringValue("äää"),
	}
	response := validator.StringResponse{}
	stringvalidator.UTF8LengthAtMost(3).ValidateString(context.Background(), request, &response)

	assert.False(t, response.Diagnostics.HasError(), "%v", response.Diagnostics)
}

func TestEscapeRegexPatternRoundTrips(t *testing.T) {
	patterns := []string{
		"abc",
		"`abc",
		"abc`",
		"ab`c",
		"`",
		"a``b",
		"``",
		"a```",
		"a\rb",
		"a\x00b",
		"a\xffb",
		"\uFEFFx",
		"ä+",
		`^\d+\.\w"$`,
	}
	for _, pattern := range patterns {
		t.Run(strconv.Quote(pattern), func(t *testing.T) {
			expression := escapeRegexPattern(pattern)
			result, err := gotypes.Eval(token.NewFileSet(), nil, token.NoPos, expression)
			if assert.NoErrorf(t, err, "expression %s", expression) {
				assert.Equalf(t, pattern, constant.StringVal(result.Value), "expression %s", expression)
			}
		})
	}
}
