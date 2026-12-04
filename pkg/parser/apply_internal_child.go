//ff:func feature=tangl type=parser control=sequence
//ff:what applyInternalChild — parse one run/check child of an Internal trigger onto it
package parser

import "github.com/park-jun-woo/tangl/pkg/ast"

// applyInternalChild parses child as ("run" | "check") `case` and appends the
// case name to in.Runs or in.Checks; anything else is an error.
func applyInternalChild(in *ast.Internal, child item, path string) error {
	caseName, kind, ok, err := parseRunCheckItem(child, path)
	if err != nil {
		return err
	}
	if !ok {
		return errAt(path, child.Line, "unrecognized internal statement: %q", child.Text)
	}
	if kind == "run" {
		in.Runs = append(in.Runs, caseName)
		return nil
	}
	in.Checks = append(in.Checks, caseName)
	return nil
}
