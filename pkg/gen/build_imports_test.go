//ff:func feature=tangl type=codegen control=sequence
//ff:what TestBuildImports — the document's imports, then each helper import not already present (toulmin and strconv deduplicated)
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestBuildImports(t *testing.T) {
	paths := func(specs []importSpec) []string {
		out := make([]string, len(specs))
		for i, s := range specs {
			out[i] = s.Path
		}
		return out
	}
	t.Run("all flags off", func(t *testing.T) {
		specs := buildImports(&genContext{Doc: &ast.Document{}})
		if len(specs) != 1 || specs[0].Alias != "toulmin" {
			t.Errorf("expected only toulmin import, got %+v", specs)
		}
	})

	t.Run("case helper needs toulmin, already imported", func(t *testing.T) {
		specs := buildImports(&genContext{Doc: &ast.Document{}, Flags: genFlags{NeedsCaseHelper: true}})
		if len(specs) != 1 || specs[0].Alias != "toulmin" {
			t.Errorf("expected toulmin once, got %+v", specs)
		}
	})

	t.Run("all flags on", func(t *testing.T) {
		gc := &genContext{Doc: &ast.Document{}, Flags: genFlags{
			NeedsTangl: true, NeedsTime: true, NeedsCompareVal: true, NeedsWalk: true, NeedsItoa: true,
		}}
		want := []string{
			"github.com/park-jun-woo/toulmin/go/pkg/toulmin",
			"github.com/park-jun-woo/tangl/pkg/tangl",
			"time",
			"strconv",
			"fmt",
			"reflect",
			"strings",
		}
		got := paths(buildImports(gc))
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("import %d = %q, want %q", i, got[i], want[i])
			}
		}
	})
}
