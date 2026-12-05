//ff:type feature=tangl type=codegen
//ff:what genContext — shared state threaded through one Generate call
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// genContext carries the state a single Generate call threads through its
// render functions: the source Document, the resolved Definitions index
// (name -> defInfo), the feature flags that gate optional imports and
// shared helpers, and the dedup'd "checking" wrapper function names keyed
// by target case name, the memo wrapper names of the using functions
// case nodes register, keyed by their selector (collectMemoWrappers), and
// the Go import paths of the See aliases naming TANGL packages
// (GenerateOptions.Imports).
type genContext struct {
	Doc           *ast.Document
	Defs          map[string]defInfo
	Rules         map[string]ast.InlineRule
	Flags         genFlags
	CheckWrappers map[string]string
	Memo          map[string]string
	Imports       map[string]string
}
