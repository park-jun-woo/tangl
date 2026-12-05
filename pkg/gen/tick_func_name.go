//ff:func feature=tangl type=codegen control=sequence
//ff:what tickFuncName — builds a unique unexported name for an every-ticker runner
package gen

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// tickFuncName builds a unique unexported name for an "every" ticker
// runner, seeded from the condition case of its first do statement (falling
// back to "tick" when there is no do statement or the first one is
// unconditional) with the Internal's document index appended for uniqueness.
func tickFuncName(in ast.Internal, idx int) string {
	seed := "tick"
	if len(in.Execs) > 0 && in.Execs[0].Node != "" {
		seed = in.Execs[0].Node
	}
	return fmt.Sprintf("tick%s%d", goIdentExported(seed), idx)
}
