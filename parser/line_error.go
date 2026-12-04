//ff:type feature=tangl type=parser
//ff:what lineError — one parser diagnostic anchored at a 1-based source line
package parser

// lineError is one parser diagnostic: Msg at Line of Path. It renders as
// "path:line: message" and carries Line so collected errors can be reported
// in source order.
type lineError struct {
	Path string
	Line int
	Msg  string
}
