//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoOutputKo — attached/spaced 해서 and 에, and the missing-part errors
package ko

import "testing"

// TestParseDoOutputKo checks that parseDoOutputKo reads 해서 "k" 에 with 해서 and
// 에 attached or spaced, and rejects a missing 해서, literal, or 에, and extra text.
func TestParseDoOutputKo(t *testing.T) {
	for _, in := range []string{" 해서 \"total\" 에 ", "해서\"total\"에", " 해서 \"total\"에"} {
		if got, err := parseDoOutputKo(in, 1, "t.md"); err != nil || got != "total" {
			t.Errorf("%q = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{" \"total\" 에", " 해서 total 에", " 해서 \"total\"", " 해서 \"total\" 에 더"} {
		if _, err := parseDoOutputKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
