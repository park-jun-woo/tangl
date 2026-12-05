//ff:type feature=tangl type=validator
//ff:what aliasSite — one function called through a package alias, with its statement line and owner
package validate

// aliasSite is one place doc calls a function through a See alias: the alias,
// the line of the statement and the statement's owner phrase for messages
// (`rule "r"`, `case "c": node "n"`, `provides "e"` ...).
type aliasSite struct {
	Alias string
	Line  int
	Owner string
}
