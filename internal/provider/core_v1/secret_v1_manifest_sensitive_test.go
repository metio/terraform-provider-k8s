/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package core_v1_test

import (
	"testing"

	fwdatasource "github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/metio/terraform-provider-k8s/internal/provider/core_v1"
)

func TestSecretV1Manifest_SensitiveAttributes(t *testing.T) {
	response := &fwdatasource.SchemaResponse{}
	core_v1.NewSecretV1Manifest().Schema(t.Context(), fwdatasource.SchemaRequest{}, response)

	for name, want := range map[string]bool{
		"yaml":        true,
		"data":        true,
		"string_data": true,
		"immutable":   false,
		"type":        false,
		"metadata":    false,
	} {
		attribute, ok := response.Schema.Attributes[name]
		if !ok {
			t.Errorf("attribute %s is missing", name)
			continue
		}
		if got := attribute.IsSensitive(); got != want {
			t.Errorf("attribute %s: IsSensitive() = %t, want %t", name, got, want)
		}
	}
}
