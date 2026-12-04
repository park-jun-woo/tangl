//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoArgValueKo — the value kinds (incl. a two-level 맥락 reference) and the string/decimal/depth errors
package ko

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestParseDoArgValueKo checks each value kind — a number, an empty string, a
// one- and a two-level ctx reference — and the error paths: an unterminated
// string, a decimal point, and a three-level path.
func TestParseDoArgValueKo(t *testing.T) {
	ok := []struct {
		in   string
		want ast.DoArg
		rest string
	}{
		{" 7, b", ast.DoArg{Kind: ast.NumberArg, Value: "7"}, ", b"},
		{"\"\"", ast.DoArg{Kind: ast.StringArg, Value: ""}, ""},
		{"맥락[\"k\"]}", ast.DoArg{Kind: ast.CtxArg, Value: "k"}, "}"},
		{"맥락[\"user\"][\"id\"]}", ast.DoArg{Kind: ast.CtxArg, Value: "user", Sub: "id"}, "}"},
	}
	for _, c := range ok {
		got, rest, err := parseDoArgValueKo(c.in, 1, "t.md")
		if err != nil || got != c.want || rest != c.rest {
			t.Errorf("%q = %+v, %q, %v", c.in, got, rest, err)
		}
	}
	for _, in := range []string{"\"open", "3.14", "맥락[\"a\"][\"b\"][\"c\"]"} {
		if _, _, err := parseDoArgValueKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
