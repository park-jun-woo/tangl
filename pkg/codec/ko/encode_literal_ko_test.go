//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestEncodeLiteralKo — B7: stray particles/operator pieces in literals, attached particles, 다음 을, every-until without comma, unknown interval units
package ko

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// TestEncodeLiteralKo encodes one small document per case: a case either fails
// with every wanted "t.md:N: …" fragment, or succeeds and its AST JSON holds
// every wanted fragment.
func TestEncodeLiteralKo(t *testing.T) {
	head := "## tangl:주제\n- 이 문서는 `p` 의 `t` 이다\n\n"
	tail := "\n## tangl:사안\n- `c` 의 경우에\n  1. `r` 은 일반 규칙이다\n"
	rule := func(cond string) string { return head + "## tangl:규칙\n- " + cond + " `r` 이다\n" + tail }
	def := func(stmt string) string {
		return head + "## tangl:정의\n- " + stmt + "\n\n## tangl:규칙\n- `x` 이면 `r` 이다\n" + tail
	}
	every := func(trig string) string {
		return head + "## tangl:규칙\n- `x` 이면 `r` 이다\n" + tail + "\n## tangl:내부\n- " + trig + "\n  1. `c` 면 `f` 한다\n"
	}
	cases := []struct {
		name    string
		src     string
		wantErr string
		wantAST []string
	}{
		{"p21 만 before number", rule("`신용점수` 가 만 650 이상이면"), "t.md:5: unquoted literal \"만 650\" contains the separate word \"만\"", nil},
		{"p22 만 after quote", rule(`"등급" 이 "VIP" 만 같으면`), "t.md:5: ", nil},
		{"p22b 만 after quoted value", rule("`등급` 이 \"VIP\" 만 같으면"), "t.md:5: unexpected text after quoted literal", nil},
		{"p23 에게", rule("`신용점수` 가 650 에게 이상이면"), "t.md:5: unquoted literal \"650 에게\"", nil},
		{"k27 보다 as particle", rule("`신용점수` 가 650 보다 이상이면"), "t.md:5: unquoted literal \"650 보다\"", nil},
		{"께서 in literal", rule("`등급` 이 VIP 께서 와 같으면"), "t.md:5: unquoted literal", nil},
		{"backtick in literal", rule("`등급` 이 A `b` 중 하나면"), "t.md:5: ", nil},
		{"missing value", rule("`등급` 이 와 같으면"), "t.md:5: expected a value", nil},
		{"value before empty op", rule("`등급` 이 5 비어 있으면"), "t.md:5: unexpected value", nil},
		{"p13 attached particle after quote", rule("`등급` 이 \"VIP\"와 같으면"), "", []string{`"value": "VIP"`}},
		{"spaced particle after quote", rule("`등급` 이 \"VIP\" 와 같으면"), "", []string{`"value": "VIP"`}},
		{"quoted value keeps spaces", rule("`등급` 이 \"A 와\" 와 같으면"), "", []string{`"value": "A 와"`}},
		{"attached particle after number", rule("`점수` 가 650와 같으면"), "", []string{`"value": "650"`}},
		{"hangul word keeps 과 ending", rule("`항목` 이 사과 같으면"), "", []string{`"value": "사과"`}},
		{"is in list", rule("`등급` 이 \"A\", B, \"C D\" 중 하나면"), "", []string{`"value": "A, B, C D"`}},
		{"is in item with comma", rule("`등급` 이 \"B,C\", D 중 하나면"), "t.md:5: invalid list item", nil},
		{"is in empty item", rule("`등급` 이 A, , B 중 하나면"), "t.md:5: invalid list item", nil},
		{"p27 만 in definition", def("`신용 기준` 은 650 만 뜻한다"), "t.md:5: unquoted literal \"650 만\"", nil},
		{"m01 particle omitted", def("`마을 이름` 은 마을 뜻한다"), "", []string{`"value": "마을"`}},
		{"m02 particle attached", def("`마을 이름` 은 마을을 뜻한다"), "", []string{`"value": "마을"`}},
		{"m03 other allomorph", def("`마을 이름` 은 마을 를 뜻한다"), "", []string{`"value": "마을"`}},
		{"number attached", def("`한도` 는 650을 뜻한다"), "", []string{`"value": "650"`}},
		{"quoted 다음 is a constant", def("`구분` 은 \"다음\" 을 뜻한다"), "", []string{`"value": "다음"`}},
		{"empty value", def("`한도` 는 을 뜻한다"), "t.md:5: expected a value", nil},
		{"k24 다음 을 spaced", def("`신청인` 은 다음 을 뜻한다\n  - `연소득` 을 가진다, 타입 Currency"), "", []string{`"name": "연소득"`}},
		{"d0 bare 다음 without fields", def("`빈칸` 은 다음 을 뜻한다"), "t.md:5: expected a value or nested", nil},
		{"p17 until without comma", every("매 30초마다 `c` 까지"), "", []string{`"interval": "30s"`, `"until": "c"`}},
		{"until with comma", every("매 30초마다, `c` 까지"), "", []string{`"interval": "30s"`, `"until": "c"`}},
		{"clock time", every("매 7:00"), "", []string{`"interval": "7:00"`}},
		{"canonical ascii", every("매 1h30m마다"), "", []string{`"interval": "1h30m"`}},
		{"unknown unit", every("매 30바나나마다"), "t.md:12: unrecognized interval \"30바나나\"", nil},
		{"spaced unknown unit", every("매 30 바나나마다"), "t.md:12: unrecognized interval", nil},
		{"unit without number", every("매 초마다"), "t.md:12: unrecognized interval", nil},
	}
	for _, c := range cases {
		d, err := KoCodec{}.Encode([]byte(c.src), "t.md")
		if c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
			t.Errorf("%s: error = %v, want containing %q", c.name, err, c.wantErr)
		}
		if c.wantErr == "" && err != nil {
			t.Errorf("%s: unexpected error: %v", c.name, err)
		}
		if c.wantErr != "" || err != nil {
			continue
		}
		js, _ := json.MarshalIndent(d.AST, "", " ")
		missing := slices.DeleteFunc(slices.Clone(c.wantAST), func(w string) bool { return strings.Contains(string(js), w) })
		if len(missing) > 0 {
			t.Errorf("%s: AST missing %q\n%s", c.name, missing, js)
		}
	}
}
