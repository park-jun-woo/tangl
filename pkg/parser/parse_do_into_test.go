//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoInto — absent clause, a named ctx output, and the target/as/name errors
package parser

import "testing"

// TestParseDoInto checks that parseDoInto leaves text without "into" untouched,
// reads into ctx["key"] as name (one or two levels), and rejects a three-level key, a non-ctx target, a missing "as",
// and a missing name.
func TestParseDoInto(t *testing.T) {
	if out, rest, err := parseDoInto(" when `X`", 1, "t.md"); err != nil || out != nil || rest != " when `X`" {
		t.Errorf("absent = %+v, %q, %v", out, rest, err)
	}
	if out, rest, err := parseDoInto(" into ctx[\"total\"] as total when", 1, "t.md"); err != nil || out == nil || out.Key != "total" || out.Name != "total" || rest != " when" {
		t.Errorf("present = %+v, %q, %v", out, rest, err)
	}
	if out, _, err := parseDoInto(" into ctx[\"user\"][\"token\"] as token", 1, "t.md"); err != nil || out == nil || out.Key != "user" || out.Sub != "token" || out.Name != "token" {
		t.Errorf("two-level = %+v, %v", out, err)
	}
	for _, in := range []string{" into \"total\" as total", " into ctx[\"a\"][\"b\"][\"c\"] as x", " into ctx[\"total\"] when", " into ctx[\"total\"] as 1x", " into ctx[\"total\"] as"} {
		if _, _, err := parseDoInto(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
