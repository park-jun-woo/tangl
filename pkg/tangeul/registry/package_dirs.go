//ff:func feature=tangl type=util control=sequence
//ff:what PackageDirs — every directory under a root, the root included, that holds TANGL documents, in walk order
package registry

import (
	"io/fs"
	"path/filepath"
)

// PackageDirs walks root recursively (filepath.WalkDir: lexical order,
// symbolic links not followed) and returns every directory, root included,
// that is a TANGL package — one holding TANGL documents, as a See path is
// judged (isTanglPackageDir). A directory that cannot be read is returned too,
// so its package check reports it (TGV-032); directories without TANGL
// documents are left out. Each path is root joined with the relative path.
func PackageDirs(root string) []string {
	var dirs []string
	_ = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if err != nil || !e.IsDir() {
			return nil
		}
		if ok, _ := isTanglPackageDir(path); ok {
			dirs = append(dirs, path)
		}
		return nil
	})
	return dirs
}
