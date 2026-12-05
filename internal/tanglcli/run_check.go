//ff:func feature=cli type=command control=sequence
//ff:what runCheck — loads, validates, and lints a .geul file, then checks its calls against Funcs
package tanglcli

import (
	"fmt"

	"github.com/park-jun-woo/tangl/pkg/gen"
	"github.com/park-jun-woo/tangl/pkg/validate"
	"github.com/spf13/cobra"
)

// runCheck loads the .geul at args[0] (tiling verified by Load), validates the
// recovered Document, prints every Lint warning to stderr, and returns the
// Validate error (if any) so the caller exits non-zero. A valid document is
// then checked against the Funcs registries of the packages it calls
// (gen.CheckFuncs); a violation is returned the same way. A .geul cannot carry an
// alias-qualified (cross-document) checking clause — the stream encoder rejects
// it — so there is no cross-document cycle to check here. On success it prints
// a single "ok" line to stdout.
func runCheck(cmd *cobra.Command, args []string) error {
	d, err := loadExecutable(args[0])
	if err != nil {
		return err
	}
	verr := validate.Validate(d.AST)
	printLintWarnings(cmd.ErrOrStderr(), validate.Lint(d.AST))
	if verr != nil {
		return verr
	}
	if err := gen.CheckFuncs(d.AST); err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), "ok")
	return nil
}
