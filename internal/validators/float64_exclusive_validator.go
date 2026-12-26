/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package validators

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// float64ExclusiveValidator compares strictly against its bound, because the
// framework validators only offer the inclusive AtLeast and AtMost.
type float64ExclusiveValidator struct {
	bound   float64
	greater bool
}

var _ validator.Float64 = float64ExclusiveValidator{}

// Float64GreaterThanValidator accepts values strictly greater than minimum.
func Float64GreaterThanValidator(minimum float64) validator.Float64 {
	return float64ExclusiveValidator{bound: minimum, greater: true}
}

// Float64LessThanValidator accepts values strictly less than maximum.
func Float64LessThanValidator(maximum float64) validator.Float64 {
	return float64ExclusiveValidator{bound: maximum, greater: false}
}

func (validator float64ExclusiveValidator) Description(_ context.Context) string {
	if validator.greater {
		return fmt.Sprintf("value must be greater than %v", validator.bound)
	}
	return fmt.Sprintf("value must be less than %v", validator.bound)
}

func (validator float64ExclusiveValidator) MarkdownDescription(ctx context.Context) string {
	return validator.Description(ctx)
}

func (validator float64ExclusiveValidator) ValidateFloat64(ctx context.Context, request validator.Float64Request, response *validator.Float64Response) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	value := request.ConfigValue.ValueFloat64()

	valid := value < validator.bound
	if validator.greater {
		valid = value > validator.bound
	}

	if !valid {
		response.Diagnostics.Append(validatordiag.InvalidAttributeValueDiagnostic(
			request.Path,
			validator.Description(ctx),
			fmt.Sprintf("%v", value),
		))
	}
}
