/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package fetcher

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDownloadOpenAPIv2TriesEverySourceAndReportsFailures(t *testing.T) {
	const downloaded = `{"swagger":"2.0","paths":{}}`
	failing := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	working := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(downloaded))
		assert.NoError(t, err)
	})

	original := OpenAPIv2Sources
	t.Cleanup(func() { OpenAPIv2Sources = original })
	OpenAPIv2Sources = []UpstreamSource{
		{ProjectName: "a/failing", URLs: []string{failing}},
		{ProjectName: "b/working", URLs: []string{working}},
	}

	directory := t.TempDir()
	failingTarget := filepath.Join(directory, "a", "failing", "swagger.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(failingTarget), 0o750))
	require.NoError(t, os.WriteFile(failingTarget, []byte(existingSchema), 0o600))

	err := DownloadOpenAPIv2(directory, "")

	require.Error(t, err)
	assert.Contains(t, err.Error(), failing)
	assertFileContent(t, failingTarget, existingSchema)
	assertFileContent(t, filepath.Join(directory, "b", "working", "swagger.json"), downloaded)
}
