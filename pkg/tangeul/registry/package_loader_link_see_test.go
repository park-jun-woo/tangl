//ff:func feature=tangl type=util control=sequence
//ff:what TestPackageLoaderLinkSee — a Go path is left out, an unreadable package recorded, a package on the active path is a load cycle, another TANGL package is loaded
package registry

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestPackageLoaderLinkSee(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "app", "a.md"), "## tangl:Subject\n- this document is `a` of `app`\n\n## tangl:Cases\n- in case of `x`\n  1. `r` is a general rule\n")
	writeTestFile(t, filepath.Join(root, "lib", "l.md"), "## tangl:Subject\n- this document is `l` of `lib`\n\n## tangl:Cases\n- in case of `y`\n  1. `r` is a general rule\n")
	writeTestFile(t, filepath.Join(root, "gopkg", "x.go"), "package gopkg\n")
	writeTestFile(t, filepath.Join(root, "bad", "z.md"), "## tangl:Subject\n")
	if err := os.Chmod(filepath.Join(root, "bad", "z.md"), 0o000); err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(root, "app")
	p := &tanglPackage{Dir: app, Abs: app}
	d := &packageDoc{Path: filepath.Join(app, "a.md"), Tangl: make(map[string]*tanglPackage)}
	l := &packageLoader{pkgs: map[string]*tanglPackage{app: p}, stack: []*tanglPackage{p}}
	l.linkSee(p, d, ast.See{Alias: "gopkg", Package: "../gopkg"})
	l.linkSee(p, d, ast.See{Alias: "bad", Package: "../bad"})
	l.linkSee(p, d, ast.See{Alias: "self", Package: ".", Line: 3})
	l.linkSee(p, d, ast.See{Alias: "lib", Package: "../lib"})
	if _, ok := d.Tangl["gopkg"]; ok {
		t.Fatal("a Go package must not be linked")
	}
	if bad := d.Tangl["bad"]; bad == nil || bad.Err == nil {
		t.Fatalf("bad = %+v", bad)
	}
	if d.Tangl["self"] != p || len(l.cycles) != 1 || l.cycles[0].Code != diag.CodePackageLoad || l.cycles[0].Pos.Line != 3 {
		t.Fatalf("self = %v, cycles = %v", d.Tangl["self"], l.cycles)
	}
	if lib := d.Tangl["lib"]; lib == nil || len(lib.Docs) != 1 || l.pkgs[filepath.Join(root, "lib")] != lib {
		t.Fatalf("lib = %+v", lib)
	}
}
