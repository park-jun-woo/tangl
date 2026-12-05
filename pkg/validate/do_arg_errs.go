//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what doArgErrs — the argument/output violations of one execution edge
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// doArgErrs reports, for one execution statement of owner (`case "x"`,
// `provides "x"` or `internal line N`, used as the message prefix): arguments or an
// output on an undo/run edge, an empty argument or output name, an empty ctx
// key (an argument's ctx reference or the output key), a second-level key on a
// non-ctx argument, and an argument name repeated within the edge.
func doArgErrs(path, owner string, e ast.Exec) []error {
	var errs []error
	if e.Kind != ast.DoExec && (len(e.Args) > 0 || e.Output != nil) {
		errs = append(errs, errAt(path, e.Line, "%s: %s edge carries arguments/output; only a do edge takes them", owner, e.Kind))
	}
	if e.Output != nil && e.Output.Name == "" {
		errs = append(errs, errAt(path, e.Line, "%s: do output has an empty name", owner))
	}
	if e.Output != nil && e.Output.Key == "" {
		errs = append(errs, errAt(path, e.Line, "%s: do output has an empty ctx key", owner))
	}
	seen := make(map[string]bool)
	for _, a := range e.Args {
		switch {
		case a.Name == "":
			errs = append(errs, errAt(path, e.Line, "%s: do argument has an empty name", owner))
		case a.Kind == ast.CtxArg && a.Value == "":
			errs = append(errs, errAt(path, e.Line, "%s: do argument %q has an empty ctx key", owner, a.Name))
		case a.Kind != ast.CtxArg && a.Sub != "":
			errs = append(errs, errAt(path, e.Line, "%s: do argument %q has a second-level key but is not a ctx reference", owner, a.Name))
		case seen[a.Name]:
			errs = append(errs, errAt(path, e.Line, "%s: duplicate do argument name %q", owner, a.Name))
		}
		seen[a.Name] = true
	}
	return errs
}
