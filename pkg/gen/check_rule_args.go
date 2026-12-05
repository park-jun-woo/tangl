//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what checkRuleArgs — gen-time check of a rule's `{…}` arguments: numbers fit int64, no ctx reference inside an object/array
package gen

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// checkRuleArgs returns an error for the first `{…}` rule argument gen cannot
// register: a number that does not fit int64 (oversizedNumber), or a ctx
// reference inside an object/array value (hasNestedCtxRef). A rule's specs are
// attached once, when the package-level case graph is built, so generated code
// has no ctx to read a nested reference from; only a top-level ctx reference
// works (an InSpec Path toulmin reads when the rule asks for the input).
// owner names the rule in the message (e.g. `case "c" node "n"`, `rule "r"`).
func checkRuleArgs(owner string, line int, args []ast.DoArg) error {
	for _, a := range args {
		if n, bad := oversizedNumber(a); bad {
			return fmt.Errorf("gen: %s line %d: rule argument %q: number %s does not fit int64", owner, line, a.Name, n)
		}
		if hasNestedCtxRef(a) {
			return fmt.Errorf("gen: %s line %d: rule argument %q reads ctx inside an object/array; rule arguments are attached once when the case graph is built, so only a top-level ctx reference (read when the rule is evaluated) is supported", owner, line, a.Name)
		}
	}
	return nil
}
