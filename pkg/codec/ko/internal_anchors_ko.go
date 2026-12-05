//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what internalAnchorsKo — parse 내부 triggers (head + body) and anchor them
package ko

import (
	"errors"
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
)

// internalAnchorsKo parses each non-struck 내부 item into an ast.Internal: the
// trigger head anchors as {Internal, [ii]} and internalBodyAnchorsKo walks the
// run/check body children. A trigger needs a body (internal_body+) of leaf
// statements; every problem is collected. Struck items become prose.
func internalAnchorsKo(a *ast.Document, items []scan.Item, path string) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	for _, it := range items {
		if it.Struck {
			continue
		}
		errs = append(errs, needChildrenKo(it, fmt.Sprintf("%q needs at least one nested `사안` 진행한다 or `사안` 판정한다 item", it.Text), path))
		errs = append(errs, orderedBodyKo(it.Children, "내부", path)...)
		errs = append(errs, leafChildrenKo(it.Children, path)...)
		in, err := parseInternalHeadKo(it, path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ii := len(a.Internals)
		body, err := internalBodyAnchorsKo(&in, ii, it.Children, path)
		errs = append(errs, err)
		anchors = append(anchors, doc.Block{Kind: doc.StmtBlock, Span: it.Span.Doc(), Ref: doc.StmtRef{Sec: toulmin.SectionInternal, Path: []int{ii}}})
		anchors = append(anchors, body...)
		a.Internals = append(a.Internals, in)
	}
	return anchors, errors.Join(errs...)
}
