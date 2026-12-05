//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestValidateSeeImportNames — a See alias that is a Go keyword/predeclared name is allowed (imported as <name>pkg); its import-name collisions stay errors
package validate

import "testing"

// TestValidateSeeImportNames pins UPDATE 3 C: See `error` is accepted — gen
// imports it as errorpkg — while a See import name that collides with another
// See import name, a fixed import, a generated helper or a package-level
// identifier is still a Validate error.
func TestValidateSeeImportNames(t *testing.T) {
	sub := "## tangl:Subject\n- this document is `t` of `p`\n\n"
	cases := []struct{ name, src, want string }{
		{"error alias allowed", sub + "## tangl:See\n- see `error` from `x/errors`\n\n## tangl:Cases\n- in case of `open`\n  1. `a` is a general rule\n\n## tangl:Provides\n- provides `p`\n  1. do `error`.`Response` unless `open`\n", ""},
		{"error alias vs errorpkg alias", sub + "## tangl:See\n- see `error` from `x/errors`\n- see `errorpkg` from `x/e2`\n\n## tangl:Cases\n- in case of `c`\n  1. `a` is a general rule using `errorpkg`.`isA`\n  2. `b` is a counter rule using `error`.`isB`\n", "id.md:6: See alias \"errorpkg\" becomes Go identifier \"errorpkg\", colliding with See alias \"error\""},
		{"alias vs fixed import", sub + "## tangl:See\n- see `time` from `x/time`\n\n## tangl:Cases\n- in case of `c`\n  1. `a` is a general rule using `time`.`isA`\n\n## tangl:Internal\n- every 1s\n  1. do `time`.`act` once when `c`\n", "id.md:5: See alias \"time\" becomes Go identifier \"time\", colliding with import \"time\""},
		{"alias vs generated helper", sub + "## tangl:See\n- see `tanglCaseVerdict` from `x/h`\n\n## tangl:Cases\n- in case of `c`\n  1. `a` is a general rule using `tanglCaseVerdict`.`isA`\n", "id.md:5: See alias \"tanglCaseVerdict\" becomes Go identifier \"tanglCaseVerdict\", colliding with generated helper \"tanglCaseVerdict\""},
		{"definition vs renamed import", sub + "## tangl:See\n- see `error` from `x/errors`\n\n## tangl:Definitions\n- `errorpkg` means 1\n\n## tangl:Cases\n- in case of `c`\n  1. `a` is a general rule using `error`.`isA`\n", "id.md:8: definition \"errorpkg\" becomes Go identifier \"errorpkg\", colliding with See alias \"error\""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { assertValidateStable(t, tc.src, "id.md", tc.want) })
	}
}
