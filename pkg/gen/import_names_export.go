//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what ImportNames — the file-scope names gen's import block binds for doc, without touching the filesystem
package gen

import (
	"sort"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// ImportNames returns the identifiers the generated file's import block
// binds for doc — the same set buildImports emits (toulmin always; tangl,
// time, fmt, reflect, strconv, strings gated by collectFlags; every used or
// checking See alias, imported under its Go import name, goImportName) — sorted. Unlike
// buildImports it never resolves import paths, so it does no filesystem IO
// and cannot fail. Exported for validate's identifier-collision checks.
func ImportNames(doc *ast.Document) []string {
	f := collectFlags(doc)
	gates := map[string]bool{
		"toulmin": true,
		"tangl":   f.NeedsTangl,
		"time":    f.NeedsTime,
		"fmt":     f.NeedsCompareVal,
		"reflect": f.NeedsWalk || f.NeedsAny,
		"strconv": f.NeedsCompareVal || f.NeedsItoa,
		"strings": f.NeedsCompareVal || f.NeedsWalk,
	}
	for a := range collectUsedAliases(doc) {
		gates[goImportName(a)] = true
	}
	for a := range collectCheckingAliases(doc) {
		gates[goImportName(a)] = true
	}
	var names []string
	for n, on := range gates {
		if on {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}
