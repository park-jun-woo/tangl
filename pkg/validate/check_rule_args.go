//ff:func feature=tangl type=validator control=iteration dimension=2
//ff:what checkRuleArgs — rule arguments ({…} in a with clause) of case nodes and Rules entries: value checks, and only on a host-function rule
package validate

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// checkRuleArgs checks the `{…}` rule arguments of every case node (owner
// `case "x" node "n"`) and every tangl:Rules entry (owner `rule "n"`) with the
// same value checks as do arguments (argEntriesErrs), and rejects them where no
// host function receives them: on a checking node and on an expression rule.
// A node bound to a Rules entry is rejected by checkRuleBindings instead.
func checkRuleArgs(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		for _, n := range c.Nodes {
			owner := fmt.Sprintf("case %q node %q", c.Name, n.Name)
			if n.Checking != nil && len(n.Args) > 0 {
				errs = append(errs, errAt(doc.Path, n.Line, diag.CodeRuleArgPlace, "%s: a checking node takes no rule arguments; only a rule with a host function does", owner))
			}
			s := argSite{Path: doc.Path, Line: n.Line, Owner: owner, What: "rule argument"}
			errs = append(errs, argEntriesErrs(s, "", ast.ObjectArg, 1, n.Args)...)
		}
	}
	for _, r := range doc.Rules {
		owner := fmt.Sprintf("rule %q", r.Name)
		if r.Cond != nil && len(r.Args) > 0 {
			errs = append(errs, errAt(doc.Path, r.Line, diag.CodeRuleArgPlace, "%s: an expression rule takes no rule arguments; only a rule with a host function does", owner))
		}
		s := argSite{Path: doc.Path, Line: r.Line, Owner: owner, What: "rule argument"}
		errs = append(errs, argEntriesErrs(s, "", ast.ObjectArg, 1, r.Args)...)
	}
	return errs
}
