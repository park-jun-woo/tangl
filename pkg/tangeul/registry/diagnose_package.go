//ff:func feature=tangl type=validator control=sequence pattern=error-collection
//ff:what DiagnosePackage — the package check: a directory's documents read as one TANGL package, with the packages they refer to
package registry

import (
	"path/filepath"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

// DiagnosePackage checks the TANGL documents of directory dir (.md with a
// `## tangl:` section header, Korean or English, and .geul — a .geul beside
// its .md source is the same document and is not read again) as one package,
// reading every TANGL package their See references reach (a See path that is
// a directory of TANGL documents relative to the declaring document is a
// TANGL package, anything else a Go package). It returns, in this order:
//
//   - TGV-032 for a directory that cannot be read (then nothing else);
//   - the parse diagnostics (TGP) of each document that does not parse, or a
//     TGV-032 for one that cannot be read — such a document is left out of
//     the checks below;
//   - TGV-029 / TGL-005 for the package names (packageNameDiags), TGV-030 for
//     a case, definition, rule or endpoint name two documents declare
//     (duplicateNameDiags), TGV-031 for a repeated document name
//     (duplicateDocDiags), TGV-025 for names of different documents that
//     become the same package-level Go identifier (identCollisionDiags — gen
//     generates the package as one Go package);
//   - per document, TGV-032 for a referenced TANGL package that cannot be read
//     and the document's own TGV errors and TGL warnings, run knowing every
//     case of the package and the kind of every reference (memberDiags,
//     validate.DiagnoseInPackage: TGV-009, TGV-028 included);
//   - TGV-027 for a checking cycle across documents (crossDocCycleDiags);
//   - TGV-032 for every package load cycle found while following references.
//
// Each diagnostic carries the document path and the statement line (0 when
// the AST has none, as for the subject).
func DiagnosePackage(dir string) diag.List {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return diag.List{diag.Errorf(diag.CodePackageLoad, dir, 0, "cannot read TANGL package directory: %v", err)}
	}
	l := &packageLoader{pkgs: make(map[string]*tanglPackage)}
	root := l.load(filepath.Clean(dir), abs)
	if root.Err != nil {
		return diag.List{diag.Errorf(diag.CodePackageLoad, root.Dir, 0, "cannot read TANGL package directory: %v", root.Err)}
	}
	out := append(diag.List{}, root.Diags...)
	out = append(out, packageNameDiags(root)...)
	out = append(out, duplicateNameDiags(root)...)
	out = append(out, duplicateDocDiags(root)...)
	out = append(out, identCollisionDiags(root)...)
	out = append(out, memberDiags(root)...)
	out = append(out, crossDocCycleDiags(l, root)...)
	return append(out, l.cycles...)
}
