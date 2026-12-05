//ff:func feature=tangl type=validator control=sequence
//ff:what caseAt — the source span of a case head statement
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// caseAt returns the span of a case head statement: its Line, Col, EndLine and EndCol.
func caseAt(x ast.Case) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
