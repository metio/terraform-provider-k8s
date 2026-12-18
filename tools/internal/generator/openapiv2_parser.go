/*
 * SPDX-FileCopyrightText: The terraform-provider-k8s Authors
 * SPDX-License-Identifier: 0BSD
 */

package generator

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/pb33f/libopenapi"
	v2high "github.com/pb33f/libopenapi/datamodel/high/v2"
)

func ParseOpenAPIv2Files(basePath string) []v2high.Swagger {
	schemas, err := walkOpenAPIv2Files(basePath)
	if err != nil {
		log.Fatal(err)
	}

	return schemas
}

func walkOpenAPIv2Files(basePath string) ([]v2high.Swagger, error) {
	schemas := make([]v2high.Swagger, 0)

	err := filepath.WalkDir(basePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".json") {
			fileContent, readErr := os.ReadFile(path) // #nosec G122,G304 -- reads the schemas checked into this repository
			if readErr != nil {
				return readErr
			}
			document, docErr := libopenapi.NewDocument(fileContent)
			if docErr != nil {
				return docErr
			}
			docModel, buildErr := document.BuildV2Model()
			if buildErr != nil {
				panic(fmt.Sprintf("cannot create v2 model from document %s: %v", path, buildErr))
			}
			schemas = append(schemas, docModel.Model)
		}
		return nil
	})

	return schemas, err
}
