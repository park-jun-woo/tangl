//ff:func feature=tangl type=parser control=sequence
//ff:what TestParseDoInto — absent clause, a ctx output key, and the bad-reference error
package parser

import "testing"

// TestParseDoInto checks that parseDoInto leaves text without "into" untouched,
// reads into ctx["key"] as an unnamed output, and rejects a non-ctx target.
func TestParseDoInto(t *testing.T) {
	if out, rest, err := parseDoInto(" when `X`", 1, "t.md"); err != nil || out != nil || rest != " when `X`" {
		t.Errorf("absent = %+v, %q, %v", out, rest, err)
	}
	if out, rest, err := parseDoInto(" into ctx[\"total\"] when", 1, "t.md"); err != nil || out == nil || out.Key != "total" || out.Name != "" || rest != " when" {
		t.Errorf("present = %+v, %q, %v", out, rest, err)
	}
	if _, _, err := parseDoInto(" into \"total\"", 1, "t.md"); err == nil {
		t.Error("expected error for a non-ctx target")
	}
}
