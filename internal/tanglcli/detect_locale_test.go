//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestDetectLocale — the first `## tangl:` header keyword pins en/ko, and a missing/unknown keyword errors
package tanglcli

import (
	"strings"
	"testing"
)

// TestDetectLocale covers detectLocale's branches: an EN section keyword yields
// "en", a KO keyword yields "ko" (even when preceded by prose), an unknown
// keyword in the first header errors, a source with no `## tangl:` header
// errors, a leading BOM is ignored, a line over 1 MiB is no longer a scanner
// failure, near-miss header variants are `<input>:N: malformed tangl section
// header` errors, and headers inside ``` / ~~~ fences are skipped. Each case is
// checked by checkDetectLocale.
func TestDetectLocale(t *testing.T) {
	cases := []struct {
		name       string
		src        string
		wantLocale string
		wantErr    string
	}{
		{"english subject", "# Title\n\n## tangl:Subject\n- x\n", "en", ""},
		{"korean cases after prose", "설명 문단\n\n## tangl:사안\n- x\n", "ko", ""},
		{"unknown keyword", "## tangl:Bogus\n- x\n", "", "unknown section keyword"},
		{"no header", "just prose, nothing here\n", "", "no `## tangl:` section header"},
		{"oversized line before header", strings.Repeat("a", 2<<20) + "\n## tangl:Subject\n", "en", ""},
		{"leading BOM", "\uFEFF## tangl:주제\n", "ko", ""},
		{"no space after hashes", "x\n##tangl:Subject\n", "", "<input>:2: malformed tangl section header"},
		{"h3", "### tangl:Subject\n", "", "<input>:1: malformed tangl section header"},
		{"h1", "# tangl:Subject\n", "", "<input>:1: malformed tangl section header"},
		{"capitalised", "## Tangl:Subject\n", "", "<input>:1: malformed tangl section header"},
		{"double space", "##  tangl:Subject\n", "", "<input>:1: malformed tangl section header"},
		{"empty name", "\n\n## tangl:\n", "", "<input>:3: malformed tangl section header"},
		{"unknown keyword has line", "\n## tangl:Bogus\n", "", "<input>:2: cannot determine locale"},
		{"not headings", "#2 note\n#tag\n## tangl:규칙\n", "ko", ""},
		{"backtick fence skipped", "```md\n## tangl:Subject\n```\n## tangl:주제\n", "ko", ""},
		{"tilde fence skipped", "~~~~\n## tangl:Subject\n~~~\n# tangl:x\n~~~~\n## tangl:주제\n", "ko", ""},
		{"inner other fence char", "```\n~~~\n## tangl:Subject\n```\n## tangl:주제\n", "ko", ""},
		{"unclosed fence", "```\n## tangl:Subject\n", "", "no `## tangl:` section header"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { checkDetectLocale(t, c.src, c.wantLocale, c.wantErr) })
	}
}
