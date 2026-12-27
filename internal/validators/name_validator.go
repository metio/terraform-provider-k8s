/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package validators

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"k8s.io/apimachinery/pkg/api/validate/content"
	apiValidation "k8s.io/apimachinery/pkg/api/validation"
)

type nameValidator struct {
	description string
	validate    func(name string) []string
}

var _ validator.String = &nameValidator{}

// NameValidator checks that a name is a lowercase RFC 1123 subdomain, the rule Kubernetes applies to most kinds.
func NameValidator() validator.String {
	return nameValidator{
		description: "name must be a lowercase RFC 1123 subdomain",
		validate: func(name string) []string {
			return apiValidation.NameIsDNSSubdomain(name, false)
		},
	}
}

// PathSegmentNameValidator checks that a name can be used as a segment of a URL path, the only rule Kubernetes applies
// to kinds such as the RBAC roles and bindings. Names may contain colons and upper case letters and have no length limit.
func PathSegmentNameValidator() validator.String {
	return nameValidator{
		description: "name may not be '.' or '..' and may not contain '/' or '%'",
		validate:    content.IsPathSegmentName,
	}
}

func (validator nameValidator) Description(_ context.Context) string {
	return validator.description
}

func (validator nameValidator) MarkdownDescription(ctx context.Context) string {
	return validator.Description(ctx)
}

func (validator nameValidator) ValidateString(ctx context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	value := request.ConfigValue.ValueString()

	if value == "" {
		return
	}

	for _, msg := range validator.validate(value) {
		response.Diagnostics.Append(validatordiag.InvalidAttributeValueDiagnostic(
			request.Path,
			msg,
			value,
		))
	}
}
