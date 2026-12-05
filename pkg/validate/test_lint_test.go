//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestLint — Internal-reachable unguarded do edges warn, the migrated fixtures stay silent
package validate

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/parser"
)

// TestLint checks that a case reached from a tangl:Internal tick loop holding a
// `do log.CoffeeStatus when 'brewing complete'` with no `once` guard draws the
// unguarded-do warning — the previous case-attached form, built by hand since
// the parsers no longer accept do in a case — while the americano, access and
// transfer fixtures (cases only judge; do statements live in provides bodies)
// produce none.
func TestLint(t *testing.T) {
	legacy := &ast.Document{Path: "a.md",
		Cases: []ast.Case{{Name: "can serve coffee", Execs: []ast.Exec{
			{Kind: ast.DoExec, Func: &ast.Ref{Alias: "log", Name: "CoffeeStatus"}, Node: "brewing complete", Line: 7},
		}}},
		Internals: []ast.Internal{{Kind: ast.EveryTick, Interval: "1s", Runs: []string{"can serve coffee"}}},
	}
	warnings := Lint(legacy)
	if len(warnings) != 1 || !strings.Contains(warnings[0], "a.md:7: warning: case \"can serve coffee\" do") {
		t.Errorf("Lint(legacy) = %v, want one unguarded-do warning", warnings)
	}

	for _, p := range []string{"../parser/testdata/americano.md", "../parser/testdata/access.md", "../parser/testdata/transfer.md"} {
		doc, err := parser.Parse(p)
		if err != nil {
			t.Fatalf("Parse(%s): %v", p, err)
		}
		if w := Lint(doc); len(w) != 0 {
			t.Errorf("Lint(%s) = %v, want no warnings", p, w)
		}
	}
}
