//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what maskScanLines — blank the text of fenced-code lines so the scanner's sections match the parser's
package en

import (
	"github.com/park-jun-woo/tangl/codec/scan"
	"github.com/park-jun-woo/tangl/parser"
)

// maskScanLines returns a copy of lines whose Text is "" on every line that
// parser.FencedLines marks as fenced code, keeping each Span. A `## tangl:`
// header or list item inside a fence is code text in Markdown, so the parser
// never opens a section there; blanking those lines before scan.ScanSections
// keeps the anchor walk on the same section boundaries. Spans are untouched,
// so the residual prose sweep still tiles every byte.
func maskScanLines(lines []scan.Line) []scan.Line {
	texts := make([]string, len(lines))
	for i, ln := range lines {
		texts[i] = ln.Text
	}
	fenced := parser.FencedLines(texts)
	out := append([]scan.Line(nil), lines...)
	for i := range out {
		if fenced[i] {
			out[i].Text = ""
		}
	}
	return out
}
