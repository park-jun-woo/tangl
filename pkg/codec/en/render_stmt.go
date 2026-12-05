//ff:func feature=tangl type=parser control=selection
//ff:what RenderStmt — regenerate one AST element as its English canonical statement text (doc.Codec)
package en

import (
	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
)

// Compile-time assertion that ENCodec fully satisfies the doc.Codec contract
// (Locale + Encode from earlier phases, RenderStmt completed here).
var _ doc.Codec = (*ENCodec)(nil)

// RenderStmt resolves ref to its AST element via doc.ResolveStmt and regenerates
// the English canonical statement text (README contract §3). The result is a
// single line except for a Rules inline rule, whose nested condition tree renders
// multi-line; the core renderer owns list markers and section indentation. A bare
// string is either the Subject (Sec Subject) or a legacy Line-less run/check case
// name (only from a decoded stream), disambiguated by ref.Sec and the slotKind at
// Path[1] (ResolveStmt yields such a string only for a 3-element Path). ResolveStmt
// returns a closed set of element types; the one left after the cases below is
// ast.Internal, so the default case renders it.
func (ENCodec) RenderStmt(d *doc.Doc, ref doc.StmtRef) (string, error) {
	el, err := doc.ResolveStmt(d, ref)
	if err != nil {
		return "", err
	}
	switch v := el.(type) {
	case string:
		if ref.Sec == toulmin.SectionSubject {
			return renderSubject(v), nil
		}
		return renderRunCheck(ref.Path[1], v)
	case ast.See:
		return renderSee(v), nil
	case ast.Definition:
		return renderDefinition(v), nil
	case ast.Field:
		return renderField(v), nil
	case ast.InlineRule:
		return renderRule(v), nil
	case ast.Case:
		return renderCase(v), nil
	case ast.Require:
		return renderRequire(v), nil
	case ast.Node:
		return renderNode(v), nil
	case ast.Attack:
		return renderAttack(v), nil
	case ast.Supersede:
		return renderSupersede(v), nil
	case ast.Exec:
		return renderExec(v)
	case ast.Endpoint:
		return renderEndpoint(v), nil
	default:
		return renderInternal(el.(ast.Internal))
	}
}
