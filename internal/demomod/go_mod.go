//ff:func feature=tangl type=util control=sequence
//ff:what GoMod — renders a throwaway module's go.mod pinned to the toulmin version this checkout requires
package demomod

import (
	"os"
	"path/filepath"
)

// GoMod returns the go.mod text for a throwaway module named module: it
// requires the tangl module (replaced by the checkout at repoRoot) and the
// toulmin module at the version repoRoot/go.mod requires — and, when that
// go.mod replaces toulmin with a local directory, the same replace
// (toulminReplace), so a checkout built against an unreleased toulmin builds its
// generated code against it too.
func GoMod(module, repoRoot string) (string, error) {
	src, err := os.ReadFile(filepath.Join(repoRoot, "go.mod"))
	if err != nil {
		return "", err
	}
	version, err := toulminVersion(string(src))
	if err != nil {
		return "", err
	}
	return "module " + module + "\n\ngo 1.25\n\nrequire (\n" +
		"\t" + tanglModule + " v0.0.0\n" +
		"\t" + toulminModule + " " + version + "\n" +
		")\n\nreplace " + tanglModule + " => " + repoRoot + "\n" +
		toulminReplace(string(src), repoRoot), nil
}
