//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what TestBuilderOwnIdent — blank, g, toulmin, tangl are the builder's own names
package validate

import "testing"

func TestBuilderOwnIdent(t *testing.T) {
	for in, want := range map[string]bool{"_": true, "g": true, "toulmin": true, "tangl": true, "m": false} {
		if got := builderOwnIdent(in); got != want {
			t.Errorf("builderOwnIdent(%q) = %v", in, got)
		}
	}
}
