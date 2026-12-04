//ff:func feature=tangl type=validator control=sequence
//ff:what TestValidateReferences — ValidateReferences collects every dangling reference with its line, and nothing else
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/parser"
)

// TestValidateReferences pins B9's validate half: only the reference checks
// run (a cycle or undo-without-do is not reported), all dangling references
// come back together, each at its source line, in line order.
func TestValidateReferences(t *testing.T) {
	src := "## tangl:Subject\n- this document is `x`\n\n## tangl:Cases\n" +
		"- in case of `c1`\n  - `a` is a general rule checking `nope`\n  - don't `a` when `ghost`\n" +
		"  - `a` supersedes `phantom`\n  - run `c2` when `a`\n  - undo `q`.`back` when `a`\n" +
		"- in case of `c2`\n  - `b` is a general rule using `z`.`isB`\n  - run `c1` when `b`\n\n" +
		"## tangl:Provides\n- provides `e`\n  - run `missing`\n"
	doc, err := parser.ParseSource(src, "r.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	got := ValidateReferences(doc)
	want := "r.md:6: case \"c1\": node \"a\" checking target case \"nope\" does not exist\n" +
		"r.md:7: case \"c1\": don't attacker \"ghost\" is not a registered node\n" +
		"r.md:8: case \"c1\": supersedes target \"phantom\" is not a registered node\n" +
		"r.md:10: case \"c1\": exec references undeclared package alias \"q\"\n" +
		"r.md:12: case \"c2\": node \"b\" uses undeclared package alias \"z\"\n" +
		"r.md:16: provides \"e\": run case \"missing\" does not exist"
	if got == nil || got.Error() != want {
		t.Fatalf("ValidateReferences =\n%v\nwant\n%s", got, want)
	}
	clean, _ := parser.ParseSource("## tangl:Subject\n- this document is `x`\n\n## tangl:Rules\n- `r` when `w`.`f` holds\n\n"+
		"## tangl:Cases\n- in case of `c1`\n  - `a` is a general rule\n  - run `c1` when `a`\n", "ok.md")
	if err := ValidateReferences(clean); err != nil {
		t.Fatalf("a run self-cycle and a host call's alias (the stream carries it) are not reference errors: %v", err)
	}
	if Validate(clean) == nil {
		t.Fatal("Validate must still report them")
	}
}
