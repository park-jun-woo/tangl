//ff:func feature=tangl type=validator control=iteration dimension=1 pattern=error-collection
//ff:what usageNameErrs — checks a do statement's argument and output names against the entry's Usage
package gen

import (
	"fmt"
	"slices"
)

// usageNameErrs reports each argument name that is not an `in:` name and an
// output name that is not an `out:` name of e's Usage, in source order.
func usageNameErrs(where string, site funcSite, e funcsEntry) []error {
	var errs []error
	for _, a := range site.Args {
		if !slices.Contains(e.In, a.Name) {
			errs = append(errs, fmt.Errorf("%s: argument %q is not an in: name in the Usage of %q (allowed: %s)", where, a.Name, site.Ref.Name, allowedNames(e.In)))
		}
	}
	if site.Output != nil && !slices.Contains(e.Out, site.Output.Name) {
		errs = append(errs, fmt.Errorf("%s: output %q is not an out: name in the Usage of %q (allowed: %s)", where, site.Output.Name, site.Ref.Name, allowedNames(e.Out)))
	}
	return errs
}
