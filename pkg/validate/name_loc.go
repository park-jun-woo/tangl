//ff:type feature=tangl type=model
//ff:what nameLoc — a declared name paired with its source span, for duplicate checks
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// nameLoc pairs a declared name with its source span for duplicate-name
// and cycle-message reporting.
type nameLoc struct {
	Name string
	At   ast.Span
}
