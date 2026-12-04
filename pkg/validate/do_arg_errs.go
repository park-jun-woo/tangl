//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what doArgErrs — the argument/output violations of one execution edge
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// doArgErrs reports, for one execution edge of case caseName: arguments or an
// output on an undo/run edge, an empty argument or output name, an empty ctx
// key (an argument's ctx reference or the output key), a second-level key on a
// non-ctx argument, and an argument name repeated within the edge.
func doArgErrs(path, caseName string, e ast.Exec) []error {
	var errs []error
	if e.Kind != ast.DoExec && (len(e.Args) > 0 || e.Output != nil) {
		errs = append(errs, errAt(path, e.Line, "case %q: %s edge carries arguments/output; only a do edge takes them", caseName, e.Kind))
	}
	if e.Output != nil && e.Output.Name == "" {
		errs = append(errs, errAt(path, e.Line, "case %q: do output has an empty name", caseName))
	}
	if e.Output != nil && e.Output.Key == "" {
		errs = append(errs, errAt(path, e.Line, "case %q: do output has an empty ctx key", caseName))
	}
	seen := make(map[string]bool)
	for _, a := range e.Args {
		switch {
		case a.Name == "":
			errs = append(errs, errAt(path, e.Line, "case %q: do argument has an empty name", caseName))
		case a.Kind == ast.CtxArg && a.Value == "":
			errs = append(errs, errAt(path, e.Line, "case %q: do argument %q has an empty ctx key", caseName, a.Name))
		case a.Kind != ast.CtxArg && a.Sub != "":
			errs = append(errs, errAt(path, e.Line, "case %q: do argument %q has a second-level key but is not a ctx reference", caseName, a.Name))
		case seen[a.Name]:
			errs = append(errs, errAt(path, e.Line, "case %q: duplicate do argument name %q", caseName, a.Name))
		}
		seen[a.Name] = true
	}
	return errs
}
