//ff:func feature=tangl type=analyzer control=iteration dimension=1
//ff:what parsePackageFiles — locates a Go package from a directory with go/build and parses its non-test files
package gen

import (
	goast "go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"path/filepath"
)

// parsePackageFiles locates importPath as seen from dir (go/build runs the go
// command there, so the module graph of dir's module applies) and parses the
// package's non-test Go files that match the default build context. It
// returns nil when the package cannot be located or a file does not parse.
func parsePackageFiles(dir, importPath string) []*goast.File {
	ctx := build.Default
	ctx.Dir = dir
	pkg, err := ctx.Import(importPath, "", 0)
	if err != nil {
		return nil
	}
	fset := token.NewFileSet()
	var files []*goast.File
	for _, name := range pkg.GoFiles {
		f, err := parser.ParseFile(fset, filepath.Join(pkg.Dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil
		}
		files = append(files, f)
	}
	return files
}
