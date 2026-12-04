//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderDoArgsKo — empty without arguments, 받침-selected 을/를 and 로/으로, comma-joined names, and parse inversion
package ko

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestRenderDoArgsKo checks that a do edge with no arguments renders nothing, that
// 을/를 follows the function name's 받침 and 로/으로 the last argument's (ㄹ takes 로),
// and that every rendering parses back to the same argument list.
func TestRenderDoArgsKo(t *testing.T) {
	cases := []struct {
		fn   string
		args []string
		want string
	}{
		{"Sum", nil, ""},
		{"Sum", []string{"list", "money"}, " 를 `list`, `money` 로"},
		{"합계", []string{"목록", "금액"}, " 를 `목록`, `금액` 으로"},
		{"총액", []string{"물"}, " 을 `물` 로"},
	}
	for _, c := range cases {
		e := ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Name: c.fn}, Args: c.args}
		got := renderDoArgsKo(e)
		if got != c.want {
			t.Errorf("renderDoArgsKo(%s %v) = %q, want %q", c.fn, c.args, got, c.want)
		}
		back, err := parseDoArgsKo(got, 1, "t.md")
		if err != nil || !reflect.DeepEqual(back, c.args) {
			t.Errorf("parseDoArgsKo(%q) = %#v, %v; want %#v", got, back, err, c.args)
		}
	}
}
