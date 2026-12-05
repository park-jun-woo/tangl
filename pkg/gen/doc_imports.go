//ff:func feature=tangl type=codegen control=sequence
//ff:what docImports — the imports a document's own declarations use (no shared helper)
package gen

// docImports returns the imports the document's own declarations use: the
// always-present toulmin runtime, the tangl runtime (is-required checks, once
// guards), time (every tickers), strconv (binder-indexed Where strings of
// expression rules), and every See alias the document uses (TANGL-package
// aliases by gc.Imports). The shared helpers' imports are helperImports.
func docImports(gc *genContext) []importSpec {
	specs := []importSpec{{Alias: "toulmin", Path: "github.com/park-jun-woo/toulmin/go/pkg/toulmin"}}
	if gc.Flags.NeedsTangl {
		specs = append(specs, importSpec{Alias: "tangl", Path: "github.com/park-jun-woo/tangl/pkg/tangl"})
	}
	if gc.Flags.NeedsTime {
		specs = append(specs, importSpec{Path: "time"})
	}
	if gc.Flags.NeedsItoa {
		specs = append(specs, importSpec{Path: "strconv"})
	}
	return append(specs, buildAliasImports(gc.Doc, gc.Imports)...)
}
