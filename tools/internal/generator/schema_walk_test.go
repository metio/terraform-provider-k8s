/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */
package generator

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWalkCRDv1FilesReportsMissingDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")

	crds, err := walkCRDv1Files(missing)

	assert.ErrorContains(t, err, missing)
	assert.Empty(t, crds)
}

func TestWalkOpenAPIv2FilesReportsMissingDirectory(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")

	schemas, err := walkOpenAPIv2Files(missing)

	assert.ErrorContains(t, err, missing)
	assert.Empty(t, schemas)
}
