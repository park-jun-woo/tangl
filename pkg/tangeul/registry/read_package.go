//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what readPackage — reads every TANGL document of one directory into a tanglPackage
package registry

import "path/filepath"

// readPackage reads the documents of directory dir (absolute path abs) in
// file name order (documentFiles). A document that cannot be read adds its
// diagnostics to Diags (ReadDocument) and is left out of Docs; a directory
// that cannot be read sets Err.
func readPackage(dir, abs string) *tanglPackage {
	p := &tanglPackage{Dir: dir, Abs: abs}
	names, err := documentFiles(abs)
	if err != nil {
		p.Err = err
		return p
	}
	for _, name := range names {
		d, diags := ReadDocument(filepath.Join(dir, name))
		p.Diags = append(p.Diags, diags...)
		if d != nil {
			p.Docs = append(p.Docs, &packageDoc{Path: d.Path, AST: d, Tangl: make(map[string]*tanglPackage)})
		}
	}
	return p
}
