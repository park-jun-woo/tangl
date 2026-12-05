//ff:func feature=tangl type=codegen control=sequence
//ff:what TestWriteDoBody — steps in order, a require as a Required check, one judgment per case, once keys by do index, trailing return nil, memo scope only when on and a case is judged
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestWriteDoBody(t *testing.T) {
	var w strings.Builder
	reqs := []ast.Require{{Field: "id", Line: 1}}
	execs := []ast.Exec{
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "a"}, Node: "c", Line: 2},
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "b"}, Node: "c", Unless: true, Once: true, Line: 3},
	}
	writeDoBody(&w, "s", "owner", orderBodySteps(reqs, execs), false)
	out := w.String()
	if !strings.HasPrefix(out, "\tif err := tangl.Required(ctx, \"id\"); err != nil {") {
		t.Errorf("require not first: %q", out)
	}
	if n := strings.Count(out, "tanglCaseVerdict(cGraph, ctx)"); n != 1 {
		t.Errorf("case c judged %d times, want 1: %q", n, out)
	}
	if !strings.Contains(out, `"once:s.owner#1"`) || !strings.Contains(out, "if cVerdict <= 0 {") {
		t.Errorf("unless once step missing: %q", out)
	}
	if !strings.HasSuffix(out, "\treturn nil\n") {
		t.Errorf("missing trailing return nil: %q", out)
	}
	if strings.Contains(out, "tanglMemoScope") {
		t.Errorf("memo off: unexpected memo scope: %q", out)
	}
	w.Reset()
	writeDoBody(&w, "s", "owner", orderBodySteps(reqs, execs), true)
	if out := w.String(); !strings.HasPrefix(out, "\tdefer tanglMemoScope(ctx)()\n\tif err := tangl.Required(ctx, \"id\")") {
		t.Errorf("memo on: scope not opened first: %q", out)
	}
	w.Reset()
	writeDoBody(&w, "s", "owner", orderBodySteps(nil, []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "a"}}}), true)
	if out := w.String(); strings.Contains(out, "tanglMemoScope") {
		t.Errorf("memo on, no case judged: unexpected memo scope: %q", out)
	}
}
