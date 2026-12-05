//ff:func feature=tangl type=validator control=sequence
//ff:what ruleAt — the source span of a rule statement
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// ruleAt returns the span of a rule statement: its Line, Col, EndLine and EndCol.
func ruleAt(x ast.InlineRule) ast.Span {
	return ast.Span{Line: x.Line, Col: x.Col, EndLine: x.EndLine, EndCol: x.EndCol}
}
