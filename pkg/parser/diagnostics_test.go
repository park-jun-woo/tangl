//ff:func feature=tangl type=parser control=sequence
//ff:what TestDiagnostics — ParseSource errors are a located diag.List with TGP codes, for section and item errors
package parser

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestDiagnostics(t *testing.T) {
	_, err := ParseSource("## tangl:Bogus\n", "a.md")
	l, ok := diag.FromError(err)
	if !ok || len(l) != 1 || l[0].Code != diag.CodeUnknownSection || l[0].Pos.Line != 1 || l[0].Pos.Col != 1 {
		t.Fatalf("section error: %#v", l)
	}
	src := "## tangl:Subject\n- this document is `x` of `p`\n\n## tangl:Cases\n- in case of `c`\n  1. `a` is a general rule\n  1. `b` is a general rule\n  3. bogus\n"
	_, err = ParseSource(src, "a.md")
	l, ok = diag.FromError(err)
	if !ok || len(l) != 2 {
		t.Fatalf("item errors: %v", err)
	}
	if l[0].Code != diag.CodeListNumber || l[0].Pos.Line != 7 || l[0].Pos.Col != 6 || l[0].End.Col != 27 {
		t.Fatalf("first: %#v", l[0])
	}
	if l[1].Severity != diag.Error || l[1].Pos.Line != 8 {
		t.Fatalf("second: %#v", l[1])
	}
	if l.Error() != err.Error() {
		t.Fatal("list text must equal the error text")
	}
	_, err = ParseSource("## tangl:Subject\n- this document is `x` of `p`\n## tangl:See\n", "a.md")
	if l, _ := diag.FromError(err); len(l) == 0 || l[0].Code != diag.CodeRequiredSection {
		t.Fatalf("required: %v", err)
	}
	_, err = ParseSource("## tangl:Cases\n## tangl:Subject\n", "a.md")
	if l, _ := diag.FromError(err); len(l) == 0 || l[0].Code != diag.CodeSectionOrder {
		t.Fatalf("order: %v", err)
	}
}
