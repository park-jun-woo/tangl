//ff:func feature=tangl type=util control=sequence
//ff:what isTanglPackageDir — decides a See path's kind: a directory holding TANGL documents is a TANGL package, anything else a Go package
package registry

import "os"

// isTanglPackageDir decides the kind of a See path from the filesystem
// (if-else, one level), given the path resolved against the declaring
// document's directory: when no directory exists there, the path is a Go
// import path (false); a directory holding TANGL documents (documentFiles) is
// a TANGL package (true) — so a local TANGL package wins over a Go package of
// the same path; a directory without any is a Go import path again. A
// directory that exists but cannot be read is reported as a TANGL package with
// the read error, so the package check reports it (TGV-032) instead of
// silently treating it as Go.
func isTanglPackageDir(dir string) (bool, error) {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return false, nil
	}
	names, err := documentFiles(dir)
	if err != nil {
		return true, err
	}
	return len(names) > 0, nil
}
