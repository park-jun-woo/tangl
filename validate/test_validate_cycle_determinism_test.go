//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestValidateCycleDeterminism — cycle diagnostics are identical across runs and report every independent cycle once
package validate

import "testing"

// TestValidateCycleDeterminism pins the cycle diagnostics (B4): the same
// document must produce byte-identical Validate output on every run (map
// iteration order must not leak), every independent cycle is reported exactly
// once with its path, and per-case cycles name their case.
func TestValidateCycleDeterminism(t *testing.T) {
	head := "## tangl:Subject\n- this document is `t`\n\n## tangl:See\n- see `m` from `x/m`\n\n## tangl:Cases\n"
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "two independent run cycles",
			src: head +
				"- in case of `c1`\n  - `a` is a general rule using `m`.`isA`\n  - run `c2` when `a`\n" +
				"- in case of `c2`\n  - `a` is a general rule using `m`.`isA`\n  - run `c1` when `a`\n" +
				"- in case of `d1`\n  - `a` is a general rule using `m`.`isA`\n  - run `d2` when `a`\n" +
				"- in case of `d2`\n  - `a` is a general rule using `m`.`isA`\n  - run `d1` when `a`\n",
			want: "cyc.md:8: run cycle detected at \"c1\": \"c1\" -> \"c2\" -> \"c1\"\n" +
				"cyc.md:14: run cycle detected at \"d1\": \"d1\" -> \"d2\" -> \"d1\"",
		},
		{
			name: "three-node attack cycle names its case",
			src: head +
				"- in case of `c1`\n  - `a` is a general rule using `m`.`isA`\n  - `b` is a counter rule using `m`.`isB`\n" +
				"  - `k` is an except rule using `m`.`isK`\n" +
				"  - don't `a` when `b`\n  - don't `b` when `k`\n  - don't `k` when `a`\n",
			want: "cyc.md:9: case \"c1\": don't cycle detected at \"a\": \"a\" -> \"k\" -> \"b\" -> \"a\"",
		},
		{
			name: "supersede cycle names its case",
			src: head +
				"- in case of `c1`\n  - `a` is a general rule using `m`.`isA`\n  - `b` is a counter rule using `m`.`isB`\n" +
				"  - `a` supersedes `b`\n  - `b` supersedes `a`\n",
			want: "cyc.md:9: case \"c1\": supersedes cycle detected at \"a\": \"a\" -> \"b\" -> \"a\"",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assertValidateStable(t, tc.src, "cyc.md", tc.want) })
	}
}
