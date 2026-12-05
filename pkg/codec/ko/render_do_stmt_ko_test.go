//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderDoStmtKo — canonical do statements (conditional and unconditional, 한다/쓴다, 한 번만, argument block, 을/를 by 받침), parse inversion, and errors
package ko

import (
	"reflect"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderDoStmtKo checks the canonical spacing of the do statement — 한 번만
// right after the condition, '{name: value, …} 로', 해서 맥락["k"] 에 name 을/를 쓴다
// with 을/를 chosen by the name's 받침 — that each rendering parses back to the
// same edge, and that an unrenderable output key or argument, and an unnamed output, are
// errors.
func TestRenderDoStmtKo(t *testing.T) {
	f := &ast.Ref{Alias: "math", Name: "Sum"}
	args := []ast.DoArg{{Name: "list", Kind: ast.CtxArg, Value: "list"}, {Name: "key", Kind: ast.StringArg, Value: "money"}, {Name: "n", Kind: ast.NumberArg, Value: "3"}}
	cases := []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Func: f}, "`X` 면 `math`.`Sum` 한다"},
		{ast.Exec{Func: f, Once: true, Args: args, Output: &ast.DoOutput{Key: "total", Name: "total"}},
			"`X` 면 한 번만 {list: 맥락[\"list\"], key: \"money\", n: 3} 로 `math`.`Sum` 해서 맥락[\"total\"] 에 total 를 쓴다"},
		{ast.Exec{Func: f, Output: &ast.DoOutput{Key: "합", Name: "합계"}, Certainty: &ast.Certainty{Op: "above", Percent: 50}},
			"`X` 확신 50% 초과면 `math`.`Sum` 해서 맥락[\"합\"] 에 합계 를 쓴다"},
		{ast.Exec{Func: f, Output: &ast.DoOutput{Key: "k", Name: "결과"}}, "`X` 면 `math`.`Sum` 해서 맥락[\"k\"] 에 결과 를 쓴다"},
		{ast.Exec{Func: f, Output: &ast.DoOutput{Key: "k", Name: "값"}}, "`X` 면 `math`.`Sum` 해서 맥락[\"k\"] 에 값 을 쓴다"},
		{ast.Exec{Func: f, Args: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}}, Output: &ast.DoOutput{Key: "user", Sub: "token", Name: "token"}},
			"`X` 면 {id: 맥락[\"user\"][\"id\"]} 로 `math`.`Sum` 해서 맥락[\"user\"][\"token\"] 에 token 를 쓴다"},
	}
	for _, c := range cases {
		c.e.Kind, c.e.Node, c.e.Line = ast.DoExec, "X", 1
		got, err := renderDoStmtKo(c.e)
		if err != nil || got != c.want {
			t.Errorf("renderDoStmtKo(%+v) = %q, %v; want %q", c.e, got, err, c.want)
			continue
		}
		verb := "한다"
		if c.e.Output != nil {
			verb = "쓴다"
		}
		back, err := parseDoExecKo(strings.TrimSuffix(got, verb), c.e.Output != nil, 1, "t.md")
		if err != nil || !reflect.DeepEqual(back, c.e) {
			t.Errorf("%q parses back to %+v, %v; want %+v", got, back, err, c.e)
		}
	}
	for _, e := range []ast.Exec{
		{Kind: ast.DoExec, Func: f, Node: "X", Args: []ast.DoArg{{Name: "a", Kind: ast.StringArg, Value: "x\"y"}}},
		{Kind: ast.DoExec, Func: f, Node: "X", Output: &ast.DoOutput{Key: "a\"b", Name: "n"}},
		{Kind: ast.DoExec, Func: f, Node: "X", Certainty: &ast.Certainty{Op: "bogus"}},
		{Kind: ast.DoExec, Func: f, Node: "X", Output: &ast.DoOutput{Key: "total"}},
	} {
		if _, err := renderDoStmtKo(e); err == nil {
			t.Errorf("%+v: expected error", e)
		}
	}
	for _, c := range []struct {
		e    ast.Exec
		want string
	}{
		{ast.Exec{Func: f}, "`math`.`Sum` 한다"},
		{ast.Exec{Func: &ast.Ref{Name: "F"}, Once: true}, "한 번만 `F` 한다"},
		{ast.Exec{Func: f, Args: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "me", Sub: "sid"}}, Output: &ast.DoOutput{Key: "sess", Name: "sess"}},
			"{id: 맥락[\"me\"][\"sid\"]} 로 `math`.`Sum` 해서 맥락[\"sess\"] 에 sess 를 쓴다"},
	} {
		c.e.Kind, c.e.Line = ast.DoExec, 1
		got, err := renderDoStmtKo(c.e)
		if err != nil || got != c.want {
			t.Errorf("unconditional renderDoStmtKo(%+v) = %q, %v; want %q", c.e, got, err, c.want)
		}
	}
	if _, err := renderDoStmtKo(ast.Exec{Kind: ast.DoExec, Func: f, Unless: true}); err == nil {
		t.Error("unless without a condition: expected error")
	}
}
