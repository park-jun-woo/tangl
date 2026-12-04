//ff:func feature=tangl type=validator control=iteration dimension=2
//ff:what checkDoArgs — syntax-level checks of do arguments/output (duplicate names, misplaced arguments)
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// checkDoArgs runs the syntax-level checks of every execution edge's arguments
// and output (doArgErrs): arguments are named, so a name may appear once; only a
// do edge carries arguments or an output; names and ctx keys must not be empty.
func checkDoArgs(doc *ast.Document) []error {
	var errs []error
	for _, c := range doc.Cases {
		for _, e := range c.Execs {
			errs = append(errs, doArgErrs(doc.Path, c.Name, e)...)
		}
	}
	return errs
}
