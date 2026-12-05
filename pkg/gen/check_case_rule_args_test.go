//ff:func feature=tangl type=codegen control=sequence
//ff:what TestCheckCaseRuleArgs — nodes with valid or no args pass; the first node with a bad arg is named in the error
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCheckCaseRuleArgs(t *testing.T) {
	c := ast.Case{Name: "login", Nodes: []ast.Node{
		{Name: "plain", Line: 2},
		{Name: "matches", Args: []ast.DoArg{{Name: "hash", Kind: ast.CtxArg, Value: "user", Sub: "hash"}}, Line: 3},
	}}
	if err := checkCaseRuleArgs(c); err != nil {
		t.Fatalf("valid case rejected: %v", err)
	}
	c.Nodes = append(c.Nodes, ast.Node{Name: "bad", Line: 4, Args: []ast.DoArg{{Name: "o", Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.CtxArg, Value: "k"}}}}})
	err := checkCaseRuleArgs(c)
	if err == nil || !strings.HasPrefix(err.Error(), `gen: case "login" node "bad" line 4: rule argument "o" reads ctx inside an object/array`) {
		t.Errorf("got %v", err)
	}
}
