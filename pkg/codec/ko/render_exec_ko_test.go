//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderExecKo — renderExecKo covers do 한다/쓴다 with 한 번만·확신·inputs·output, undo 로/으로, and run edges
package ko

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderExecKo checks the do statement (plain, 한 번만, 한 번만+확신, with inputs
// and an output), undo (with 받침-selected 로/으로), and run forms, plus the
// unknown-kind error and undo/run edges carrying inputs or an output.
func TestRenderExecKo(t *testing.T) {
	arm := &ast.Ref{Alias: "팔", Name: "placeCup"}
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Kind: ast.DoExec, Func: arm, Node: "주문 접수"},
			"`주문 접수` 면 `팔`.`placeCup` 한다"},
		{ast.Exec{Kind: ast.DoExec, Func: arm, Node: "주문 접수", Once: true},
			"`주문 접수` 면 한 번만 `팔`.`placeCup` 한다"},
		{ast.Exec{Kind: ast.DoExec, Func: arm, Node: "주문 접수", Once: true, Certainty: &ast.Certainty{Op: "at least", Percent: 75}},
			"`주문 접수` 확신 75% 이상이면 한 번만 `팔`.`placeCup` 한다"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "Math", Name: "Sum"}, Args: []string{"list", "money"}, Output: "total", Node: "X", Once: true},
			"`X` 면 한 번만 \"list\", \"money\" 로 `Math`.`Sum` 해서 \"total\" 에 쓴다"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "Mail", Name: "Send"}, Args: []string{"user"}, Node: "X"},
			"`X` 면 \"user\" 로 `Mail`.`Send` 한다"},
		{ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "Time", Name: "Now"}, Output: "now", Node: "X"},
			"`X` 면 `Time`.`Now` 해서 \"now\" 에 쓴다"},
		{ast.Exec{Kind: ast.DoExec, Func: arm, Args: []string{"금액"}, Node: "주문 접수", Once: true, Certainty: &ast.Certainty{Op: "at least", Percent: 75}},
			"`주문 접수` 확신 75% 이상이면 한 번만 \"금액\" 으로 `팔`.`placeCup` 한다"},
		{ast.Exec{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "은행", Name: "refund"}, Node: "잔액 충분"},
			"`잔액 충분` 이면 `은행`.`refund` 로 되돌린다"},
		{ast.Exec{Kind: ast.RunExec, Case: "입금 가능", Node: "잔액 충분"},
			"`잔액 충분` 이면 `입금 가능` 진행한다"},
	}
	for _, c := range cases {
		got, err := renderExecKo(c.e)
		if err != nil {
			t.Errorf("renderExecKo(%+v): %v", c.e, err)
			continue
		}
		if got != c.want {
			t.Errorf("renderExecKo(%+v) = %q, want %q", c.e, got, c.want)
		}
	}
	if _, err := renderExecKo(ast.Exec{Kind: ast.UndoExec, Func: arm, Node: "n", Args: []string{"a"}}); err == nil {
		t.Error("renderExecKo accepted an undo edge carrying inputs")
	}
	if _, err := renderExecKo(ast.Exec{Kind: ast.RunExec, Case: "c", Node: "n", Output: "k"}); err == nil {
		t.Error("renderExecKo accepted a run edge carrying an output")
	}
	if _, err := renderExecKo(ast.Exec{Kind: ast.ExecKind(99), Node: "n"}); err == nil {
		t.Error("renderExecKo accepted an unknown ExecKind")
	}
	if _, err := renderExecKo(ast.Exec{Kind: ast.DoExec, Func: arm, Node: "주문 접수", Certainty: &ast.Certainty{Op: "bogus", Percent: 1}}); err == nil {
		t.Error("renderExecKo accepted a DoExec with an unknown certainty operator")
	}
}
