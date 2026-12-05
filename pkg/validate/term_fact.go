//ff:type feature=tangl type=model
//ff:what termFact — one with term of a rule or node as the undefined-term rule graph sees it
package validate

// termFact is a with term: whether tangl:Definitions defines it.
type termFact struct {
	Defined bool
}
