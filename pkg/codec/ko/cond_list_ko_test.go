//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestCondListKo — a sibling list chains by 그리고/또는, skips struck items, and rejects a misplaced prefix, a bad item, or no item
package ko

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestCondListKo(t *testing.T) {
	cases := []struct {
		name  string
		items []scan.Item
		want  string
		code  string
	}{
		{"chain", []scan.Item{{Text: "`a` 이면", No: 2}, {Text: "지움", Struck: true}, {Text: "그리고 `b` 이면", No: 3}}, "ast.Logic", ""},
		{"one", []scan.Item{{Text: "`a` 이면", No: 2}}, "ast.Compare", ""},
		{"first prefixed", []scan.Item{{Text: "그리고 `a` 이면", No: 2}}, "<nil>", diag.CodeSyntax},
		{"later bare", []scan.Item{{Text: "`a` 이면", No: 2}, {Text: "`b` 이면", No: 3}}, "<nil>", diag.CodeSyntax},
		{"bad item", []scan.Item{{Text: "`a` 는", No: 2}}, "<nil>", diag.CodeSyntax},
		{"empty", []scan.Item{{Text: "지움", Struck: true}}, "<nil>", diag.CodeNestedItemsNeeded},
	}
	for _, c := range cases {
		got, err := condListKo(c.items, 1, "t.md")
		if codeOfKo(err) != c.code || fmt.Sprintf("%T", got) != c.want {
			t.Errorf("%s: condListKo = %T, %v; want %s, code %q", c.name, got, err, c.want, c.code)
		}
	}
}
