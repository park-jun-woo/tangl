//ff:type feature=tangl type=model
//ff:what tokKo — one delimiter-unit token of a KO statement
package ko

// tokKo is one delimiter unit of a KO statement (tokenizeKo). Text is the
// token's source text (a percent keeps only its digits); Parts holds the
// backtick-stripped names of a tkNameKo chain (`a`.`b` → ["a", "b"]).
type tokKo struct {
	Kind  tokKindKo
	Text  string
	Parts []string
}
