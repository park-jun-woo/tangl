//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what providesAnchorsKo — parse 업무 endpoints (head + body) and anchor them
package ko

import (
	"errors"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/park-jun-woo/tangl/ast"
	"github.com/park-jun-woo/tangl/codec/scan"
	"github.com/park-jun-woo/tangl/tangeul/doc"
)

// providesAnchorsKo parses each non-struck 업무 item into an ast.Endpoint: the head
// anchors as {Provides, [ei]} and endpointBodyAnchorsKo walks the body children.
// An endpoint needs a body (provides_body+) of leaf statements; every problem is
// collected. Struck items become prose via mergeProseKo.
func providesAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		errs = append(errs, needChildrenKo(it.Children, it.No, "body item (필수다/진행한다/판정한다)", path))
		errs = append(errs, leafChildrenKo(it.Children, path)...)
		ep, err := parseEndpointKo(it, path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ei := len(a.Provides)
		body, err := endpointBodyAnchorsKo(&ep, ei, it.Children, path)
		errs = append(errs, err)
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionProvides, Path: []int{ei}}})
		anchors = append(anchors, body...)
		a.Provides = append(a.Provides, ep)
	}
	return anchors, errors.Join(errs...)
}
