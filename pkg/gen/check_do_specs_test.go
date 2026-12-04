//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestCheckDoSpecs — a do edge with arguments or an output is rejected; plain do, undo and run pass
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestCheckDoSpecs checks that checkDoSpecs accepts a node whose do edges carry
// neither arguments nor an output (together with undo and run edges), and
// rejects a do edge with arguments or with an output, naming the case, node,
// and line.
func TestCheckDoSpecs(t *testing.T) {
	f := &ast.Ref{Alias: "calc", Name: "Sum"}
	ok := []ast.Exec{{Kind: ast.DoExec, Func: f}, {Kind: ast.UndoExec, Func: f}, {Kind: ast.RunExec, Case: "c"}}
	if err := checkDoSpecs("c", "n", ok); err != nil {
		t.Fatalf("plain execs rejected: %v", err)
	}
	bad := []ast.Exec{
		{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{{Name: "list", Kind: ast.CtxArg, Value: "list"}}, Line: 7},
		{Kind: ast.DoExec, Func: f, Output: &ast.DoOutput{Key: "total", Name: "total"}, Line: 7},
	}
	for _, e := range bad {
		err := checkDoSpecs("c", "n", []ast.Exec{{Kind: ast.DoExec, Func: f}, e})
		if err == nil || !strings.Contains(err.Error(), `case "c" node "n" line 7: do calc.Sum`) {
			t.Errorf("%+v: got %v", e, err)
		}
	}
}
