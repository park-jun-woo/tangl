//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestLeafCondKo — a leaf term is a negated boolean, a host predicate, a comparison, or a bare boolean; anything else is an error
package ko

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestLeafCondKo(t *testing.T) {
	cases := []struct {
		in, want, code string
	}{
		{"`a` 의 `b` 가 아니고", "ast.Not", ""},
		{"`p`.`f` 가 참이면", "ast.Call", ""},
		{"`a` 가 1 이상이면", "ast.Compare", ""},
		{"`a` 의 `b` 이면", "ast.Compare", ""},
		{"`a` 는", "<nil>", diag.CodeSyntax},
		{"`a 이면", "<nil>", diag.CodeSyntax},
	}
	for _, c := range cases {
		got, err := leafCondKo(c.in, 1, "t.md")
		if fmt.Sprintf("%T", got) != c.want || codeOfKo(err) != c.code {
			t.Errorf("leafCondKo(%q) = %T, %v; want %s, code %q", c.in, got, err, c.want, c.code)
		}
	}
}
