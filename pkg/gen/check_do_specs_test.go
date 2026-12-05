//ff:func feature=tangl type=codegen control=sequence
//ff:what TestCheckDoSpecs — number arguments that fit int64 pass; one that does not is rejected with owner, line and name
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestCheckDoSpecs checks that checkDoSpecs accepts statements whose number
// arguments fit int64 (and non-number arguments, outputs, undo and run), and
// rejects the first number argument int64 cannot hold, naming the owner, line,
// function and argument.
func TestCheckDoSpecs(t *testing.T) {
	f := &ast.Ref{Alias: "calc", Name: "Sum"}
	ok := []ast.Exec{
		{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{{Name: "list", Kind: ast.CtxArg, Value: "list"}, {Name: "max", Kind: ast.NumberArg, Value: "9223372036854775807"}}},
		{Kind: ast.DoExec, Func: f, Output: &ast.DoOutput{Key: "total", Name: "total"}},
		{Kind: ast.UndoExec, Func: f}, {Kind: ast.RunExec, Case: "c"},
	}
	if err := checkDoSpecs(`provides "p"`, ok); err != nil {
		t.Fatalf("valid execs rejected: %v", err)
	}
	big := ast.Exec{Kind: ast.DoExec, Func: f, Args: []ast.DoArg{{Name: "max", Kind: ast.NumberArg, Value: "9223372036854775808"}}, Line: 7}
	err := checkDoSpecs(`provides "p"`, append(ok, big))
	if err == nil || !strings.Contains(err.Error(), `gen: provides "p" line 7: do calc.Sum argument "max": number 9223372036854775808 does not fit int64`) {
		t.Errorf("got %v", err)
	}
}
