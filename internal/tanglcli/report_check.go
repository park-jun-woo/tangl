//ff:func feature=cli type=command control=iteration dimension=1
//ff:what reportCheck — prints the check diagnostics sorted and located, then "ok" or the error that fails the command
package tanglcli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/spf13/cobra"
)

// reportCheck turns the diagnostics and Funcs errors of a check into its
// output. The diagnostics are located (locateDiags), sorted by path, line and
// column (sortDiags) and formatted one per line (diagLines); the Funcs errors
// follow, one per line. With an error-severity diagnostic or a Funcs error
// the lines are returned as one error — Execute prints it to stderr and exits
// 1. Otherwise the lines (warnings only, or none) are written to stderr and
// "ok" to stdout.
func reportCheck(cmd *cobra.Command, diags diag.List, funcErrs []error) error {
	l := locateDiags(diags)
	sortDiags(l)
	lines := diagLines(l)
	for _, err := range funcErrs {
		lines = append(lines, err.Error())
	}
	if len(l.Filter(diag.Error)) > 0 || len(funcErrs) > 0 {
		return errors.New(strings.Join(lines, "\n"))
	}
	printLintWarnings(cmd.ErrOrStderr(), lines)
	fmt.Fprintln(cmd.OutOrStdout(), "ok")
	return nil
}
