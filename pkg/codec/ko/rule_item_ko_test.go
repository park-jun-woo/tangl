//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRuleItemKo — 규칙 entries by pattern: canonical condition forms parse; S2 misreads and malformed conditions are coded errors
package ko

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestRuleItemKo(t *testing.T) {
	nested := []scan.Item{
		{Text: "다음 중", Children: []scan.Item{{Text: "`등급` 이 \"VIP\"와 같으면"}, {Text: "~~또는 `x` 이면~~", Struck: true}, {Text: "그리고 `연체` 가 비어 있으면"}}},
		{Text: "또는 `직원`이면"},
		{Text: "그리고 `a` 의 `b` 가 아니고"},
		{Text: "그리고 `검사`.`isSpam` 가 참이면"},
		{Text: "또는 다음이 아니면", Children: []scan.Item{{Text: "`q` 이면"}}},
		{Text: "그리고 `쿠폰들` 중 `c` 가 다음인 것이 있으면", Children: []scan.Item{{Text: "`c` 의 `상태` 가 \"활성\" 과 같으면"}}},
		{Text: "그리고 `쿠폰들` 중 `c` 가 `c` 의 `최소가격` 이 `기본가` 이하인 것이 있으면"},
	}
	ok := []struct {
		it   scan.Item
		want string
	}{
		{scan.Item{Text: "`신용점수` 가 650 이상이면 `신용 충분` 이다"}, `"op":"is at least","value":"650"`},
		{scan.Item{Text: "`x` 이면 `n`이다"}, `"field":"x","op":"equals","value":"true"`},
		{scan.Item{Text: "`n` 은 `f` 쓰는 규칙이다"}, `"using":{"name":"f"}`},
		{scan.Item{Text: "다음이면 `n` 이다", Children: nested}, `"binder":"c"`},
	}
	for _, c := range ok {
		r, err := ruleItemKo(c.it, "t.md")
		js, _ := json.Marshal(r)
		if err != nil || !strings.Contains(string(js), c.want) {
			t.Errorf("%q: %s err=%v, want %s", c.it.Text, js, err, c.want)
		}
	}
	bad := []struct {
		it   scan.Item
		code string
	}{
		{scan.Item{Text: "`a` 는 `n` 이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`a` 가 `n` 이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`a` `n` 이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`a` 의 `b` `n` 이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`a` 는 아니고 `n` 이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`n` 이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`a` 이면 `n` 이다다"}, diag.CodeUnknownStatement},
		{scan.Item{Text: "`a 이면 `n` 이다"}, diag.CodeSyntax},
		{scan.Item{Text: "\"a 이면 `n` 이다"}, diag.CodeSyntax},
		{scan.Item{Text: "`a` 이면 `n` 이다", Children: []scan.Item{{Text: "`b` 이면"}}}, diag.CodeNoNestedItems},
		{scan.Item{Text: "`a` 가 5 보다 크면 `n` 이다"}, ""},
		{scan.Item{Text: "`a` 가 VIP 만 과 같으면 `n` 이다"}, diag.CodeLiteral},
		{scan.Item{Text: "다음이면 `n` 이다"}, diag.CodeNestedItemsNeeded},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "그리고 `a` 이면"}}}, diag.CodeSyntax},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`a` 이면"}, {Text: "`b` 이면"}}}, diag.CodeSyntax},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`a` 는"}}}, diag.CodeSyntax},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`s` 중 5 이면"}}}, diag.CodeSyntax},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`a` 가 \"x 와 같으면"}}}, diag.CodeSyntax},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`a` 이면", Children: []scan.Item{{Text: "`b` 이면"}}}}}, diag.CodeNoNestedItems},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`s` 중 `c` 가 `c` 이면"}}}, diag.CodeSyntax},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`s` 중 `c` 가 다음인 것이 있으면"}}}, diag.CodeNestedItemsNeeded},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`s` 중 `c` 가 `c` 인 것이 있으면", Children: []scan.Item{{Text: "`b` 이면"}}}}}, diag.CodeNoNestedItems},
		{scan.Item{Text: "다음이면 `n` 이다", Children: []scan.Item{{Text: "`s` 중 `c` 가 `c` 는 것이 있으면"}}}, diag.CodeSyntax},
	}
	for _, c := range bad {
		if _, err := ruleItemKo(c.it, "t.md"); codeOfKo(err) != c.code {
			t.Errorf("%q: err = %v, want %q", c.it.Text, err, c.code)
		}
	}
}
