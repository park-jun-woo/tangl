//ff:func feature=tangl type=parser control=sequence
//ff:what endpointExecKo — parse an 업무-body do statement onto the endpoint (되돌린다 is rejected)
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
)

// endpointExecKo parses it as a do statement (한다/쓴다, parseExecKo) and appends
// it to ep.Execs. 되돌린다 (undo) is recognized but rejected: its form in an 업무
// body is not decided. Anything else is an unrecognized 업무 statement.
func endpointExecKo(ep *ast.Endpoint, it scan.Item, path string) error {
	exec, ok, err := parseExecKo(it, path)
	if err != nil {
		return err
	}
	if !ok {
		return errAtKo(path, it.No, "unrecognized 업무 statement: %q", it.Text)
	}
	if exec.Kind != ast.DoExec {
		return errAtKo(path, it.No, "업무 %q: 되돌린다는 업무 본문에서 받지 않는다", ep.Name)
	}
	ep.Execs = append(ep.Execs, exec)
	return nil
}
