//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestCondItemKo — 다음 중 / 다음이 아니면 groups, an exists term, and a leaf term; children on a leaf and bad exists terms are errors
package ko

import (
	"fmt"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestCondItemKo(t *testing.T) {
	kids := []scan.Item{{Text: "`a` 이면", No: 2}, {Text: "또는 `b` 이면", No: 3}}
	cases := []struct {
		in       string
		children []scan.Item
		want     string
		code     string
	}{
		{" 다음 중 ", kids, "ast.Either", ""},
		{"다음이 아니면", kids, "ast.Not", ""},
		{"`쿠폰들` 중 `c` 가 다음인 것이 있으면", kids, "ast.Exists", ""},
		{"`쿠폰들` 중 `c` 가 다음인 것이 있으면", nil, "", diag.CodeNestedItemsNeeded},
		{"`a` 이면", nil, "ast.Compare", ""},
		{"`a` 이면", kids, "", diag.CodeNoNestedItems},
		{"다음 중 `a` 이면", nil, "", diag.CodeSyntax},
	}
	for _, c := range cases {
		got, err := condItemKo(c.in, c.children, 1, "t.md")
		if codeOfKo(err) != c.code || !strings.Contains(fmt.Sprintf("%T", got), c.want) {
			t.Errorf("condItemKo(%q) = %T, %v; want %s, code %q", c.in, got, err, c.want, c.code)
		}
	}
}
