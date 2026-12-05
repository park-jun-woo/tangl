//ff:func feature=tangl type=validator control=selection
//ff:what gateWarning — the advisory for one do statement's certainty gate outside (50%, 100%]
package validate

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// gateWarning returns the warning for e's certainty gate when it can never pass
// or always passes (certaintyGateReach); owner (`case "x"`, `provides "x"` or `internal line N`)
// prefixes the message. ok is false when e has no gate or the gate is in range.
func gateWarning(path, owner string, e ast.Exec) (string, bool) {
	if e.Certainty == nil {
		return "", false
	}
	never, always := certaintyGateReach(*e.Certainty)
	switch {
	case never:
		return fmt.Sprintf("%s:%d: warning: %s gate 'if %s %d%% certain' never passes: a handler fires only above 50%% certain",
			path, e.Line, owner, e.Certainty.Op, e.Certainty.Percent), true
	case always:
		return fmt.Sprintf("%s:%d: warning: %s gate 'if %s %d%% certain' always passes: a handler fires only above 50%% certain",
			path, e.Line, owner, e.Certainty.Op, e.Certainty.Percent), true
	default:
		return "", false
	}
}
