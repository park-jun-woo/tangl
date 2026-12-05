//ff:func feature=tangl type=parser control=sequence
//ff:what Encode — absorb English TANGEUL markdown into a fully tiled doc.Doc
package en

import (
	"errors"

	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/parser"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
)

// Encode reuses parser.ParseSource for the AST, then rescans src with the shared
// scanner to build a stream-order Block tiling: a SectionBlock per `## tangl:`
// heading and a StmtBlock per statement (linked to its AST element by source line,
// buildRefIndex), with every remaining byte captured as verbatim ProseBlocks. src
// becomes Doc.Source in full and Doc.Locale is stamped "en". A scanner/parser drift
// in collectAnchors and the encoder's own gate, doc.VerifyTiling, are returned to
// the caller joined (nil when both pass).
func (ENCodec) Encode(src []byte, path string) (*doc.Doc, error) {
	a, err := parser.ParseSource(string(src), path)
	if err != nil {
		return nil, err
	}
	lines := scan.ScanLines(src)
	_, secs := scan.ScanSections(maskScanLines(lines))
	anchors, driftErr := collectAnchors(secs, buildRefIndex(a))
	d := &doc.Doc{
		AST:    a,
		Source: src,
		Blocks: mergeProse(anchors, len(src)),
		Locale: "en",
	}
	return d, errors.Join(driftErr, doc.VerifyTiling(d))
}
