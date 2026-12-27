/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package generator

import "slices"

// pathSegmentNameKinds lists, per API group, the kinds whose names Kubernetes only requires to be a valid path segment.
// The names of all other kinds must be DNS subdomains. The API group is part of the key because custom resources reuse
// kinds such as Role with the stricter rule.
var pathSegmentNameKinds = map[string][]string{
	"certificates.k8s.io":       {"CertificateSigningRequest"},
	"policy":                    {"PodDisruptionBudget"},
	"rbac.authorization.k8s.io": {"ClusterRole", "ClusterRoleBinding", "Role", "RoleBinding"},
}

func hasPathSegmentName(group string, kind string) bool {
	return slices.Contains(pathSegmentNameKinds[group], kind)
}
