//ff:func feature=tangl type=util control=sequence
//ff:what TestCaseExecRefs — run graph vars, RunOn names, tangl only for once/undo, action roots
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCaseExecRefs(t *testing.T) {
	run := ast.Case{Execs: []ast.Exec{{Kind: ast.RunExec, Case: "can go"}}}
	if got := caseExecRefs(run); !reflect.DeepEqual(got, map[string]bool{"canGoGraph": true}) {
		t.Fatalf("run: %v", got)
	}
	do := ast.Case{Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Alias: "m", Name: "act"}}}}
	if got := caseExecRefs(do); !reflect.DeepEqual(got, map[string]bool{"toulmin": true, "nil": true, "error": true, "tangl": false, "m": true}) {
		t.Fatalf("do: %v", got)
	}
	undo := ast.Case{Execs: []ast.Exec{{Kind: ast.UndoExec}}}
	if got := caseExecRefs(undo); !got["tangl"] {
		t.Fatalf("undo: %v", got)
	}
}
