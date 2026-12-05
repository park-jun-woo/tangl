//ff:func feature=tangl type=codegen control=sequence
//ff:what TestNodeFnAliasAndRule — alias checking targets the sibling Checking rule func (keyword alias renamed); bound host rules supply the function (through its memo wrapper)
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestNodeFnAliasAndRule(t *testing.T) {
	gc := &genContext{Doc: &ast.Document{}, Memo: map[string]string{"ratchet.TriesExhausted": "tanglRuleRatchetTriesExhausted"}, Rules: map[string]ast.InlineRule{
		"tries exhausted": {Name: "tries exhausted", Using: &ast.Ref{Alias: "ratchet", Name: "triesExhausted"}},
		"expr":            {Name: "expr", Cond: ast.Compare{Field: "x", Op: "is empty"}},
	}}
	if got := nodeFn(gc, ast.Node{Name: "n", Checking: &ast.Ref{Alias: "gate", Name: "can pass"}}); got != "gate.CheckingCanPass" {
		t.Fatalf("alias checking = %q", got)
	}
	if got := nodeFn(gc, ast.Node{Name: "n", Checking: &ast.Ref{Alias: "error", Name: "can pass"}}); got != "errorpkg.CheckingCanPass" {
		t.Fatalf("keyword alias checking = %q", got)
	}
	if got := nodeFn(gc, ast.Node{Name: "tries exhausted"}); got != "tanglRuleRatchetTriesExhausted" {
		t.Fatalf("bound host rule = %q", got)
	}
	if got := nodeFn(gc, ast.Node{Name: "expr"}); got != "expr" {
		t.Fatalf("expression rule = %q", got)
	}
}
