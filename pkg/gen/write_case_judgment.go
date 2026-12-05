//ff:func feature=tangl type=codegen control=sequence
//ff:what writeCaseJudgment — judges a condition case once per do func, returning its verdict variable
package gen

import (
	"fmt"
	"strings"
)

// writeCaseJudgment returns the verdict variable of condition case caseName
// in the do func being written: "" for an unconditional do (caseName ""), the
// recorded variable when the case was already judged earlier in the body,
// otherwise it writes the judgment — tanglCaseVerdict on the case graph, an
// Evaluate error returned at once — records the variable in verdicts and
// returns it. So a case is judged once per execution, at its first reference.
func writeCaseJudgment(w *strings.Builder, verdicts map[string]string, caseName string) string {
	if caseName == "" {
		return ""
	}
	if v, ok := verdicts[caseName]; ok {
		return v
	}
	ident := goIdent(caseName)
	v := ident + "Verdict"
	fmt.Fprintf(w, "\t%s, _, err := tanglCaseVerdict(%sGraph, ctx)\n", v, ident)
	fmt.Fprintln(w, "\tif err != nil {")
	fmt.Fprintln(w, "\t\treturn err")
	fmt.Fprintln(w, "\t}")
	verdicts[caseName] = v
	return v
}
