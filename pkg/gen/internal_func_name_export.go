//ff:func feature=tangl type=codegen control=selection
//ff:what InternalFuncName — the package-level function name gen emits for the idx-th Internal entry of document subject
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// InternalFuncName returns the unexported function name gen emits for the
// idx-th tangl:Internal entry of the document named subject (its
// tangl:Subject document name): the "every" ticker runner (tickFuncName) or
// the "on" event handler (internalFuncName). Exported for validate's
// identifier-collision checks.
func InternalFuncName(subject string, in ast.Internal, idx int) string {
	switch in.Kind {
	case ast.EveryTick:
		return tickFuncName(subject, in, idx)
	default:
		return internalFuncName("on", subject, in.Event, idx)
	}
}
