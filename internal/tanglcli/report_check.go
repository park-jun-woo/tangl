//ff:func feature=cli type=command control=sequence
//ff:what reportCheck — prints the check diagnostics sorted and located, then "ok" or the error that fails the command
package tanglcli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/spf13/cobra"
)

// reportCheck turns the diagnostics of a check (the Funcs check's TGV-033…037
// among them) into its output. They are located (locateDiags), sorted by
// path, line and column (sortDiags) and formatted one per line (diagLines).
// With an error-severity diagnostic
// the lines are returned as one error — Execute prints it to stderr and exits
// 1. Otherwise the lines (warnings only, or none) are written to stderr and
// "ok" to stdout.
func reportCheck(cmd *cobra.Command, diags diag.List) error {
	l := locateDiags(diags)
	sortDiags(l)
	lines := diagLines(l)
	if len(l.Filter(diag.Error)) > 0 {
		return errors.New(strings.Join(lines, "\n"))
	}
	printLintWarnings(cmd.ErrOrStderr(), lines)
	fmt.Fprintln(cmd.OutOrStdout(), "ok")
	return nil
}
