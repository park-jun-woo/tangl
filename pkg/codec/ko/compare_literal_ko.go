//ff:func feature=tangl type=parser control=selection
//ff:what compareLiteralKo — validate a comparison's literal right side for its operator
package ko

import "github.com/park-jun-woo/tangl/pkg/diag"

// compareLiteralKo validates lit, the literal right side of a comparison with
// operator op: the value-less 비어 있음 operators take none; every other operator
// needs one — an `중 하나면` list (parseLiteralListKo) or one value
// (parseLiteralKo). It returns the AST Value.
func compareLiteralKo(op, lit string, line int, path string) (string, error) {
	empty := op == "is empty" || op == "is not empty"
	switch {
	case empty && lit != "":
		return "", errAtKo(path, line, diag.CodeTrailingText, "unexpected value %q before a value-less operator", lit)
	case empty:
		return "", nil
	case lit == "":
		return "", errAtKo(path, line, diag.CodeSyntax, "expected a value for %q", op)
	case op == "is in":
		return parseLiteralListKo(lit, line, path)
	default:
		return parseLiteralKo(lit, line, path)
	}
}
