//ff:func feature=tangl type=codegen control=sequence
//ff:what GenerateWithOptions — check calls against Funcs, snapshot file definitions, then emit the document as one formatted Go file
package gen

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/materialize"
)

// GenerateWithOptions generates source after checking every alias-qualified
// call against its package's Funcs (CheckFuncs) and eagerly snapshotting file
// definitions. Case nodes register their using functions directly, so the
// toulmin engine memoizes them (within one Context generation) and traces show
// the host function's own name. The See aliases naming TANGL packages are
// imported by opts.Imports.
func GenerateWithOptions(doc *ast.Document, opts GenerateOptions) (string, error) {
	if err := CheckFuncs(doc); err != nil {
		return "", err
	}
	materialized, err := materialize.Lists(doc, opts.Loaders)
	if err != nil {
		return "", err
	}
	lists := snapshotLists(materialized)
	gc := &genContext{Doc: doc, Flags: collectFlags(doc), Rules: indexRulesByName(doc.Rules), Imports: opts.Imports}
	imports := buildImports(gc)
	var body strings.Builder
	gc.Defs = buildDefinitions(&body, doc.Defs, lists)
	writeRuleHelpers(&body, gc.Flags)
	if gc.Flags.NeedsCaseHelper {
		writeCaseHelper(&body)
	}
	if err := buildRules(&body, doc.Rules); err != nil {
		return "", err
	}
	gc.CheckWrappers = buildCheckingWrappers(&body, doc)
	if err := buildCases(&body, gc); err != nil {
		return "", err
	}
	if err := buildProvides(&body, gc); err != nil {
		return "", err
	}
	if err := buildInternals(&body, gc); err != nil {
		return "", err
	}
	var out strings.Builder
	writeHeader(&out, doc.Package)
	writeImportBlock(&out, imports)
	fmt.Fprintln(&out)
	out.WriteString(body.String())
	return formatSource(out.String())
}
