//ff:func feature=tangl type=parser control=sequence
//ff:what TestParseDoInto — absent clause, one key, and the missing-literal error
package parser

import "testing"

// TestParseDoInto checks that parseDoInto leaves text without "into" untouched,
// reads one literal, and rejects "into" without a literal.
func TestParseDoInto(t *testing.T) {
	if key, rest, err := parseDoInto(" when `X`", 1, "t.md"); err != nil || key != "" || rest != " when `X`" {
		t.Errorf("absent = %q, %q, %v", key, rest, err)
	}
	if key, rest, err := parseDoInto(" into \"total\" when", 1, "t.md"); err != nil || key != "total" || rest != " when" {
		t.Errorf("present = %q, %q, %v", key, rest, err)
	}
	if _, _, err := parseDoInto(" into total", 1, "t.md"); err == nil {
		t.Error("expected error for an unquoted key")
	}
}
