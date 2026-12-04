//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what collectAnchorsKo — walk the KO sections, parsing the AST and building header/statement anchors
package ko

import (
	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/park-jun-woo/tangl/ast"
	"github.com/park-jun-woo/tangl/codec/scan"
	"github.com/park-jun-woo/tangl/tangeul/doc"
)

// collectAnchorsKo walks the scanned `## tangl:` sections in document order, mapping
// each Korean heading to its canonical name (koSectionNames) and codebook code. It
// emits a SectionBlock per heading, enforces the required section order (codes rise
// 1..7, each at most once), reports structural problems (sectionDiagsKo), and
// delegates item parsing/anchoring to sectionAnchorsKo, which fills the Document.
// Every diagnostic is collected with its header or item line (skip holds the
// malformed-header lines Encode reports itself) and returned joined.
func collectAnchorsKo(a *ast.Document, secs []scan.Section, path string, skip map[int]bool) ([]doc.Block, error) {
	var anchors []doc.Block
	var errs []error
	maxCode := toulmin.SectionCode(0)
	for _, sec := range secs {
		code, err := sectionOrderKo(sec, maxCode, path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		maxCode = code
		anchors = append(anchors, doc.Block{Kind: doc.SectionBlock, Span: sec.HeaderSpan.Doc(), Ref: doc.StmtRef{Sec: code}})
		items, _ := scan.ScanItems(sec.Lines)
		errs = append(errs, sectionDiagsKo(sec, items, skip, path)...)
		sub, err := sectionAnchorsKo(a, code, items, path)
		errs = append(errs, err)
		anchors = append(anchors, sub...)
	}
	return anchors, joinErrorsKo(errs)
}
