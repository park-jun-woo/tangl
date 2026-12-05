//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestRenderHelperFile — the helpers and their imports in a formatted file; a package clause that is not Go is an error
package gen

import (
	"strings"
	"testing"
)

func TestRenderHelperFile(t *testing.T) {
	got, err := renderHelperFile("shop", genFlags{NeedsCaseHelper: true, NeedsWalk: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"package shop\n", `"reflect"`, `"strings"`, "toulmin \"github.com/park-jun-woo/toulmin/go/pkg/toulmin\"", "func tanglCaseVerdict(", "func tanglWalk("} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if _, err := renderHelperFile("not go", genFlags{}); err == nil {
		t.Error("invalid package clause: expected a format error")
	}
}
