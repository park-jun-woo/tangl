//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoOutputBlockKo — one/many entries, kebab names, spacing, and every malformed block
package ko

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestParseDoOutputBlockKo checks that parseDoOutputBlockKo reads one or more
// `name: 맥락["k"]` entries (kebab-case names, two-level paths, any spacing) and
// returns the text after '}', and rejects an empty block, a missing name or
// ':', a non-맥락 value, a malformed or three-level ctx path, and a missing ','
// or '}'.
func TestParseDoOutputBlockKo(t *testing.T) {
	got, rest, err := parseDoOutputBlockKo("{ a: 맥락[\"x\"] ,token-hash:맥락[\"u\"][\"h\"] } 에", 1, "t.md")
	want := []ast.DoOutput{{Key: "x", Name: "a"}, {Key: "u", Sub: "h", Name: "token-hash"}}
	if err != nil || !reflect.DeepEqual(got, want) || rest != " 에" {
		t.Errorf("got %+v, %q, %v", got, rest, err)
	}
	for _, in := range []string{
		"{}",
		"{: 맥락[\"x\"]}",
		"{a 맥락[\"x\"]}",
		"{a: \"x\"}",
		"{a: 1}",
		"{a: 맥락[\"x\"}",
		"{a: 맥락[\"x\"][\"y\"][\"z\"]}",
		"{a: 맥락[\"x\"] b: 맥락[\"y\"]}",
		"{a: 맥락[\"x\"]",
		"{a: 맥락[\"x\"],}",
	} {
		if _, _, err := parseDoOutputBlockKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
