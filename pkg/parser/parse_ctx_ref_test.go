//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseCtxRef — top-level ctx["key"], and the wrong-word, malformed, and nested-path errors
package parser

import "testing"

// TestParseCtxRef checks that parseCtxRef reads a top-level ctx["key"] and
// returns the rest, and rejects the KO spelling 맥락[...], a missing quote or
// bracket, and a nested path.
func TestParseCtxRef(t *testing.T) {
	key, rest, err := parseCtxRef(" ctx[\"list\"], x", 1, "t.md")
	if err != nil || key != "list" || rest != ", x" {
		t.Errorf("got %q, %q, %v", key, rest, err)
	}
	for _, in := range []string{"맥락[\"list\"]", "ctx[list]", "ctx[\"list\"", "ctx[\"user\"][\"id\"]"} {
		if _, _, err := parseCtxRef(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
