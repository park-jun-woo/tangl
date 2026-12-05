//ff:func feature=tangl type=validator control=sequence pattern=error-collection
//ff:what funcSiteErrs — checks one call site against its package's Funcs: listed, kind, usage names
package gen

import "fmt"

// funcSiteErrs checks one call site against t (nil = alias skipped): the
// package must declare Funcs, the name must be listed, its kind (when
// readable) must be the one the site needs, and (when the Usage is readable)
// the site's argument and output names must be Usage names.
func funcSiteErrs(path string, site funcSite, t *funcsTable) []error {
	if t == nil {
		return nil
	}
	where := fmt.Sprintf("%s:%d: %s `%s`.`%s`", path, site.Line, site.Label, site.Ref.Alias, site.Ref.Name)
	if !t.Declared {
		return []error{fmt.Errorf("%s: package %q has no Funcs; TANGL can call only functions listed in Funcs", where, t.ImportPath)}
	}
	e, ok := t.Entries[site.Ref.Name]
	if !ok {
		return []error{fmt.Errorf("%s: %q is not listed in Funcs of package %q (listed: %s)", where, site.Ref.Name, t.ImportPath, allowedNames(sortedEntryNames(t.Entries)))}
	}
	var errs []error
	if e.Kind != funcKindUnknown && e.Kind != site.Want {
		errs = append(errs, fmt.Errorf("%s: %q in Funcs of package %q is %s; %s needs %s", where, site.Ref.Name, t.ImportPath, kindPhrase(e.Kind), site.Role, kindPhrase(site.Want)))
	}
	if e.UsageKnown {
		errs = append(errs, usageNameErrs(where, site, e)...)
	}
	return errs
}
