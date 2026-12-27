/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package generator

import "slices"

// sensitiveAttributes lists, per resource type name, the JSON property paths whose values Terraform must redact.
// The yaml attribute of a listed kind is redacted as well, because the rendered manifest embeds these values.
var sensitiveAttributes = map[string][]string{
	"secret_v1": {
		"data",
		"stringData",
	},
}

func isSensitiveAttribute(terraformResourceName string, propPath string) bool {
	return slices.Contains(sensitiveAttributes[terraformResourceName], propPath)
}

func hasSensitiveAttributes(terraformResourceName string) bool {
	return len(sensitiveAttributes[terraformResourceName]) > 0
}
