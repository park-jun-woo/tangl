//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what buildSupersedeChain — rebuild a supersede priority chain from its statement's pair-edge run
package stream

import (
	"errors"
	"fmt"

	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/park-jun-woo/tangl/tangeul/doc"
)

// buildSupersedeChain decodes a statement holding several relation edges: the
// only such statement is a `supersede in order:` chain head, whose edges are
// the chain's full pair expansion in canonical order. It recovers the names,
// requires every edge to be a supersede edge matching the expansion, appends
// the expanded edges to the open case (the head carrying Chain, as the parser
// produces) and returns the head's StmtRef.
func buildSupersedeChain(d *dec, rel []toulmin.EdgePacket) (doc.StmtRef, error) {
	n := chainSize(len(rel))
	if n == 0 || rel[0].Prop != toulmin.PropSupersedes {
		return doc.StmtRef{}, fmt.Errorf("tangeul/stream: edge statement must have exactly one relation edge, got %d", len(rel))
	}
	if d.curCase < 0 {
		return doc.StmtRef{}, errors.New("tangeul/stream: supersede chain outside any case")
	}
	names, err := chainNames(d, rel, n)
	if err != nil {
		return doc.StmtRef{}, err
	}
	want := expandChain(names)
	for i, e := range rel {
		src, srcOK := d.nodeName[toulmin.TID(e.Src)]
		dst, dstOK := d.nodeName[toulmin.TID(e.DstTID)]
		if !srcOK || !dstOK || e.Prop != toulmin.PropSupersedes || src != want[i].Superseder || dst != want[i].Superseded {
			return doc.StmtRef{}, fmt.Errorf("tangeul/stream: supersede chain edge %d is not `%s` supersedes `%s`", i, want[i].Superseder, want[i].Superseded)
		}
	}
	si := len(d.ast.Cases[d.curCase].Supersedes)
	d.ast.Cases[d.curCase].Supersedes = append(d.ast.Cases[d.curCase].Supersedes, want...)
	return doc.StmtRef{Sec: toulmin.SectionCases, Path: []int{d.curCase, 4, si}}, nil
}
