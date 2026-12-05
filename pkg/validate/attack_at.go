//ff:func feature=tangl type=validator control=sequence
//ff:what attackAt — the source span of an attack statement
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// attackAt returns the span of an attack statement: its Line, Col, EndLine and EndCol.
func attackAt(x ast.Attack) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
