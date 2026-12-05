//ff:type feature=tangl type=model
//ff:what argSite — where an argument block is written (path, line, owner prefix, and noun) for its messages
package validate

// argSite locates one argument block for its violation messages: the
// document path and line, the owner prefix (`case "x"`, `provides "x"`,
// `internal line N`, `case "x" node "n"`, `rule "n"`), and the noun of an
// entry ("do argument" or "rule argument").
type argSite struct {
	Path  string
	Line  int
	Owner string
	What  string
}
