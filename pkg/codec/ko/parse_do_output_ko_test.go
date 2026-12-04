//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoOutputKo — attached/spaced 해서·에·을, and the missing-part errors
package ko

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestParseDoOutputKo checks that parseDoOutputKo reads 해서 맥락["k"] 에 name 을
// with 해서, 에, and 을/를 attached or spaced, and rejects a missing 해서, ctx
// reference, 에, name, or 을/를, a glued 에, a three-level path, and extra text; a two-level key is accepted.
func TestParseDoOutputKo(t *testing.T) {
	want := ast.DoOutput{Key: "total", Name: "total"}
	for _, in := range []string{
		" 해서 맥락[\"total\"] 에 total 을 ",
		"해서맥락[\"total\"]에 total을",
		" 해서 맥락[\"total\"]에 total 를",
	} {
		if got, err := parseDoOutputKo(in, 1, "t.md"); err != nil || *got != want {
			t.Errorf("%q = %+v, %v", in, got, err)
		}
	}
	if got, err := parseDoOutputKo(" 해서 맥락[\"user\"][\"token\"] 에 token 을", 1, "t.md"); err != nil || *got != (ast.DoOutput{Key: "user", Sub: "token", Name: "token"}) {
		t.Errorf("two-level output = %+v, %v", got, err)
	}
	for _, in := range []string{
		" 맥락[\"total\"] 에 total 을",
		" 해서 \"total\" 에 total 을",
		" 해서 맥락[\"total\"] total 을",
		" 해서 맥락[\"total\"] 에total 을",
		" 해서 맥락[\"total\"] 에 을",
		" 해서 맥락[\"total\"] 에 ",
		" 해서 맥락[\"total\"] 에 total",
		" 해서 맥락[\"total\"] 에 total 을 더",
		" 해서 맥락[\"a\"][\"b\"][\"c\"] 에 total 을",
	} {
		if _, err := parseDoOutputKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
