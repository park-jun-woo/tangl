//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what generatePackage — one TANGL package as one Go package: a .go beside each document and tangl_helpers.go
package tango

import (
	"fmt"
	"path/filepath"

	"github.com/park-jun-woo/tangl/pkg/gen"
)

// helpersFile is the name of the helper file of a generated package.
const helpersFile = "tangl_helpers.go"

// generatePackage generates the documents of p with gen.GeneratePackage (the
// options of each document from generateOptions) and names the files: the Go
// file of a document is its path with the extension replaced by .go
// (goFilePath), the helper file is tangl_helpers.go in p.Dir. The error,
// prefixed with p.Dir, is an import path or the generation that failed.
func generatePackage(p tanglPackage, opts Options) ([]File, error) {
	genOpts, err := generateOptions(p.Docs, opts)
	if err != nil {
		return nil, fmt.Errorf("tango: %s: %w", p.Dir, err)
	}
	srcs, helpers, err := gen.GeneratePackage(p.Docs, genOpts)
	if err != nil {
		return nil, fmt.Errorf("tango: %s: %w", p.Dir, err)
	}
	files := make([]File, 0, len(srcs)+1)
	for i, src := range srcs {
		files = append(files, File{Path: goFilePath(p.Docs[i].Path), Source: src})
	}
	return append(files, File{Path: filepath.Join(p.Dir, helpersFile), Source: helpers}), nil
}
