//ff:func feature=tangl type=analyzer control=sequence
//ff:what TestParsePackageFiles — unknown package, a file that does not parse, non-test files of a package
package gen

import (
	"testing"
)

func TestParsePackageFiles(t *testing.T) {
	const dir = "testdata/funcsmod"
	if got := parsePackageFiles(dir, "example.com/funcsmod/missing"); got != nil {
		t.Errorf("missing: got %d files, want nil", len(got))
	}
	if got := parsePackageFiles(dir, "example.com/funcsmod/broken"); got != nil {
		t.Errorf("broken: got %d files, want nil", len(got))
	}
	got := parsePackageFiles(dir, "example.com/funcsmod/calls")
	if len(got) != 2 || got[0].Name.Name != "calls" || got[1].Name.Name != "calls" {
		t.Fatalf("calls: got %d files, want 2 (fns.go, funcs.go; fns_test.go skipped)", len(got))
	}
}
