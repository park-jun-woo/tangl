//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderDoStmtKo — canonical do statements (한다/쓴다, 한 번만, 받침-selected 로/으로), parse inversion, and the quote-in-key error
package ko

import (
	"reflect"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderDoStmtKo checks the canonical spacing of the do statement — 한 번만
// right after the condition, 로/으로 chosen by the last input's 받침 (ㄹ takes 로),
// 해서 "k" 에 쓴다 for an output — that each rendering parses back to the same
// edge, and that a key holding a double quote is an error.
func TestRenderDoStmtKo(t *testing.T) {
	f := &ast.Ref{Alias: "calc", Name: "Sum"}
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Func: f}, "`X` 면 `calc`.`Sum` 한다"},
		{ast.Exec{Func: f, Once: true, Args: []string{"list", "money"}, Output: "total"},
			"`X` 면 한 번만 \"list\", \"money\" 로 `calc`.`Sum` 해서 \"total\" 에 쓴다"},
		{ast.Exec{Func: f, Args: []string{"금액"}}, "`X` 면 \"금액\" 으로 `calc`.`Sum` 한다"},
		{ast.Exec{Func: f, Args: []string{"서울"}}, "`X` 면 \"서울\" 로 `calc`.`Sum` 한다"},
		{ast.Exec{Func: f, Output: "now", Certainty: &ast.Certainty{Op: "above", Percent: 50}},
			"`X` 확신 50% 초과면 `calc`.`Sum` 해서 \"now\" 에 쓴다"},
	}
	for _, c := range cases {
		c.e.Kind, c.e.Node, c.e.Line = ast.DoExec, "X", 1
		got, err := renderDoStmtKo(c.e)
		if err != nil || got != c.want {
			t.Errorf("renderDoStmtKo(%+v) = %q, %v; want %q", c.e, got, err, c.want)
			continue
		}
		verb := "한다"
		if c.e.Output != "" {
			verb = "쓴다"
		}
		back, err := parseDoExecKo(strings.TrimSuffix(got, verb), c.e.Output != "", 1, "t.md")
		if err != nil || !reflect.DeepEqual(back, c.e) {
			t.Errorf("%q parses back to %+v, %v; want %+v", got, back, err, c.e)
		}
	}
	for _, e := range []ast.Exec{
		{Kind: ast.DoExec, Func: f, Node: "X", Args: []string{"a\"b"}},
		{Kind: ast.DoExec, Func: f, Node: "X", Output: "a\"b"},
	} {
		if _, err := renderDoStmtKo(e); err == nil {
			t.Errorf("%+v: expected quote-in-key error", e)
		}
	}
	if _, err := renderDoStmtKo(ast.Exec{Kind: ast.DoExec, Func: f, Node: "X", Certainty: &ast.Certainty{Op: "bogus"}}); err == nil {
		t.Error("expected unknown certainty operator error")
	}
}
