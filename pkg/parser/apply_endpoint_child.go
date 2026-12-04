//ff:func feature=tangl type=parser control=sequence
//ff:what applyEndpointChild — parse one required/run/check child of a provides endpoint onto it
package parser

import "github.com/park-jun-woo/tangl/pkg/ast"

// applyEndpointChild parses child as a "`field` is required" declaration or a
// ("run" | "check") `case` endpoint body and appends it onto ep; anything
// else is an error.
func applyEndpointChild(ep *ast.Endpoint, child item, path string) error {
	req, ok, err := parseRequireItem(child, path)
	if err != nil {
		return err
	}
	if ok {
		ep.Requires = append(ep.Requires, req)
		return nil
	}
	caseName, kind, ok, err := parseRunCheckItem(child, path)
	if err != nil {
		return err
	}
	if !ok {
		return errAt(path, child.Line, "unrecognized provides statement: %q", child.Text)
	}
	if kind == "run" {
		ep.Runs = append(ep.Runs, caseName)
		return nil
	}
	ep.Checks = append(ep.Checks, caseName)
	return nil
}
