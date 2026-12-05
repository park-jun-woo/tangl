//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestCheckEndpointExecs — run/check in a provides body, undo/run statements, and unless with a certainty gate are rejected; plain and gated do pass
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCheckEndpointExecs(t *testing.T) {
	f := &ast.Ref{Name: "f"}
	gate := &ast.Certainty{Op: "at least", Percent: 75}
	clean := &ast.Document{Path: "p.md", Provides: []ast.Endpoint{{Name: "ok", Line: 1, Execs: []ast.Exec{
		{Kind: ast.DoExec, Func: f, Node: "c", Line: 2},
		{Kind: ast.DoExec, Func: f, Node: "c", Certainty: gate, Line: 3},
		{Kind: ast.DoExec, Func: f, Node: "c", Unless: true, Line: 4},
	}}}}
	if errs := checkEndpointExecs(clean); len(errs) != 0 {
		t.Fatalf("valid provides body rejected: %v", errs)
	}

	doc := &ast.Document{Path: "p.md", Provides: []ast.Endpoint{
		{Name: "runs", Runs: []string{"c"}, Line: 5},
		{Name: "checks", Checks: []string{"c"}, Line: 6},
		{Name: "bad", Line: 7, Execs: []ast.Exec{
			{Kind: ast.UndoExec, Func: f, Node: "c", Line: 8},
			{Kind: ast.RunExec, Case: "c", Node: "c", Line: 9},
			{Kind: ast.DoExec, Func: f, Node: "c", Unless: true, Certainty: gate, Line: 10},
		}},
	}}
	errs := checkEndpointExecs(doc)
	want := []string{
		`p.md:5: provides "runs": run/check statements are not accepted in a provides body; name the case in a do statement's condition`,
		`p.md:6: provides "checks": run/check statements are not accepted in a provides body; name the case in a do statement's condition`,
		`p.md:8: provides "bad": undo statements are not accepted in a provides body`,
		`p.md:9: provides "bad": run statements are not accepted in a provides body`,
		"p.md:10: provides \"bad\": do unless `c` carries a certainty gate, which unless does not take",
	}
	if len(errs) != len(want) {
		t.Fatalf("got %v, want %d errors", errs, len(want))
	}
	for i, w := range want {
		if errs[i].Error() != w {
			t.Errorf("errs[%d] = %q, want %q", i, errs[i], w)
		}
	}
}
