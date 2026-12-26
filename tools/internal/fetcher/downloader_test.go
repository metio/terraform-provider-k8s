/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package fetcher

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const existingSchema = `{"swagger":"2.0"}`

func TestDownloadFileKeepsTargetOnFailure(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()

	testCases := map[string]struct {
		url      string
		expected string
	}{
		"server error": {url: serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, err := w.Write([]byte("500: Internal Server Error"))
			assert.NoError(t, err)
		}), expected: "bad status: 500"},
		"empty body": {url: serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}), expected: "empty body"},
		"truncated body": {url: serve(t, func(w http.ResponseWriter, _ *http.Request) {
			conn, _, err := http.NewResponseController(w).Hijack()
			if err != nil {
				t.Errorf("cannot hijack connection: %s", err)
				return
			}
			_, err = conn.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 100\r\n\r\n{\"swagger\":"))
			assert.NoError(t, err)
			assert.NoError(t, conn.Close())
		}), expected: io.ErrUnexpectedEOF.Error()},
		"transport error": {url: closed.URL, expected: "connection refused"},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "swagger.json")
			require.NoError(t, os.WriteFile(target, []byte(existingSchema), 0o600))

			assert.ErrorContains(t, downloadFile(target, testCase.url), testCase.expected)

			assertFileContent(t, target, existingSchema)
			assertOnlyFile(t, target)
		})
	}
}

func TestDownloadFileReplacesTarget(t *testing.T) {
	const downloaded = `{"swagger":"2.0","paths":{}}`
	url := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(downloaded))
		assert.NoError(t, err)
	})
	target := filepath.Join(t.TempDir(), "swagger.json")
	require.NoError(t, os.WriteFile(target, []byte(existingSchema), 0o600))

	require.NoError(t, downloadFile(target, url))

	assertFileContent(t, target, downloaded)
	assertOnlyFile(t, target)
	info, err := os.Stat(target)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), info.Mode().Perm())
}

func serve(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL
}

func assertFileContent(t *testing.T, path string, expected string) {
	t.Helper()
	content, err := os.ReadFile(path) // #nosec G304 -- the path lies in the test's temporary directory
	require.NoError(t, err)
	assert.Equal(t, expected, string(content))
}

func assertOnlyFile(t *testing.T, path string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, filepath.Base(path), entries[0].Name())
}
