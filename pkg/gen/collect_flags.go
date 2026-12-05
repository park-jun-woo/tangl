//ff:func feature=tangl type=codegen control=sequence
//ff:what collectFlags — scans the Document once to decide optional imports/helpers needed
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// collectFlags scans the Document once to decide which optional imports
// and shared helper functions (tangl runtime, time, the tangl* rule
// evaluation helpers, tanglCaseVerdict, tanglCtxArg) the generated file needs.
// NeedsMemo depends on how case nodes resolve their rule functions and is set
// by GenerateWithOptions once the memo wrappers are known.
func collectFlags(doc *ast.Document) genFlags {
	f := genFlags{
		NeedsTangl:      needsTangl(doc),
		NeedsTime:       needsTime(doc),
		NeedsCaseHelper: needsCaseHelper(doc),
		NeedsCtxArg:     needsCtxArg(doc),
	}
	collectRuleFlags(doc.Rules, &f)
	return f
}
