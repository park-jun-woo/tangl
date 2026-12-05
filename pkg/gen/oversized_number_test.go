//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestOversizedNumber — fitting numbers, non-numbers and nested values pass; the first oversized number (nested too) is returned
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestOversizedNumber(t *testing.T) {
	big := ast.DoArg{Kind: ast.NumberArg, Value: "9223372036854775808"}
	cases := []struct {
		a    ast.DoArg
		want string
		bad  bool
	}{
		{ast.DoArg{Kind: ast.NumberArg, Value: "9223372036854775807"}, "", false},
		{ast.DoArg{Kind: ast.StringArg, Value: "99999999999999999999"}, "", false},
		{big, big.Value, true},
		{ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Kind: ast.NumberArg, Value: "1"}, {Kind: ast.CtxArg, Value: "k"}}}, "", false},
		{ast.DoArg{Kind: ast.ObjectArg, Items: []ast.DoArg{{Kind: ast.ArrayArg, Items: []ast.DoArg{{Kind: ast.NumberArg, Value: "1"}, big}}}}, big.Value, true},
	}
	for _, c := range cases {
		got, bad := oversizedNumber(c.a)
		if got != c.want || bad != c.bad {
			t.Errorf("oversizedNumber(%+v) = %q, %v; want %q, %v", c.a, got, bad, c.want, c.bad)
		}
	}
}
