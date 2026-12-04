//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestMalformedHeader — tests malformedHeader over the tangl header variants and ordinary lines
package scan

import "testing"

func TestMalformedHeader(t *testing.T) {
	cases := map[string]bool{
		"## tangl:Subject":       false,
		"## tangl:주제":            false,
		"  ## tangl:Cases":       false,
		"##tangl:Subject":        true,
		"### tangl:Subject":      true,
		"# tangl:Subject":        true,
		"## Tangl:Subject":       true,
		"##  tangl:Subject":      true,
		"## tangl :Subject":      true,
		"## tangl:":              true,
		"## TANGL:주제":            true,
		"## Rules (tangl:Rules)": false,
		"## tangled":             false,
		"## tangl notes":         false,
		"- `x` 는 필수다":            false,
		"#tag":                   false,
	}
	for in, want := range cases {
		if got := malformedHeader(in); got != want {
			t.Errorf("malformedHeader(%q) = %v, want %v", in, got, want)
		}
	}
}
