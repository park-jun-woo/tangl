//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestApplyEndpointExec — a do statement is appended; a do syntax error, an undo, and a non-exec statement are errors
package parser

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestApplyEndpointExec(t *testing.T) {
	ep := ast.Endpoint{Name: "p"}
	if err := applyEndpointExec(&ep, item{Text: "do `f` once unless `c`", Line: 2}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ep.Execs) != 1 || ep.Execs[0].Kind != ast.DoExec || !ep.Execs[0].Unless || !ep.Execs[0].Once || ep.Execs[0].Line != 2 {
		t.Fatalf("unexpected Execs %+v", ep.Execs)
	}
	for _, tc := range []struct{ text, want string }{
		{"do `f` sometime `c`", "f.md:3: expected 'when' or 'unless' in do edge"},
		{"undo `f` when `c`", `f.md:3: provides "p": undo is not accepted in a provides body`},
		{"`x` is a general rule", "f.md:3: unrecognized provides statement: \"`x` is a general rule\""},
	} {
		err := applyEndpointExec(&ep, item{Text: tc.text, Line: 3}, "f.md")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: expected %q, got %v", tc.text, tc.want, err)
		}
	}
	if len(ep.Execs) != 1 {
		t.Fatalf("rejected statements must not be appended: %+v", ep.Execs)
	}
}
