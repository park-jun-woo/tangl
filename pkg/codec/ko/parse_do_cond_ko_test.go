//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoCondKo — bare 면, 확신 gate, bad gate, and stray condition text
package ko

import "testing"

// TestParseDoCondKo checks the three outcomes of parseDoCondKo: a bare 면 gives
// no gate, a 확신 gate gives its Certainty, and a malformed gate or other text
// is an error.
func TestParseDoCondKo(t *testing.T) {
	if c, err := parseDoCondKo(" 면 ", 1, "t.md"); err != nil || c != nil {
		t.Errorf("bare 면 = %+v, %v", c, err)
	}
	if c, err := parseDoCondKo(" 확신 75% 이상이면 ", 1, "t.md"); err != nil || c == nil || c.Percent != 75 || c.Op != "at least" {
		t.Errorf("gate = %+v, %v", c, err)
	}
	for _, in := range []string{" 확신 150% 이상이면 ", " 그리고 "} {
		if _, err := parseDoCondKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
