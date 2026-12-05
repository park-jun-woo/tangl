//ff:func feature=tangl type=parser control=sequence
//ff:what TestRenderStmtExtra — round-trip statement forms absent from the fixture corpus
package en

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/parser"
	"github.com/park-jun-woo/tangl/pkg/tangeul"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
)

// TestRenderStmtExtra covers statement forms the fixtures do not exercise — struct
// definitions with `has` fields, a node with `with`+`qualified`, `checking`,
// require-as-type, provides do statements (once with a certainty gate, and
// unless), numbered body markers, and an `on <event>` internal — by
// encoding a synthetic document, rendering it (mode 2), re-parsing, and asserting
// the AST is unchanged up to Line.
func TestRenderStmtExtra(t *testing.T) {
	src := "## tangl:Subject\n- this document is `demo`\n\n" +
		"## tangl:See\n- see `p` from `pkg/p`\n\n" +
		"## tangl:Definitions\n" +
		"- `threshold` means 10 as `p`.`T`\n" +
		"- `applicant` means\n" +
		"  - has `income` as Currency\n" +
		"  - has `spec` as `p`.`Spec`\n\n" +
		"## tangl:Cases\n" +
		"- in case of `can go`\n" +
		"  1. `user` is required\n" +
		"  2. `age` is required as Integer\n" +
		"  3. `ok` is a general rule using `p`.`check` with `threshold` qualified 0.75\n" +
		"  4. `bad` is a counter rule using `p`.`isBad`\n" +
		"  5. `warn` is an except rule using `p`.`warn`\n" +
		"  6. don't `ok` when `bad`\n" +
		"- in case of `can sub`\n" +
		"  1. `x` is required\n" +
		"  2. `y` is a general rule checking `can go`\n\n" +
		"## tangl:Provides\n" +
		"- provides `entry`\n" +
		"  1. `user` is required\n" +
		"  2. do `p`.`act` once when `can go` if at least 80% certain\n" +
		"  3. do `p`.`sub` unless `can sub`\n\n" +
		"## tangl:Internal\n" +
		"- on `p`.`event`\n" +
		"  1. run `can go`\n" +
		"- every 30s until `can go`\n" +
		"  1. run `can go`\n"

	d, err := ENCodec{}.Encode([]byte(src), "extra.md")
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	rendered, err := doc.Render(d, ENCodec{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	reparsed, err := parser.ParseSource(string(rendered), d.AST.Path)
	if err != nil {
		t.Fatalf("re-parse failed: %v\n---\n%s", err, rendered)
	}
	if !tangeul.EqualIgnoringLine(d.AST, reparsed) {
		t.Errorf("re-parsed AST differs\n--- rendered ---\n%s", rendered)
	}
}
