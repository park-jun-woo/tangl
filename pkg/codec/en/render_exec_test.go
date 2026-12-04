//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderExec — renderExec covers do once/from/into/certainty, undo, and run edges
package en

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderExec checks the do (plain, once, once+certainty, from/into), undo,
// and run forms, and that undo/run edges carrying inputs/output are errors.
func TestRenderExec(t *testing.T) {
	fn := &ast.Ref{Alias: "arm", Name: "placeCup"}
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n"}, "do `arm`.`placeCup` when `n`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n", Once: true}, "do `arm`.`placeCup` once when `n`"},
		{ast.Exec{Kind: ast.DoExec, Func: fn, Node: "n", Once: true, Certainty: &ast.Certainty{Op: "at least", Percent: 75}},
			"do `arm`.`placeCup` once when `n` if at least 75% certain"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "Math", Name: "Sum"}, Node: "X", Once: true, Args: []string{"list", "money"}, Output: "total"},
			"do `Math`.`Sum` once from \"list\", \"money\" into \"total\" when `X`"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "Mail", Name: "Send"}, Node: "X", Args: []string{"user"}},
			"do `Mail`.`Send` from \"user\" when `X`"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "Time", Name: "Now"}, Node: "X", Output: "now", Certainty: &ast.Certainty{Op: "above", Percent: 50}},
			"do `Time`.`Now` into \"now\" when `X` if above 50% certain"},
		{ast.Exec{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "bank", Name: "refund"}, Node: "ok"},
			"undo `bank`.`refund` when `ok`"},
		{ast.Exec{Kind: ast.RunExec, Case: "can deposit", Node: "ok"},
			"run `can deposit` when `ok`"},
	}
	for _, tc := range cases {
		got, err := renderExec(tc.e)
		if err != nil {
			t.Errorf("renderExec(%+v): %v", tc.e, err)
			continue
		}
		if got != tc.want {
			t.Errorf("renderExec = %q, want %q", got, tc.want)
		}
	}

	if _, err := renderExec(ast.Exec{Kind: ast.ExecKind(99), Node: "n"}); err == nil {
		t.Error("renderExec accepted an unknown ExecKind")
	}
	if _, err := renderExec(ast.Exec{Kind: ast.UndoExec, Func: fn, Node: "n", Args: []string{"list"}}); err == nil {
		t.Error("renderExec rendered an undo edge carrying inputs")
	}
	if _, err := renderExec(ast.Exec{Kind: ast.RunExec, Case: "c", Node: "n", Output: "k"}); err == nil {
		t.Error("renderExec rendered a run edge carrying an output")
	}
}
