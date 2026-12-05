//ff:func feature=tangl type=parser control=sequence
//ff:what doBlocksKo — read a matched do statement's argument and output blocks
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// doBlocksKo reads the captured {…} blocks of a matched do statement: the
// argument block (parseArgObjectKo — an empty top-level {} is an error) and
// the output block (parseDoOutputBlockKo). Either may be absent.
func doBlocksKo(caps map[string][]tokKo, line int, path string) ([]ast.DoArg, []ast.DoOutput, error) {
	var args []ast.DoArg
	var outs []ast.DoOutput
	var err error
	if b := caps["args"]; len(b) > 0 {
		if args, _, err = parseArgObjectKo(b[0].Text, line, path); err != nil {
			return nil, nil, err
		}
		if len(args) == 0 {
			return nil, nil, errAtKo(path, line, diag.CodeArgBlock, "empty do argument block {} (omit the block instead)")
		}
	}
	if b := caps["out"]; len(b) > 0 {
		if outs, _, err = parseDoOutputBlockKo(b[0].Text, line, path); err != nil {
			return nil, nil, err
		}
	}
	return args, outs, nil
}
