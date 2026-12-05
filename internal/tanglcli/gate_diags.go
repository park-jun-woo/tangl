//ff:func feature=cli type=command control=sequence
//ff:what gateDiags — the check gate shared by tangl check and tangl gen: errors fail with every line, warnings go to stderr
package tanglcli

import (
	"errors"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/spf13/cobra"
)

// gateDiags prints a check's diagnostics the way `tangl check` does
// (checkLines): when any is an error, every line is returned as one error
// (Execute prints it to stderr, exit 1); otherwise the warning lines, if
// any, are written to stderr and nil is returned, so the command goes on.
func gateDiags(cmd *cobra.Command, diags diag.List) error {
	lines, failed := checkLines(diags)
	if failed {
		return errors.New(strings.Join(lines, "\n"))
	}
	printLintWarnings(cmd.ErrOrStderr(), lines)
	return nil
}
