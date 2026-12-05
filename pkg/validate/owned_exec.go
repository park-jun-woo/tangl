//ff:type feature=tangl type=model
//ff:what ownedExec — one provides/internal body do statement with its owner's message prefix
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// ownedExec is one execution statement of a provides endpoint or an internal
// trigger body, paired with its owner's message prefix (`provides "x"` or
// `internal line N`).
type ownedExec struct {
	Owner string
	Exec  ast.Exec
}
