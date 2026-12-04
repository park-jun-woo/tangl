//ff:func feature=tangl type=util control=selection
//ff:what internalFuncName — the function name gen emits for the idx-th Internal entry (mirror of gen's)
package validate

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// internalFuncName mirrors gen.InternalFuncName: tick<FirstCase><idx> for an
// `every` runner (seed "tick" without cases), on<Event><idx> (or on<idx> when
// the event has no identifier) for an `on` handler.
func internalFuncName(in ast.Internal, idx int) string {
	switch {
	case in.Kind == ast.EveryTick && len(in.Runs) > 0:
		return fmt.Sprintf("tick%s%d", goIdentExported(in.Runs[0]), idx)
	case in.Kind == ast.EveryTick && len(in.Checks) > 0:
		return fmt.Sprintf("tick%s%d", goIdentExported(in.Checks[0]), idx)
	case in.Kind == ast.EveryTick:
		return fmt.Sprintf("tickTick%d", idx)
	case goIdentExported(in.Event) == "_":
		return fmt.Sprintf("on%d", idx)
	default:
		return fmt.Sprintf("on%s%d", goIdentExported(in.Event), idx)
	}
}
