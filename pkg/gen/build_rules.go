//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what buildRules — renders every tangl:Rules entry in document order
package gen

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// buildRules renders every tangl:Rules entry as a standalone rule
// function matching the toulmin.Rule fn signature, in document order. An entry
// with a using function is not rendered (case nodes call that function), but
// its `{…}` rule arguments, which flow into the nodes, are checked first
// (checkRuleArgs) for every entry.
func buildRules(w *strings.Builder, rules []ast.InlineRule) error {
	for _, r := range rules {
		if err := checkRuleArgs(fmt.Sprintf("rule %q", r.Name), r.Line, r.Args); err != nil {
			return err
		}
		if r.Using != nil {
			continue
		}
		if err := renderInlineRule(w, r); err != nil {
			return err
		}
	}
	return nil
}
