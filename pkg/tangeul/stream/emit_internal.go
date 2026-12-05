//ff:func feature=tangl type=util control=sequence
//ff:what emitInternal — dispatch a tangl:Internal statement (trigger decl, run, check; do rejected)
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
)

// emitInternal routes a tangl:Internal coordinate: the trigger head declaration,
// or a run (PropTriggers) or check (PropEvaluates) edge to a case. Runs and
// Checks are separate statements routed by the trigger's TID as the edge src.
func emitInternal(e *enc, ref doc.StmtRef, elem any, span toulmin.Span) ([]core.Word, error) {
	if len(ref.Path) == 1 {
		return emitInternalDecl(e, ref, elem.(ast.Internal), span)
	}
	if ref.Path[1] == 3 {
		return nil, fmt.Errorf("tangeul/stream: internal line %d: a do statement cannot be encoded: GEUL TOULMIN has no slot for an internal do statement", e.ast.Internals[ref.Path[0]].Line)
	}
	owner := e.tt.byRef[tidKey(doc.StmtRef{Sec: toulmin.SectionInternal, Path: ref.Path[:1]})]
	prop := toulmin.PropTriggers
	if ref.Path[1] == 2 {
		prop = toulmin.PropEvaluates
	}
	return emitCaseEdge(e, prop, owner, elem.(string), span)
}
