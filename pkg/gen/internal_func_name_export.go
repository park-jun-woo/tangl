//ff:func feature=tangl type=codegen control=selection
//ff:what InternalFuncName — the package-level function name gen emits for the idx-th Internal entry
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// InternalFuncName returns the unexported function name gen emits for the
// idx-th tangl:Internal entry: the "every" ticker runner (tickFuncName) or the
// "on" event handler (internalFuncName). Exported for validate's
// identifier-collision checks.
func InternalFuncName(in ast.Internal, idx int) string {
	switch in.Kind {
	case ast.EveryTick:
		return tickFuncName(in, idx)
	default:
		return internalFuncName("on", in.Event, idx)
	}
}
