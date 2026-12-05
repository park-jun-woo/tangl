//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what writeDoBody — writes a do func's body: each step in written order, each case judged once at its first reference
package gen

import (
	"fmt"
	"strings"
)

// writeDoBody writes the statements of a do func
// func(ctx toulmin.Context, specs toulmin.Specs) error for a provides or
// internal body: each step in written order — an is-required declaration as a
// tangl.Required check at its position, a do statement as a gated call
// (writeDoStep). A condition case is judged once, at its first reference
// (writeCaseJudgment), and its verdict variable is reused by every later do
// naming it. owner is the once-key owner (onceKey); the body ends in
// "return nil". When memo is set (the file has memo wrappers) and the body
// judges a case, the body first opens a fresh rule result memo for this
// execution (tanglMemoScope), restored when the do func returns.
func writeDoBody(w *strings.Builder, subject, owner string, steps []bodyStep, memo bool) {
	if memo && judgesCase(steps) {
		fmt.Fprintln(w, "\tdefer tanglMemoScope(ctx)()")
	}
	verdicts := make(map[string]string)
	for _, s := range steps {
		if s.Require != nil {
			writeRequiredGuard(w, []string{s.Require.Field}, false)
			continue
		}
		v := writeCaseJudgment(w, verdicts, s.Exec.Node)
		writeDoStep(w, *s.Exec, v, onceKey(subject, owner, s.DoIdx))
	}
	fmt.Fprintln(w, "\treturn nil")
}
