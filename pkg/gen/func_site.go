//ff:type feature=tangl type=model
//ff:what funcSite — one alias-qualified TANGL call site checked against Funcs
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// funcSite is one alias-qualified call site: a do statement (Label "do",
// Want funcKindDo, with its arguments and output) or a case node's using
// function (Label "rule", Want funcKindRule, no names). Role names the call
// site in the kind-mismatch message.
type funcSite struct {
	Line   int
	Label  string
	Role   string
	Ref    *ast.Ref
	Want   funcKind
	Args   []ast.DoArg
	Output *ast.DoOutput
}
