//ff:func feature=tangl type=util control=sequence
//ff:what TestPackageLoaderLinkSees — every See of every document of a package is resolved
package registry

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestPackageLoaderLinkSees(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "one", "o.md"), "## tangl:Subject\n- this document is `o` of `one`\n")
	writeTestFile(t, filepath.Join(root, "two", "w.md"), "## tangl:Subject\n- this document is `w` of `two`\n")
	app := filepath.Join(root, "app")
	a := &packageDoc{Tangl: make(map[string]*tanglPackage), AST: &ast.Document{Sees: []ast.See{
		{Alias: "one", Package: "../one"},
		{Alias: "go", Package: "../none"},
	}}}
	b := &packageDoc{Tangl: make(map[string]*tanglPackage), AST: &ast.Document{Sees: []ast.See{
		{Alias: "two", Package: "../two"},
	}}}
	p := &tanglPackage{Dir: app, Abs: app, Docs: []*packageDoc{a, b}}
	l := &packageLoader{pkgs: make(map[string]*tanglPackage)}
	l.linkSees(p)
	if len(a.Tangl) != 1 || a.Tangl["one"] == nil || len(b.Tangl) != 1 || b.Tangl["two"] == nil {
		t.Fatalf("a = %v, b = %v", a.Tangl, b.Tangl)
	}
}
