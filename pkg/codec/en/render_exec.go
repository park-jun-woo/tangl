//ff:func feature=tangl type=parser control=selection
//ff:what renderExec — render an execution edge (do … [once] [from/into] when, undo, run)
package en

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderExec renders an execution edge back to its surface form by kind:
// "do <ref> [once] [from "a", "b"] [into "k"] when `<node>` [if <op> N% certain]"
// (renderDoStmt), "undo <ref> when `<node>`", or "run `<case>` when `<node>`".
// Inputs/output belong to a do edge only; an undo/run edge carrying them is an
// error. It inverts parseDoExec/parseUndoExec/parseRunExec.
func renderExec(e ast.Exec) (string, error) {
	if (len(e.Args) > 0 || e.Output != "") && e.Kind != ast.DoExec {
		return "", fmt.Errorf("en: %s edge carries inputs/output; only a do edge takes them", e.Kind)
	}
	switch e.Kind {
	case ast.DoExec:
		return renderDoStmt(e)
	case ast.UndoExec:
		return "undo " + renderRef(*e.Func) + " when `" + e.Node + "`", nil
	case ast.RunExec:
		return "run `" + e.Case + "` when `" + e.Node + "`", nil
	default:
		return "", fmt.Errorf("en: unknown ExecKind %d", int(e.Kind))
	}
}
