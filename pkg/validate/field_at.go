//ff:func feature=tangl type=validator control=sequence
//ff:what fieldAt — the source span of a field statement
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// fieldAt returns the span of a field statement: its Line, Col, EndLine and EndCol.
func fieldAt(x ast.Field) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
