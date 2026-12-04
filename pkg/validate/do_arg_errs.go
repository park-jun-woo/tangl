//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what doArgErrs — the argument/output violations of one execution edge
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// doArgErrs reports, for one execution edge of case caseName: arguments or an
// output on an undo/run edge, an empty argument name, and an argument name
// repeated within the edge. An output name may be empty: the EN surface names
// no function output.
func doArgErrs(path, caseName string, e ast.Exec) []error {
	var errs []error
	if e.Kind != ast.DoExec && (len(e.Args) > 0 || e.Output != nil) {
		errs = append(errs, errAt(path, e.Line, "case %q: %s edge carries arguments/output; only a do edge takes them", caseName, e.Kind))
	}
	seen := make(map[string]bool)
	for _, a := range e.Args {
		switch {
		case a.Name == "":
			errs = append(errs, errAt(path, e.Line, "case %q: do argument has an empty name", caseName))
		case seen[a.Name]:
			errs = append(errs, errAt(path, e.Line, "case %q: duplicate do argument name %q", caseName, a.Name))
		}
		seen[a.Name] = true
	}
	return errs
}
