//ff:func feature=tangl type=codegen control=sequence
//ff:what generateDocument — check calls against Funcs, snapshot file definitions, then emit one document as one formatted Go file (shared helpers inline or not)
package gen

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/materialize"
)

// generateDocument generates the Go file of doc after checking every
// alias-qualified call against its package's Funcs (CheckFuncs) and eagerly
// snapshotting file definitions: definitions, inline rules, the Checking rule
// funcs, case graph builders, provided endpoints and internal triggers, in
// that order. With inlineHelpers the shared tangl* helpers the document needs
// (writeSharedHelpers) follow the definitions and the import block is the
// whole file's (buildImports) — a single-document package. Without them the
// file holds only the document's own declarations and imports (docImports),
// and the package's helper file (renderHelperFile) supplies the helpers.
// Case nodes register their using functions directly, so the toulmin engine
// memoizes them (within one Context generation) and traces show the host
// function's own name. The See aliases naming TANGL packages are imported by
// opts.Imports.
func generateDocument(doc *ast.Document, opts GenerateOptions, inlineHelpers bool) (string, error) {
	if err := CheckFuncs(doc); err != nil {
		return "", err
	}
	materialized, err := materialize.Lists(doc, opts.Loaders)
	if err != nil {
		return "", err
	}
	lists := snapshotLists(materialized)
	gc := &genContext{Doc: doc, Flags: collectFlags(doc), Rules: indexRulesByName(doc.Rules), Imports: opts.Imports}
	imports := docImports(gc)
	var body strings.Builder
	gc.Defs = buildDefinitions(&body, doc.Defs, lists)
	if inlineHelpers {
		imports = buildImports(gc)
		writeSharedHelpers(&body, gc.Flags)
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
