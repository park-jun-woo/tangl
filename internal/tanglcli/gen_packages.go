//ff:func feature=cli type=command control=sequence
//ff:what genPackages — tango-translates the TANGL packages of a directory or of a .md file's directory and writes them under out
package tanglcli

import (
	"fmt"
	"path/filepath"

	"github.com/park-jun-woo/tangl/pkg/tango"
)

// genPackages generates the input of tangl gen package by package with
// tango.Translate: a directory gives every package under it (packageDirs), a
// .md file the package of its directory. The files are written under out at
// their place relative to the input root (writeGenFiles). An empty out is an
// error — a package is several files, so it has no stdout form.
func genPackages(path string, isDir bool, out string) error {
	if out == "" {
		return fmt.Errorf("-o/--out is required for %s: give the output folder", path)
	}
	root, dirs := filepath.Dir(path), []string{filepath.Dir(path)}
	if isDir {
		root, dirs = path, packageDirs(path)
	}
	files, _, err := tango.Translate(dirs, tango.Options{Loaders: defaultLoaders()})
	if err != nil {
		return err
	}
	return writeGenFiles(root, out, files)
}
