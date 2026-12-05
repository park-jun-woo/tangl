//ff:func feature=tangl type=codegen control=sequence
//ff:what helperImports — the imports of the shared tangl* helpers writeSharedHelpers writes for f
package gen

// helperImports returns the imports the shared helpers writeSharedHelpers
// writes for f use: toulmin (tanglCaseVerdict, tanglCtxVal, tanglSpecVal,
// tanglAny, tanglHolds), fmt and strconv (tanglCompareVal), reflect (tanglWalk,
// tanglAny) and strings (tanglCompareVal, tanglWalk) — none when f writes no
// helper that needs them.
func helperImports(f genFlags) []importSpec {
	var specs []importSpec
	if f.NeedsCaseHelper || f.NeedsCtxVal || f.NeedsSpecVal || f.NeedsAny || f.NeedsHolds {
		specs = append(specs, importSpec{Alias: "toulmin", Path: "github.com/park-jun-woo/toulmin/go/pkg/toulmin"})
	}
	if f.NeedsCompareVal {
		specs = append(specs, importSpec{Path: "fmt"})
	}
	if f.NeedsWalk || f.NeedsAny {
		specs = append(specs, importSpec{Path: "reflect"})
	}
	if f.NeedsCompareVal {
		specs = append(specs, importSpec{Path: "strconv"})
	}
	if f.NeedsCompareVal || f.NeedsWalk {
		specs = append(specs, importSpec{Path: "strings"})
	}
	return specs
}
