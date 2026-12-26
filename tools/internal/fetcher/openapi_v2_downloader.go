/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package fetcher

import (
	"errors"
	"fmt"
	"log"
	"strings"
)

// DownloadOpenAPIv2 tries every source whose URL contains filter and returns the joined failures.
func DownloadOpenAPIv2(targetDirectory string, filter string) error {
	var errs []error
	for _, source := range OpenAPIv2Sources {
		for _, url := range source.URLs {
			if strings.Contains(url, filter) || filter == "" {
				log.Printf("downloading [%s]", url)
				targetFile := fmt.Sprintf("%s/%s/swagger.json", targetDirectory, source.ProjectName)
				err := downloadFile(targetFile, url)
				if err != nil {
					errs = append(errs, fmt.Errorf("cannot handle [%s]: %w", url, err))
				}
			}
		}
	}
	return errors.Join(errs...)
}
