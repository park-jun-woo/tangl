//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what endpointBodyAnchorsKo — dispatch endpoint-body children (require/do) to {Provides,[ei,sk,si]}; 진행한다·판정한다 rejected
package ko

import (
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
)

// endpointBodyAnchorsKo walks an endpoint's non-struck body children — a require
// (필수다, slotKind 0) or a do statement (한다/쓴다, slotKind 3 — endpointExecKo) —
// appending each onto ep and anchoring it as {Provides, [ei, slotKind, slotIdx]}
// with per-kind counters. An 업무 body never calls a case explicitly — naming a
// case in a do statement's condition is the judgment — so 진행한다/판정한다 is an
// error.
func endpointBodyAnchorsKo(ep *ast.Endpoint, ei int, children []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	reqN := 0
	for _, ch := range children {
		if ch.Struck {
			continue
		}
		var sk, si int
		if req, ok, err := parseRequireKo(ch, path); err != nil {
			return nil, err
		} else if ok {
			ep.Requires = append(ep.Requires, req)
			sk, si, reqN = 0, reqN, reqN+1
		} else if _, _, rcOK, _ := parseRunCheckKo(ch, path); rcOK {
			return nil, errAtKo(path, ch.No, "업무 %q: 진행한다·판정한다는 업무 본문에서 받지 않는다 — do 문장의 조건에 사안 이름을 쓴다", ep.Name)
		} else if err := endpointExecKo(ep, ch, path); err != nil {
			return nil, err
		} else {
			sk, si = 3, len(ep.Execs)-1
		}
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: ch.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionProvides, Path: []int{ei, sk, si}}})
	}
	return anchors, nil
}
