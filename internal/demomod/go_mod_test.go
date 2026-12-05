//ff:func feature=tangl type=util control=sequence
//ff:what TestGoMod — GoMod pins toulmin's and tanglstd's versions, replaces tangl with the checkout and carries local toulmin and tanglstd replaces
package demomod

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	// Keeps the tanglstd require in go.mod (go mod tidy drops it otherwise):
	// GoMod pins generated demo modules to the tanglstd version required here.
	_ "github.com/park-jun-woo/tanglstd/expression"
)

// TestGoMod checks the rendered go.mod with and without local toulmin and
// tanglstd replaces in the checkout, and the errors for a missing go.mod and a
// go.mod that does not require toulmin or tanglstd.
func TestGoMod(t *testing.T) {
	root := t.TempDir()
	if _, err := GoMod("m", root); err == nil {
		t.Fatal("missing go.mod: expected error")
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("module x\n")
	if _, err := GoMod("m", root); err == nil {
		t.Fatal("no toulmin require: expected error")
	}
	write("module x\n\nrequire " + toulminModule + " v0.9.1\n")
	if _, err := GoMod("m", root); err == nil {
		t.Fatal("no tanglstd require: expected error")
	}
	reqs := "module x\n\nrequire " + toulminModule + " v0.9.1\nrequire " + tanglstdModule + " v0.1.0\n"
	write(reqs)
	got, err := GoMod("m", root)
	if err != nil || !strings.Contains(got, toulminModule+" v0.9.1") || !strings.Contains(got, tanglstdModule+" v0.1.0") || !strings.Contains(got, "replace "+tanglModule+" => "+root) || strings.Contains(got, "replace "+toulminModule) || strings.Contains(got, "replace "+tanglstdModule) {
		t.Fatalf("plain = %q, %v", got, err)
	}
	write(reqs + "\nreplace " + toulminModule + " => /abs/t\nreplace " + tanglstdModule + " => /abs/s\n")
	if got, err := GoMod("m", root); err != nil || !strings.HasSuffix(got, "replace "+toulminModule+" => /abs/t\nreplace "+tanglstdModule+" => /abs/s\n") {
		t.Fatalf("with replace = %q, %v", got, err)
	}
}
