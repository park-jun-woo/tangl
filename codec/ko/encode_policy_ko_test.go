//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestEncodePolicyKo — EN-parity structural policy: unread lines, header variants, children, empty bodies, names, gates, collected file:N errors
package ko

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestEncodePolicyKo edits one line-numbered base document per case and checks
// that Encode either succeeds (want nil) or reports every wanted "t.md:N: …"
// fragment, with every reported line carrying a positive line number.
func TestEncodePolicyKo(t *testing.T) {
	base := []string{"",
		"## tangl:주제",
		"- 이 문서는 `t` 이다",
		"",
		"## tangl:정의",
		"- `한도` 는 100 을 뜻한다",
		"- `신청인` 은 다음을 뜻한다",
		"  - `연소득` 을 가진다, 타입 Currency",
		"",
		"## tangl:규칙",
		"- `금액` 이 100 보다 크면 `큰 금액` 이다",
		"",
		"## tangl:사안",
		"- `출금` 의 경우에",
		"  - `금액` 은 필수다",
		"  - `큰 금액` 은 일반 규칙이다",
		"",
		"## tangl:업무",
		"- `이체` 를 한다면",
		"  - `출금` 진행한다",
		"",
		"## tangl:내부",
		"- 매 30초마다",
		"  - `출금` 진행한다",
	}
	lineRe := regexp.MustCompile(`^t\.md:[1-9][0-9]*: `)
	cases := []struct {
		name string
		set  map[int]string
		want []string
	}{
		{"base ok", nil, nil},
		{"prose line in body", map[int]string{14: "  - `금액` 은 필수다\n  메모"}, []string{"t.md:15: unrecognized line"}},
		{"star marker", map[int]string{14: "  * `금액` 은 필수다"}, []string{"t.md:14: unrecognized line"}},
		{"no-space marker", map[int]string{19: "  -`출금` 진행한다"}, []string{"t.md:19: unrecognized line"}},
		{"tab marker", map[int]string{19: "  -\t`출금` 진행한다"}, []string{"t.md:19: unrecognized line"}},
		{"paren marker", map[int]string{5: "1) `한도` 는 100 을 뜻한다"}, []string{"t.md:5: unrecognized line"}},
		{"shallow sibling", map[int]string{15: " - `큰 금액` 은 일반 규칙이다"}, []string{"t.md:15: unrecognized line"}},
		{"dedented top", map[int]string{2: "  - 이 문서는 `t` 이다\n- 이 문서는 `u` 이다"}, []string{"t.md:3: unrecognized line"}},
		{"hash line keeps section", map[int]string{14: "#2 메모\n  - `금액` 은 필수다"}, []string{"t.md:14: unrecognized line"}},
		{"header no space", map[int]string{17: "##tangl:업무"}, []string{"t.md:17: malformed tangl section header"}},
		{"header h3", map[int]string{17: "### tangl:업무"}, []string{"t.md:17: malformed tangl section header"}},
		{"header h1", map[int]string{17: "# tangl:업무"}, []string{"t.md:17: malformed tangl section header"}},
		{"header capital", map[int]string{17: "## Tangl:업무"}, []string{"t.md:17: malformed tangl section header"}},
		{"header two spaces", map[int]string{17: "##  tangl:업무"}, []string{"t.md:17: malformed tangl section header"}},
		{"fenced header ignored", map[int]string{1: "```\n## tangl:사안\n```\n## tangl:주제"}, nil},
		{"bom ignored", map[int]string{1: "\ufeff## tangl:주제"}, nil},
		{"subject child", map[int]string{2: "- 이 문서는 `t` 이다\n  - `x` 는 필수다"}, []string{"t.md:3: unexpected nested item"}},
		{"const child", map[int]string{5: "- `한도` 는 100 을 뜻한다\n  - `a` 를 가진다, 타입 Text"}, []string{"t.md:6: unexpected nested item"}},
		{"field child", map[int]string{7: "  - `연소득` 을 가진다, 타입 Currency\n    - `a` 를 가진다, 타입 Text"}, []string{"t.md:8: unexpected nested item"}},
		{"one-line rule child", map[int]string{10: "- `금액` 이 100 보다 크면 `큰 금액` 이다\n  - `금액` 이 5 보다 크면"}, []string{"t.md:11: unexpected nested item"}},
		{"leaf condition child", map[int]string{10: "- 다음이면 `큰 금액` 이다\n  - `금액` 이 100 보다 크면\n    - `x` 이면"}, []string{"t.md:12: unexpected nested item"}},
		{"node child", map[int]string{15: "  - `큰 금액` 은 일반 규칙이다\n    - `a` 는 필수다"}, []string{"t.md:16: unexpected nested item"}},
		{"endpoint run child", map[int]string{19: "  - `출금` 진행한다\n    - `x` 진행한다"}, []string{"t.md:20: unexpected nested item"}},
		{"internal run child", map[int]string{23: "  - `출금` 진행한다\n    - `x` 진행한다"}, []string{"t.md:24: unexpected nested item"}},
		{"empty struct", map[int]string{7: ""}, []string{"t.md:6: expected at least one nested"}},
		{"empty endpoint", map[int]string{19: ""}, []string{"t.md:18: expected at least one nested"}},
		{"empty internal", map[int]string{23: ""}, []string{"t.md:22: expected at least one nested"}},
		{"empty nested rule", map[int]string{10: "- 다음이면 `큰 금액` 이다"}, []string{"t.md:10: expected at least one condition"}},
		{"two subjects", map[int]string{2: "- 이 문서는 `t` 이다\n- 이 문서는 `u` 이다"}, []string{"t.md:3: tangl:주제 allows only one statement"}},
		{"duplicate section", map[int]string{23: "  - `출금` 진행한다\n\n## tangl:내부\n- 매 1분마다\n  - `출금` 진행한다"}, []string{"t.md:25: duplicate tangl:내부 section"}},
		{"unknown section", map[int]string{17: "## tangl:모름"}, []string{"t.md:17: unknown tangl section: \"모름\""}},
		{"out of order", map[int]string{23: "  - `출금` 진행한다\n\n## tangl:주제"}, []string{"t.md:25: tangl:주제 appears out of order"}},
		{"empty backtick name", map[int]string{14: "  - `` 은 필수다"}, []string{"t.md:14: empty backtick name"}},
		{"padded backtick name", map[int]string{14: "  - ` 금액` 은 필수다"}, []string{"t.md:14: backtick name \" 금액\" has leading or trailing whitespace"}},
		{"control backtick name", map[int]string{14: "  - `금\x01액` 은 필수다"}, []string{"t.md:14: backtick name", "control character"}},
		{"unbalanced backtick", map[int]string{14: "  - `금액 은 필수다"}, []string{"t.md:14: unbalanced backtick"}},
		{"gate over 100", map[int]string{15: "  - `큰 금액` 은 일반 규칙이다\n  - `큰 금액` 확신 150% 이상이면 `x` 실행한다"}, []string{"t.md:16: certainty percent 150 out of range [0, 100]"}},
		{"ordered gap", map[int]string{14: "  1. `금액` 은 필수다", 15: "  3. `큰 금액` 은 일반 규칙이다"}, []string{"t.md:15: ordered list item numbered 3, expected 2"}},
		{"errors collected", map[int]string{5: "- 한도 는 100 을 뜻한다", 14: "  - `금액` 은 필수"}, []string{"t.md:5: ", "t.md:14: "}},
	}
	for _, c := range cases {
		lines := append([]string(nil), base...)
		for n, s := range c.set {
			lines[n] = s
		}
		src := strings.Join(lines[1:], "\n") + "\n"
		_, err := KoCodec{}.Encode([]byte(src), "t.md")
		if c.want == nil && err != nil {
			t.Errorf("%s: unexpected error: %v", c.name, err)
		}
		if c.want == nil {
			continue
		}
		if err == nil {
			t.Errorf("%s: expected error containing %q, got nil", c.name, c.want)
			continue
		}
		msg := err.Error()
		missing := slices.DeleteFunc(slices.Clone(c.want), func(w string) bool { return strings.Contains(msg, w) })
		if len(missing) > 0 {
			t.Errorf("%s: error %q missing %q", c.name, msg, missing)
		}
		if bad := slices.DeleteFunc(strings.Split(msg, "\n"), lineRe.MatchString); len(bad) > 0 {
			t.Errorf("%s: diagnostic lines without file:N position: %q", c.name, bad)
		}
	}
}
