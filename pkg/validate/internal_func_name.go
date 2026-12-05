//ff:func feature=tangl type=util control=selection
//ff:what internalFuncName — the function name gen emits for the idx-th Internal entry (mirror of gen's)
package validate

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// internalFuncName mirrors gen.InternalFuncName: tick<FirstCondition><idx>
// for an `every` runner, seeded from the condition case of its first do
// statement (seed "tick" when there is none or it is unconditional),
// on<Event><idx> (or on<idx> when the event has no identifier) for an `on`
// handler.
func internalFuncName(in ast.Internal, idx int) string {
	switch {
	case in.Kind == ast.EveryTick && len(in.Execs) > 0 && in.Execs[0].Node != "":
		return fmt.Sprintf("tick%s%d", goIdentExported(in.Execs[0].Node), idx)
	case in.Kind == ast.EveryTick:
		return fmt.Sprintf("tickTick%d", idx)
	case goIdentExported(in.Event) == "_":
		return fmt.Sprintf("on%d", idx)
	default:
		return fmt.Sprintf("on%s%d", goIdentExported(in.Event), idx)
	}
}
