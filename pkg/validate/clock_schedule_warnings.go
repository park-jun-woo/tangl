//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what clockScheduleWarnings — warns that a time-of-day every schedule is not supported by gen
package validate

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// clockScheduleWarnings warns about every `every <time of day>` trigger
// (`every 7:00`): valid TANGEUL, but the reference codegen supports only
// duration intervals (TANGEUL.en.md §Internal implementation note), so gen
// rejects it.
func clockScheduleWarnings(doc *ast.Document) []string {
	var warnings []string
	for _, in := range doc.Internals {
		if in.Kind == ast.EveryTick && isClockTime(in.Interval) {
			warnings = append(warnings, fmt.Sprintf(
				"%s:%d: warning: every %s: time-of-day schedule is not supported by gen (only durations such as 30s or 1hour)",
				doc.Path, in.Line, in.Interval))
		}
	}
	return warnings
}
