//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what internalBodyAnchorsKo — dispatch internal-body do children to {Internal,[ii,3,si]}
package ko

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
)

// internalBodyAnchorsKo walks an internal trigger's non-struck body children —
// each a do statement (bodyDoKo, which rejects 진행한다·판정한다·되돌린다) —
// appending each onto in.Execs and anchoring it as {Internal, [ii, 3, si]}.
func internalBodyAnchorsKo(in *ast.Internal, ii int, children []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	owner := fmt.Sprintf("내부 %d행", in.Line)
	for _, ch := range children {
		if ch.Struck {
			continue
		}
		exec, err := bodyItemKo(ch, owner, path)
		if err != nil {
			return nil, err
		}
		in.Execs = append(in.Execs, exec)
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: ch.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionInternal, Path: []int{ii, 3, len(in.Execs) - 1}}})
	}
	return anchors, nil
}
