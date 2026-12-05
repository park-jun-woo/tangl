//ff:func feature=tangl type=codegen control=sequence
//ff:what resolveAliasImport — resolves one See alias into its importSpec: a TANGL package by the registry's path, a Go package by its See path
package gen

import "github.com/park-jun-woo/tangl/pkg/ast"

// resolveAliasImport resolves a single See alias into an importSpec bound to
// the alias's Go import name (goImportName). An alias in tangl names a TANGL
// package, whose generated code's import path the registry resolved
// (GenerateOptions.Imports). Any other alias is a Go package: its See path
// mapped by resolveSeePath (the `tangl/` shortcut), or "tangl/<alias>" when
// no See declares it.
func resolveAliasImport(doc *ast.Document, alias string, tangl map[string]string) importSpec {
	if path, ok := tangl[alias]; ok {
		return importSpec{Alias: goImportName(alias), Path: path}
	}
	path := "tangl/" + alias
	if see, ok := findSee(doc, alias); ok {
		path = see.Package
	}
	return importSpec{Alias: goImportName(alias), Path: resolveSeePath(path)}
}
