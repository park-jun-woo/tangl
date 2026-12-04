//ff:func feature=tangl type=codegen control=sequence
//ff:what renderInternalEvery — writes an unexported ticker-driven runner
package gen

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderInternalEvery writes an unexported ticker-driven runner for an
// "every <interval> [until <case>]" trigger: one Init/Run/Compensate/
// Commit compensation cycle per tick, sharing ctx across the whole loop
// (the "once" guard's lifetime), first checking the "until" case's
// Evaluate result (if any) to end the loop. An interval normalizeInterval
// cannot turn into a positive duration (e.g. the clock schedule "7:00") is an
// error and nothing is written.
func renderInternalEvery(w *strings.Builder, in ast.Internal, idx int) error {
	d, err := normalizeInterval(in.Interval)
	if err != nil {
		return fmt.Errorf("gen: internal line %d: %w", in.Line, err)
	}
	fmt.Fprintf(w, "func %s(ctx toulmin.Context) {\n", tickFuncName(in, idx))
	fmt.Fprintf(w, "\tticker := time.NewTicker(time.Duration(%d)) // interval: %q\n", int64(d), in.Interval)
	fmt.Fprintln(w, "\tdefer ticker.Stop()")
	fmt.Fprintln(w, "\tfor range ticker.C {")
	if in.Until != "" {
		fmt.Fprintf(w, "\t\tresults, err := %sGraph.Evaluate(ctx)\n", goIdent(in.Until))
		fmt.Fprintln(w, "\t\tif err == nil && tanglCaseActive(results) {")
		fmt.Fprintln(w, "\t\t\treturn")
		fmt.Fprintln(w, "\t\t}")
	}
	fmt.Fprintln(w, "\t\ttangl.InitCompensation(ctx)")
	writeTickRunSequence(w, in.Runs)
	writeTickChecks(w, in.Checks)
	fmt.Fprintln(w, "\t\ttangl.CommitCompensation(ctx)")
	fmt.Fprintln(w, "\t}")
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
	return nil
}
