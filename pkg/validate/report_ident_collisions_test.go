//ff:func feature=tangl type=validator control=sequence
//ff:what TestReportIdentCollisions — later owner reported against the first; same owner and repeated pairs skipped
package validate

import "testing"

func TestReportIdentCollisions(t *testing.T) {
	entries := []goIdentEntry{
		{"x", "rule \"x\"", 1},
		{"x", "rule \"x\"", 2},
		{"xGraph", "case \"x\"", 3},
		{"x", "rule \"X\"", 4},
		{"X", "rule \"X\"", 4},
		{"xGraph", "case \"x graph\"", 5},
		{"xGraph", "case \"x graph\"", 5},
	}
	errs := reportIdentCollisions("p", "s: ", entries)
	want := []string{
		`p:4: s: rule "X" becomes Go identifier "x", colliding with rule "x"`,
		`p:5: s: case "x graph" becomes Go identifier "xGraph", colliding with case "x"`,
	}
	if len(errs) != 2 || errs[0].Error() != want[0] || errs[1].Error() != want[1] {
		t.Fatalf("got %v", errs)
	}
}
