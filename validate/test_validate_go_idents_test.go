//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestValidateGoIdents — names gen cannot turn into compilable Go are Validate errors naming both originals and the identifier
package validate

import "testing"

// TestValidateGoIdents pins B5: every name gen would turn into Go that does
// not compile (colliding identifiers per scope, nameless names, keywords and
// reserved names, shadowed later references, bad package names) and every
// node with more than one run edge is a Validate error, while ordinary
// Hangul and English documents stay clean.
func TestValidateGoIdents(t *testing.T) {
	sub := "## tangl:Subject\n- this document is `t`\n\n"
	see := "## tangl:See\n- see `m` from `x/m`\n\n"
	cases := []struct{ name, src, want string }{
		{"clean hangul and english", sub + see + "## tangl:Rules\n- `점수 충분` when `점수` is at least 5\n\n## tangl:Cases\n- in case of `출금 가능`\n  - `점수 충분` is a general rule\n  - `order received` is a counter rule using `m`.`isA`\n  - don't `점수 충분` when `order received`\n\n## tangl:Provides\n- provides `출금`\n  - check `출금 가능`\n", ""},
		{"english camel collision", sub + "## tangl:Rules\n- `order received` when `s` is at least 5\n- `orderReceived` when `s` is at least 9\n\n## tangl:Cases\n- in case of `c`\n  - `order received` is a general rule\n  - `orderReceived` is a counter rule\n  - don't `order received` when `orderReceived`\n", "id.md:6: rule \"orderReceived\" becomes Go identifier \"orderReceived\", colliding with rule \"order received\"\nid.md:11: case \"c\": node \"orderReceived\" becomes Go identifier \"orderReceived\", colliding with node \"order received\""},
		{"hangul romanization collision", sub + "## tangl:Cases\n- in case of `각 확인`\n  - `a` is a general rule\n- in case of `갂 확인`\n  - `a` is a general rule\n", "id.md:7: case \"갂 확인\" becomes Go identifier \"newGakHwakinGraph\", colliding with case \"각 확인\""},
		{"nameless hanja and emoji", sub + "## tangl:Cases\n- in case of `出金`\n  - `😀` is a general rule\n", "id.md:5: case name \"出金\" has no Go identifier: gen keeps only ASCII letters/digits and Hangul syllables, leaving \"_\"\nid.md:6: node name \"😀\" has no Go identifier: gen keeps only ASCII letters/digits and Hangul syllables, leaving \"_\""},
		{"keyword and reserved node names", sub + "## tangl:Cases\n- in case of `c`\n  - `type` is a general rule\n  - `g` is a general rule\n  - `tangl` is a general rule\n", "id.md:6: case \"c\": node \"type\" becomes Go identifier \"type\", colliding with Go keyword \"type\"\nid.md:7: case \"c\": node \"g\" becomes Go identifier \"g\", colliding with generated name \"g\"\nid.md:8: case \"c\": node \"tangl\" becomes Go identifier \"tangl\", colliding with generated name \"tangl\""},
		{"rule shadows import and predeclared", sub + "## tangl:Rules\n- `strings` when `s` equals 1\n- `error` when `s` equals 2\n- `tangl and` when `s` equals 3\n\n## tangl:Cases\n- in case of `c`\n  - `r` is a general rule\n", "id.md:5: rule \"strings\" becomes Go identifier \"strings\", colliding with import \"strings\"\nid.md:6: rule \"error\" becomes Go identifier \"error\", colliding with predeclared identifier \"error\"\nid.md:7: rule \"tangl and\" becomes Go identifier \"tanglAnd\", colliding with generated helper \"tanglAnd\""},
		{"node var shadows later run graph", sub + see + "## tangl:Cases\n- in case of `x`\n  - `a` is a general rule using `m`.`isA`\n- in case of `y`\n  - `x graph` is a general rule using `m`.`isA`\n  - run `x` when `x graph`\n", "id.md:11: case \"y\": node \"x graph\" becomes Go variable \"xGraph\", which shadows identifier \"xGraph\" used later in the generated case builder"},
		{"node var shadows later alias", sub + see + "## tangl:Cases\n- in case of `c`\n  - `m` is a general rule using `m`.`isA`\n  - `b` is a counter rule using `m`.`isB`\n", "id.md:9: case \"c\": node \"m\" becomes Go variable \"m\", which shadows identifier \"m\" used later in the generated case builder"},
		{"struct field and endpoint collisions", sub + "## tangl:Definitions\n- `look` means\n  - has `a b` as Text\n  - has `aB` as Text\n\n## tangl:Cases\n- in case of `c`\n  - `r` is a general rule\n\n## tangl:Provides\n- provides `look`\n  - check `c`\n", "id.md:14: endpoint \"look\" becomes Go identifier \"Look\", colliding with definition \"look\"\nid.md:7: definition \"look\": field \"aB\" becomes Go identifier \"AB\", colliding with field \"a b\""},
		{"subject keyword", "## tangl:Subject\n- this document is `type`\n\n## tangl:Cases\n- in case of `c`\n  - `r` is a general rule\n", "id.md:0: subject \"type\" becomes Go package name \"type\", which is a Go keyword"},
		{"subject main", "## tangl:Subject\n- this document is `main`\n\n## tangl:Cases\n- in case of `c`\n  - `r` is a general rule\n", "id.md:0: subject \"main\" becomes Go package name \"main\", which needs a func main gen does not emit"},
		{"badly spaced names", sub + "## tangl:Rules\n- ` a ` when `s` equals 1\n- `a  b` when `s` equals 2\n\n## tangl:Cases\n- in case of `c`\n  - `r` is a general rule\n", "id.md:5: Rules entry \" a \" has leading or trailing whitespace\nid.md:6: Rules entry \"a  b\" contains consecutive whitespace"},
		{"two runs on one node", sub + see + "## tangl:Cases\n- in case of `c1`\n  - `a` is a general rule using `m`.`isA`\n  - run `c2` when `a`\n  - run `c3` when `a`\n- in case of `c2`\n  - `a` is a general rule using `m`.`isA`\n- in case of `c3`\n  - `a` is a general rule using `m`.`isA`\n", "id.md:11: case \"c1\": node \"a\" already runs case \"c2\"; a node can run at most one case (split the trigger node to also run \"c3\")"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assertValidateStable(t, tc.src, "id.md", tc.want) })
	}
}
