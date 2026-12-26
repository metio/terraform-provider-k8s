/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package fetcher

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// The timeout covers reading the body and leaves room for the CRD archive, the largest download.
var httpClient = &http.Client{Timeout: 10 * time.Minute}

// downloadFile downloads url to path. An existing file at path is replaced only by a complete, non-empty body of a
// 200 response.
func downloadFile(path string, url string) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	resp, err := httpClient.Get(rawUrl(url))
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	// The temporary file shares the directory of the target so that the rename stays on one filesystem, and its name
	// does not end in .json so that the generator never picks it up.
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.download")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	// CreateTemp restricts the file to its owner, but schemas are public, checked-in data.
	if err := tmp.Chmod(0o644); err != nil {
		return err
	}
	written, err := io.Copy(tmp, resp.Body)
	if err != nil {
		return err
	}
	if written == 0 {
		return errors.New("empty body")
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func rawUrl(url string) string {
	return gitlabRawUrl(githubRawUrl(url))
}
