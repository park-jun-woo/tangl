//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestExistsTermKo — the exists lookahead backs off without operand/중/binder, then needs 것이 있으면 and a nested list or one comparison
package ko

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestExistsTermKo(t *testing.T) {
	kids := []scan.Item{{Text: "`c` 의 `활성` 이면", No: 2}}
	cases := []struct {
		in       string
		children []scan.Item
		want     string
		ok       bool
		code     string
	}{
		{"기준 없음 중 `c` 가 다음인 것이 있으면", nil, "<nil>", false, ""},
		{"다음 중", nil, "<nil>", false, ""},
		{"`쿠폰들` 이면", nil, "<nil>", false, ""},
		{"`쿠폰들` 중 c 가 다음인 것이 있으면", nil, "<nil>", false, ""},
		{"`쿠폰들` 중 `c` 가 다음인 것", nil, "<nil>", true, diag.CodeSyntax},
		{"`쿠폰들` 중 `c` 가 다음인 것이 있으면", kids, "ast.Exists", true, ""},
		{"`쿠폰들` 중 `c` 가 다음인 것이 있으면", nil, "<nil>", true, diag.CodeNestedItemsNeeded},
		{"`쿠폰들` 중 `c` 가 `c` 의 `가격` 이 1 이상인 것이 있으면", nil, "ast.Exists", true, ""},
		{"`쿠폰들` 중 `c` 가 `c` 의 `가격` 이 1 이상인 것이 있으면", kids, "<nil>", true, diag.CodeNoNestedItems},
		{"`쿠폰들` 중 `c` 가 웅앵웅 것이 있으면", nil, "<nil>", true, diag.CodeSyntax},
	}
	for _, c := range cases {
		got, ok, err := existsTermKo(c.in, c.children, 1, "t.md")
		if fmt.Sprintf("%T", got) != c.want || ok != c.ok || codeOfKo(err) != c.code {
			t.Errorf("existsTermKo(%q) = %T, %v, %v; want %s, %v, code %q", c.in, got, ok, err, c.want, c.ok, c.code)
		}
	}
}
