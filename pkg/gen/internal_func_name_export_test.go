//ff:func feature=tangl type=codegen control=sequence
//ff:what TestInternalFuncNameExport — tick runner name for every, handler name for on
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestInternalFuncNameExport(t *testing.T) {
	if got := InternalFuncName(ast.Internal{Kind: ast.EveryTick, Execs: []ast.Exec{{Kind: ast.DoExec, Node: "c"}}}, 1); got != "tickC1" {
		t.Fatalf("every: %q", got)
	}
	if got := InternalFuncName(ast.Internal{Kind: ast.OnEvent, Event: "start"}, 0); got != "onStart0" {
		t.Fatalf("on: %q", got)
	}
}
