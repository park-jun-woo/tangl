//ff:func feature=tangl type=parser control=sequence
//ff:what newItem — build an item (without children) from a list-item entry
package parser

// newItem splits e's list marker and strikethrough wrapper off its text and
// returns the childless item for it.
func newItem(e lineEntry) item {
	content, ordered, number, _ := parseItemLine(e.Text)
	text, struck := stripStrike(content)
	return item{Text: text, Ordered: ordered, Number: number, Line: e.Line, Struck: struck}
}
