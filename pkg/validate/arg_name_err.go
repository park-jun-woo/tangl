//ff:func feature=tangl type=validator control=selection
//ff:what argNameErr — the name violation of one argument entry (empty name, key repeated within its object)
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// argNameErr checks the name of one entry of a container of kind written at
// the entry path at (p is the entry's own path): an array element has no name
// to check; an object field needs a non-empty name not already in seen (the
// names met so far in the same object). An accepted name is added to seen.
func argNameErr(s argSite, at, p string, kind ast.DoArgKind, name string, seen map[string]bool) error {
	switch {
	case kind != ast.ObjectArg:
		return nil
	case name == "" && at == "":
		return errAt(s.Path, s.Line, diag.CodeArgument, "%s: %s has an empty name", s.Owner, s.What)
	case name == "":
		return errAt(s.Path, s.Line, diag.CodeArgument, "%s: %s %q has a field with an empty name", s.Owner, s.What, at)
	case seen[name]:
		return errAt(s.Path, s.Line, diag.CodeArgument, "%s: duplicate %s name %q", s.Owner, s.What, p)
	}
	seen[name] = true
	return nil
}
