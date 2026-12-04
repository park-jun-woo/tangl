//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestIsTanglHeaderVariant — isTanglHeaderVariant flags `#…tangl:` spellings and nothing else
package tanglcli

import "testing"

func TestIsTanglHeaderVariant(t *testing.T) {
	cases := map[string]bool{
		"##tangl:Subject": true, "### tangl:Subject": true, "# tangl:x": true,
		"## Tangl:Subject": true, "##  tangl:Subject": true, "## tangl :Subject": true,
		"tangl:Subject": false, "#2 note": false, "#tag": false, "## tangle: x": false,
		"## tan": false, "## tangl overview": false,
	}
	for in, want := range cases {
		if got := isTanglHeaderVariant(in); got != want {
			t.Errorf("isTanglHeaderVariant(%q) = %v, want %v", in, got, want)
		}
	}
}
