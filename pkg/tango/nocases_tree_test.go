//ff:func feature=tangl type=util control=sequence
//ff:what noCasesTree — test fixture: package ops whose case-less EN and KO documents condition their do statements on a sibling's case that checks package policy in .., and package solo without any case
package tango

// noCasesTree returns the documents of three TANGL packages, as writeTree takes
// them. ops/gate.md holds the only case of ops, `can ship`, which checks
// policy/policy.md's `approved` through See `policy` from `../policy`. The
// other ops documents have no tangl:Cases/tangl:사안 section: ops/ship.md
// (English, only Provides) conditions its endpoint on `can ship` (when and
// unless), ops/tick.md (Korean, only 내부) conditions its start handler on it,
// and ops/ping.md (English, Provides and Internal) has only unconditional do
// statements. Package solo has a single document and no case at all: only a
// required input and unconditional do statements. The case of the package in
// .. is reached through the sibling's checking (shopTree conditions a do on
// `alias`.`case` directly).
func noCasesTree() map[string]string {
	return map[string]string{
		"policy/policy.md": "## tangl:Subject\n- this document is `policy` of `policy`\n\n" +
			"## tangl:See\n- see `expression` from `github.com/park-jun-woo/toulmin/go/pkg/expression`\n\n" +
			"## tangl:Rules\n- `funded` uses `expression`.`IsGreaterThan` with {value: ctx[\"balance\"], target: 0}\n\n" +
			"## tangl:Cases\n" +
			"- in case of `approved`\n" +
			"  1. `funded` is a general rule\n",
		"ops/gate.md": "## tangl:Subject\n- this document is `gate` of `ops`\n\n" +
			"## tangl:See\n- see `policy` from `../policy`\n\n" +
			"## tangl:Cases\n" +
			"- in case of `can ship`\n" +
			"  1. `ok` is a general rule checking `policy`.`approved`\n",
		"ops/ship.md": "## tangl:Subject\n- this document is `ship` of `ops`\n\n" +
			"## tangl:Provides\n" +
			"- provides `ship order`\n" +
			"  1. `balance` is required\n" +
			"  2. do `reserve` when `can ship`\n" +
			"  3. do `reject` unless `can ship`\n",
		"ops/tick.md": "## tangl:주제\n- 이 문서는 `ops` 의 `tick` 이다\n\n" +
			"## tangl:내부\n" +
			"- `start` 발생 시\n" +
			"  1. `can ship` 면 한 번만 `reserve` 한다\n",
		"ops/ping.md": "## tangl:Subject\n- this document is `ping` of `ops`\n\n" +
			"## tangl:Provides\n" +
			"- provides `ping`\n" +
			"  1. do `reject`\n\n" +
			"## tangl:Internal\n" +
			"- every 1s\n" +
			"  1. do `reject` once\n",
		"solo/solo.md": "## tangl:Subject\n- this document is `solo` of `solo`\n\n" +
			"## tangl:Provides\n" +
			"- provides `hello`\n" +
			"  1. `name` is required\n" +
			"  2. do `greet`\n\n" +
			"## tangl:Internal\n" +
			"- on start\n" +
			"  1. do `greet` once\n",
	}
}
