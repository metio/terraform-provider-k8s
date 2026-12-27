/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package generator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openAPIv2TemplateData(t *testing.T, resourceTypeName string) *TemplateData {
	t.Helper()
	for _, data := range ConvertOpenAPIv2(ParseOpenAPIv2Files("../../../schemas/openapi_v2/")) {
		if data.ResourceTypeName == resourceTypeName {
			return data
		}
	}
	require.Failf(t, "missing template data", "no resource type %s in the OpenAPI v2 schemas", resourceTypeName)
	return nil
}

func sensitivePropertyNames(properties []*Property) []string {
	var names []string
	for _, property := range properties {
		if property.Sensitive {
			names = append(names, property.Name)
		}
		names = append(names, sensitivePropertyNames(property.Properties)...)
	}
	return names
}

func TestOpenAPIv2SecretIsSensitive(t *testing.T) {
	secret := openAPIv2TemplateData(t, "secret_v1")

	assert.True(t, secret.SensitiveYAML)
	assert.ElementsMatch(t, []string{"data", "stringData"}, sensitivePropertyNames(secret.Properties))
}

func TestOpenAPIv2ConfigMapIsNotSensitive(t *testing.T) {
	configMap := openAPIv2TemplateData(t, "config_map_v1")

	assert.False(t, configMap.SensitiveYAML)
	assert.Empty(t, sensitivePropertyNames(configMap.Properties))
}

func TestManifestOutputsMarkSensitiveYAML(t *testing.T) {
	outputs := ParseTemplates("templates/examples/manifest_outputs.tf.tmpl")

	for _, sensitive := range []bool{true, false} {
		var rendered strings.Builder
		require.NoError(t, outputs.Execute(&rendered, &TemplateData{
			FullManifestTypeName: "k8s_example_v1_manifest",
			SensitiveYAML:        sensitive,
		}))

		assert.Equal(t, sensitive, strings.Contains(rendered.String(), "\n  sensitive = true\n}"), rendered.String())
	}
}
