//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestCheckDir — checkDir runs the package check in every TANGL package under a directory, nested ones included, and skips the rest
package tanglcli

import (
	"path/filepath"
	"testing"
)

// TestCheckDir checks the tree of writeCheckTree: package orders gives its
// package-rule TGV-030, the nested package refunds its TGV-002, the clean
// package billing and the directories without TANGL documents nothing; the
// clean package's documents get the Funcs check (no error here). A directory
// without TANGL documents gives nothing at all.
func TestCheckDir(t *testing.T) {
	root := writeCheckTree(t)
	diags, ferrs := checkDir(root)
	if ferrs != nil {
		t.Errorf("funcs errors = %v, want none", ferrs)
	}
	got := map[string]string{}
	for _, d := range diags {
		rel, _ := filepath.Rel(root, d.Path)
		got[rel] = d.Code
	}
	want := map[string]string{
		filepath.Join("orders", "b.md"):                       "TGV-030",
		filepath.Join("billing", "nested", "refunds", "r.md"): "TGV-002",
	}
	if len(got) != len(want) || got[filepath.Join("orders", "b.md")] != "TGV-030" || got[filepath.Join("billing", "nested", "refunds", "r.md")] != "TGV-002" {
		t.Errorf("diagnostics = %v, want %v", diags, want)
	}

	if diags, ferrs := checkDir(filepath.Join(root, "notes")); len(diags) != 0 || ferrs != nil {
		t.Errorf("notes: %v, %v, want nothing", diags, ferrs)
	}
}
