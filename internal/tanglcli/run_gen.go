//ff:func feature=cli type=command control=sequence
//ff:what runGen — loads, validates, resolves TANGL-package imports, and generates Go source for a .geul file
package tanglcli

import (
	"fmt"
	"os"

	"github.com/park-jun-woo/tangl/pkg/gen"
	"github.com/park-jun-woo/tangl/pkg/tangeul/registry"
	"github.com/park-jun-woo/tangl/pkg/validate"
	"github.com/spf13/cobra"
)

// runGen loads the .geul at args[0], validates the Document (aborting on
// error), and generates its Go source. A .geul cannot carry an alias-qualified
// (cross-document) checking clause — the stream encoder rejects it — so no
// cross-document cycle check is needed here. The See aliases whose paths name
// TANGL packages are resolved to Go import paths by the registry
// (registry.TanglImports, the one place that resolves See paths) and handed to
// gen; a referenced package that cannot be resolved aborts. `reads … from`
// definitions are materialized through defaultLoaders (the built-in `JSON
// list` loader). With no -o/--out flag the source is printed to stdout;
// otherwise it is written to that path (mode 0644).
func runGen(cmd *cobra.Command, args []string) error {
	d, err := loadExecutable(args[0])
	if err != nil {
		return err
	}
	if err := validate.Validate(d.AST); err != nil {
		return err
	}
	imports, err := registry.TanglImports(d.AST)
	if err != nil {
		return err
	}
	src, err := gen.GenerateWithOptions(d.AST, gen.GenerateOptions{Loaders: defaultLoaders(), Imports: imports})
	if err != nil {
		return err
	}
	out, err := cmd.Flags().GetString("out")
	if err != nil {
		return err
	}
	if out == "" {
		fmt.Fprint(cmd.OutOrStdout(), src)
		return nil
	}
	return os.WriteFile(out, []byte(src), 0644)
}
