//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what TestToulminReplace — absolute and relative directory replaces are kept (re-rooted); version replaces and absence yield ""
package demomod

import (
	"path/filepath"
	"testing"
)

// TestToulminReplace covers every branch of toulminReplace.
func TestToulminReplace(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "repo")
	cases := []struct{ gomod, want string }{
		{"module x\n", ""},
		{"replace other/mod => ../x\n", ""},
		{"replace " + toulminModule + " => example.com/fork v1.0.0\n", ""},
		{"replace " + toulminModule + " => example.com/fork\n", ""},
		{"replace " + toulminModule + " => /abs/toulmin/go\n", "replace " + toulminModule + " => /abs/toulmin/go\n"},
		{"replace " + toulminModule + " => ../toulmin/go\n", "replace " + toulminModule + " => " + filepath.Join(root, "../toulmin/go") + "\n"},
	}
	for _, c := range cases {
		if got := toulminReplace(c.gomod, root); got != c.want {
			t.Errorf("toulminReplace(%q) = %q, want %q", c.gomod, got, c.want)
		}
	}
}
