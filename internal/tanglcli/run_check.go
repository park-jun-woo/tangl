//ff:func feature=cli type=command control=sequence
//ff:what runCheck — checks one TANGL document file, or every TANGL package under a directory, and reports the diagnostics
package tanglcli

import (
	"os"

	"github.com/park-jun-woo/tangl/pkg/diag"
	"github.com/spf13/cobra"
)

// runCheck checks args[0] (if-else, one level): a directory with checkDir
// (every TANGL package under it, the package check), anything else with
// checkFile (that one document, the single-document rules). A path that does
// not exist, or a file that is neither .md nor .geul, is returned as an error
// at once. The diagnostics and Funcs errors are reported by reportCheck,
// which prints "ok" or returns the error that makes the exit status 1.
func runCheck(cmd *cobra.Command, args []string) error {
	info, err := os.Stat(args[0])
	if err != nil {
		return err
	}
	var diags diag.List
	var funcErrs []error
	if info.IsDir() {
		diags, funcErrs = checkDir(args[0])
	} else if diags, funcErrs, err = checkFile(args[0]); err != nil {
		return err
	}
	return reportCheck(cmd, diags, funcErrs)
}
