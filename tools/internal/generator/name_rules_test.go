/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package generator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenAPIv2PathSegmentNameKinds(t *testing.T) {
	var names []string
	for _, data := range ConvertOpenAPIv2(ParseOpenAPIv2Files("../../../schemas/openapi_v2/")) {
		if data.PathSegmentName {
			names = append(names, data.ResourceTypeName)
		}
	}

	assert.ElementsMatch(t, []string{
		"certificates_k8s_io_certificate_signing_request_v1",
		"policy_pod_disruption_budget_v1",
		"rbac_authorization_k8s_io_cluster_role_binding_v1",
		"rbac_authorization_k8s_io_cluster_role_v1",
		"rbac_authorization_k8s_io_role_binding_v1",
		"rbac_authorization_k8s_io_role_v1",
	}, names)
}

func TestHasPathSegmentNameKeysOnGroupAndKind(t *testing.T) {
	tests := map[string]struct {
		group string
		kind  string
		want  bool
	}{
		"RBAC role":                      {group: "rbac.authorization.k8s.io", kind: "Role", want: true},
		"pod disruption budget":          {group: "policy", kind: "PodDisruptionBudget", want: true},
		"IAM role":                       {group: "iam.services.k8s.aws", kind: "Role", want: false},
		"role of the core group":         {group: "", kind: "Role", want: false},
		"pod disruption budget of a CRD": {group: "policy.karmada.io", kind: "PodDisruptionBudget", want: false},
		"unknown kind in the RBAC group": {group: "rbac.authorization.k8s.io", kind: "Unknown", want: false},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, test.want, hasPathSegmentName(test.group, test.kind))
		})
	}
}
