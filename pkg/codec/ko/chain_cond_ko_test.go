//ff:func feature=tangl type=parser control=sequence
//ff:what TestChainCondKo — the first term seeds the expression; a later one chains with its operator
package ko

import (
	"fmt"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestChainCondKo(t *testing.T) {
	a := ast.Call{Fn: ast.Ref{Name: "a"}}
	b := ast.Call{Fn: ast.Ref{Name: "b"}}
	if got := fmt.Sprintf("%#v", chainCondKo(nil, "and", a)); got != fmt.Sprintf("%#v", a) {
		t.Errorf("chainCondKo(nil, and, a) = %s, want a", got)
	}
	want := fmt.Sprintf("%#v", ast.Logic{Op: "or", Terms: []ast.Expr{a, b}})
	if got := fmt.Sprintf("%#v", chainCondKo(a, "or", b)); got != want {
		t.Errorf("chainCondKo(a, or, b) = %s, want %s", got, want)
	}
}
