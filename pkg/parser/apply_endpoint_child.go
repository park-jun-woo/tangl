//ff:func feature=tangl type=parser control=sequence
//ff:what applyEndpointChild — parse one required/do child of a provides endpoint onto it (run/check rejected)
package parser

import "github.com/park-jun-woo/tangl/pkg/ast"

// applyEndpointChild parses child as a "`field` is required" declaration or a
// do statement (applyEndpointExec) and appends it onto ep. A provides body
// never calls a case explicitly — naming a case in a do statement's condition
// is the judgment — so a "run" or "check" statement is an error; anything else
// is an error too.
func applyEndpointChild(ep *ast.Endpoint, child item, path string) error {
	req, ok, err := parseRequireItem(child, path)
	if err != nil {
		return err
	}
	if ok {
		ep.Requires = append(ep.Requires, req)
		return nil
	}
	_, isRun := takeKeyword(child.Text, "run")
	_, isCheck := takeKeyword(child.Text, "check")
	if isRun || isCheck {
		return errAt(path, child.Line, "provides %q: run/check statements are not accepted in a provides body; name the case in a do statement's condition", ep.Name)
	}
	return applyEndpointExec(ep, child, path)
}
