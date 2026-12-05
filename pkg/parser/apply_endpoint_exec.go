//ff:func feature=tangl type=parser control=sequence
//ff:what applyEndpointExec — parse a provides-body do statement onto the endpoint (undo is rejected)
package parser

import "github.com/park-jun-woo/tangl/pkg/ast"

// applyEndpointExec parses child as a do statement ("do F … (when | unless)
// `case` …") and appends it to ep.Execs. An undo is recognized but rejected:
// its form in a provides body is not decided. Anything else is an unrecognized
// provides statement.
func applyEndpointExec(ep *ast.Endpoint, child item, path string) error {
	exec, ok, err := parseExecItem(child, path)
	if err != nil {
		return err
	}
	if !ok {
		return errAt(path, child.Line, "unrecognized provides statement: %q", child.Text)
	}
	if exec.Kind != ast.DoExec {
		return errAt(path, child.Line, "provides %q: undo is not accepted in a provides body", ep.Name)
	}
	ep.Execs = append(ep.Execs, exec)
	return nil
}
