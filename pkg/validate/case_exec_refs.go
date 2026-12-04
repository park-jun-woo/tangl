//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what caseExecRefs — identifiers a case builder's execution statements reference after all registrations
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
)

// caseExecRefs returns the identifiers the generated do/undo RunOn handlers
// (toulmin, nil, error, tangl for once/undo, the action's ref root) and run
// attachments (<case>Graph) of c reference — all emitted after every node
// variable is declared.
func caseExecRefs(c ast.Case) map[string]bool {
	refs := make(map[string]bool)
	for _, e := range c.Execs {
		if e.Kind == ast.RunExec {
			refs[goIdent(e.Case)+"Graph"] = true
			continue
		}
		refs["toulmin"], refs["nil"], refs["error"] = true, true, true
		refs["tangl"] = refs["tangl"] || e.Once || e.Kind == ast.UndoExec
		if e.Func != nil {
			refs[refRoot(*e.Func)] = true
		}
	}
	return refs
}
