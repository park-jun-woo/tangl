//ff:func feature=tangl type=util control=sequence
//ff:what TestPackageLoaderLoad — a package reached twice (a diamond) is read once and shared
package registry

import (
	"path/filepath"
	"testing"
)

func TestPackageLoaderLoad(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "app", "a.md"), "## tangl:Subject\n- this document is `a` of `app`\n\n## tangl:See\n- see `one` from `../lib`\n- see `two` from `./../lib`\n\n## tangl:Cases\n- in case of `x`\n  1. `r` is a general rule\n")
	writeTestFile(t, filepath.Join(root, "lib", "l.md"), "## tangl:Subject\n- this document is `l` of `lib`\n\n## tangl:Cases\n- in case of `y`\n  1. `r` is a general rule\n")
	l := &packageLoader{pkgs: make(map[string]*tanglPackage)}
	app := l.load(filepath.Join(root, "app"), filepath.Join(root, "app"))
	d := app.Docs[0]
	if len(l.pkgs) != 2 || d.Tangl["one"] == nil || d.Tangl["one"] != d.Tangl["two"] {
		t.Fatalf("pkgs = %v, tangl = %v", l.pkgs, d.Tangl)
	}
	if len(l.stack) != 0 || l.cycles != nil {
		t.Fatalf("stack = %v, cycles = %v", l.stack, l.cycles)
	}
}
