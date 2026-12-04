//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestValidateReferencesLineOrder — encode-time dangling references are reported top to bottom, not grouped by check
package validate

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/parser"
)

// TestValidateReferencesLineOrder pins that ValidateReferences sorts its
// violations by .md line: the checks run per kind (attack, supersede, exec,
// run, endpoint ...), so without sorting a document whose dangling references
// are interleaved came out as 9, 11, 8 instead of 8, 9, 11.
func TestValidateReferencesLineOrder(t *testing.T) {
	src := "## tangl:Subject\n- this document is `t`\n\n## tangl:See\n- see `m` from `x/m`\n\n## tangl:Cases\n- in case of `c`\n  - do `m`.`f` when `ghost exec`\n  - `a` is a general rule using `m`.`a`\n  - don't `a` when `ghost attacker`\n  - run `ghost case` when `a`\n"
	doc, err := parser.ParseSource(src, "o.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	verr := ValidateReferences(doc)
	if verr == nil {
		t.Fatal("ValidateReferences accepted dangling references")
	}
	lines := strings.Split(verr.Error(), "\n")
	prev := 0
	for _, l := range lines {
		n := errLine("o.md", errAtLineOnly(l))
		if n < prev {
			t.Fatalf("violations out of line order:\n%v", verr)
		}
		prev = n
	}
	if len(lines) != 3 {
		t.Fatalf("want 3 violations, got %d:\n%v", len(lines), verr)
	}
}
