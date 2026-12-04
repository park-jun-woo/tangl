//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseStructureNames — B8: Subject shape, duplicate sections, empty bodies, ill-formed names, and gate range are parser errors at their line
package parser

import "testing"

// TestParseStructureNames covers B8: problems that used to produce a broken
// .geul (or a misleading or position-less error) are now parser errors with
// the offending line.
func TestParseStructureNames(t *testing.T) {
	const subj = "## tangl:Subject\n- this document is `t`\n\n"
	const cases = subj + "## tangl:Cases\n- in case of `c`\n  - `a` is a general rule\n"
	for _, tc := range []parseErrorCase{
		{"s04 duplicate rules", subj + "## tangl:Rules\n- `r` when `x` is empty\n\n## tangl:Rules\n\n## tangl:Cases\n- in case of `c`\n", 7, "duplicate tangl:Rules section (first declared at line 4)"},
		{"s05 duplicate subject", subj + "## tangl:Subject\n- this document is `u`\n", 4, "duplicate tangl:Subject section"},
		{"s06 subject two items", "## tangl:Subject\n- this document is `t`\n- this document is `u`\n", 3, "tangl:Subject takes exactly one item"},
		{"s07 subject prose item", "## tangl:Subject\n- this document is `t`\n- version 2 of the policy\n", 3, "tangl:Subject takes exactly one item"},
		{"i08 subject child", "## tangl:Subject\n- this document is `t`\n  - see `x` from `y`\n", 3, "takes no nested items"},
		{"empty cases section", subj + "## tangl:Cases\n", 4, "tangl:Cases requires at least one"},
		{"p02 provides without body", cases + "\n## tangl:Provides\n- provides `p`\n", 9, "needs at least one nested item"},
		{"p03 every without body", cases + "\n## tangl:Internal\n- every 30s until `c`\n", 9, "needs at least one nested run"},
		{"on without body", cases + "\n## tangl:Internal\n- on start\n", 9, "needs at least one nested run"},
		{"d09 struct without fields", subj + "## tangl:Definitions\n- `applicant` means\n" + "\n## tangl:Cases\n- in case of `c`\n", 5, "expected a value or nested 'has `field` as Type' items"},
		{"n04 empty node name", cases + "  - `` is a counter rule\n", 7, "invalid name \"\": empty name"},
		{"n05b empty case name", cases + "\n- in case of ``\n  - `z` is a general rule\n", 8, "empty name"},
		{"n06 empty required", cases + "  - `` is required\n", 7, "empty name"},
		{"n07 empty subject", "## tangl:Subject\n- this document is ``\n\n## tangl:Cases\n- in case of `c`\n", 2, "empty name"},
		{"empty see names", subj + "## tangl:See\n- see `` from ``\n\n## tangl:Cases\n- in case of `c`\n", 5, "empty name"},
		{"empty func ref", cases + "  - do ``.`` when `a`\n", 7, "empty name"},
		{"empty provides run", cases + "\n## tangl:Provides\n- provides `p`\n  - run ``\n", 10, "empty name"},
		{"leading space", cases + "  - ` b` is a counter rule\n", 7, "leading or trailing whitespace"},
		{"trailing space", cases + "  - `b ` is a counter rule\n", 7, "leading or trailing whitespace"},
		{"double space", cases + "  - `b  c` is a counter rule\n", 7, "consecutive spaces"},
		{"tab in name", cases + "  - `b\tc` is a counter rule\n", 7, "control character"},
		{"nul in name", cases + "  - `b\x00c` is a counter rule\n", 7, "control character"},
		{"invalid utf8", cases + "  - `b\xffc` is a counter rule\n", 7, "invalid UTF-8"},
		{"struck empty name is a comment", cases + "  - ~~`` is a counter rule~~\n", 0, ""},
		{"quoted backticks are not names", subj + "## tangl:Definitions\n- `x` means \"a `` b\"\n\n## tangl:Cases\n- in case of `c`\n", 0, ""},
		{"c14 gate over 100", cases + "  - do `f` when `a` if at least 150% certain\n", 7, "certainty percent 150 is out of range 0..100"},
		{"gate 100 ok", cases + "  - do `f` when `a` if at least 100% certain\n", 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) { checkParseErrorCase(t, tc) })
	}
}
