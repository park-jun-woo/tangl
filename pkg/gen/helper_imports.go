//ff:func feature=tangl type=codegen control=sequence
//ff:what helperImports — the imports of the shared tangl* helpers writeSharedHelpers writes for f
package gen

// helperImports returns the imports the shared helpers writeSharedHelpers
// writes for f use: toulmin (tanglCaseVerdict) — none when f writes no helper.
func helperImports(f genFlags) []importSpec {
	if !f.NeedsCaseHelper {
		return nil
	}
	return []importSpec{{Alias: "toulmin", Path: "github.com/park-jun-woo/toulmin/go/pkg/toulmin"}}
}
