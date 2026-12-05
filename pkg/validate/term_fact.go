//ff:type feature=tangl type=model
//ff:what termFact — one with term of a rule or node as the undefined-term rule graph sees it
package validate

// termFact is a with term: whether tangl:Definitions defines it and whether
// it was written explicitly (`with`/`기준으로 하는`) rather than inferred from a
// `spec`/`기준` operand of a rule expression.
type termFact struct {
	Defined  bool
	Explicit bool
}
