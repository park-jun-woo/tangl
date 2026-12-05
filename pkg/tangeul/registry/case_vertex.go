//ff:type feature=tangl type=model
//ff:what caseVertex — one case of the package check's checking graph: its label, location, document and whether it is in the checked package
package registry

// caseVertex is one case in the checking graph of a package check: Label
// names it in messages ("<document path>#<case>"), Path and Line locate its
// declaration, Doc is its document and Root tells whether that document is in
// the package being checked.
type caseVertex struct {
	Label string
	Path  string
	Line  int
	Doc   *packageDoc
	Root  bool
}
