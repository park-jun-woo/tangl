//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseCtxRefKo — top-level 맥락["키"], and the wrong-word, malformed, nested-path, and empty-key errors
package ko

import "testing"

// TestParseCtxRefKo checks that parseCtxRefKo reads a top-level 맥락["key"] and
// returns the rest, and rejects the EN spelling ctx[...], a missing quote or
// bracket, a nested path 맥락["a"]["b"], and an empty key 맥락[""].
func TestParseCtxRefKo(t *testing.T) {
	key, rest, err := parseCtxRefKo(" 맥락[\"list\"], x", 1, "t.md")
	if err != nil || key != "list" || rest != ", x" {
		t.Errorf("got %q, %q, %v", key, rest, err)
	}
	for _, in := range []string{"ctx[\"list\"]", "맥락[list]", "맥락[\"list\"", "맥락[\"user\"][\"id\"]", "맥락[\"\"]"} {
		if _, _, err := parseCtxRefKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
