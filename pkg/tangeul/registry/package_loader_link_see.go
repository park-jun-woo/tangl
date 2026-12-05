//ff:func feature=tangl type=util control=sequence
//ff:what packageLoader.linkSee — resolves one See path by the filesystem; a TANGL package is loaded, a reference back onto the active path is a load cycle
package registry

import (
	"path/filepath"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// linkSee resolves See s of document d of package p (if-else, one level).
// The path is taken relative to the document's directory and cleaned (`admin`,
// `./admin` and `../admin` all work) and its kind is decided by the
// filesystem (isTanglPackageDir): a Go package is left out of d.Tangl. A
// directory that exists but cannot be read is recorded as an unreadable
// package (TGV-032 at the See, reported by the package check). A package on
// the active reference path closes a load cycle (TGV-032 at this See,
// loadCycleDiag) and is linked without reading it again; any other TANGL
// package is loaded (load) and linked under the alias.
func (l *packageLoader) linkSee(p *tanglPackage, d *packageDoc, s ast.See) {
	dir, abs := filepath.Join(p.Dir, s.Package), filepath.Join(p.Abs, s.Package)
	isTangl, err := isTanglPackageDir(abs)
	if !isTangl {
		return
	}
	if err != nil {
		d.Tangl[s.Alias] = &tanglPackage{Dir: dir, Abs: abs, Err: err}
		return
	}
	if i := stackIndex(l.stack, abs); i >= 0 {
		l.cycles = append(l.cycles, loadCycleDiag(l.stack[i:], d, s))
		d.Tangl[s.Alias] = l.stack[i]
		return
	}
	d.Tangl[s.Alias] = l.load(dir, abs)
}
