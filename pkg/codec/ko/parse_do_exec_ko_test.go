//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoExecKo — do statement success paths (한다/쓴다, 한 번만/한번만, 확신, inputs, output, particle spacing) and malformed bodies
package ko

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestParseDoExecKo drives parseDoExecKo (verb already stripped) over the do
// statement forms — with and without 한 번만 (spaced or attached), a 확신 gate,
// inputs closed by attached/spaced 로/으로, and an output with attached/spaced
// 해서/에 — and over every malformed body.
func TestParseDoExecKo(t *testing.T) {
	sum := &ast.Ref{Alias: "Math", Name: "Sum"}
	gate := &ast.Certainty{Op: "at least", Percent: 75}
	ok := []struct {
		body  string
		write bool
		want  ast.Exec
	}{
		{"`X` 면 `F`", false, ast.Exec{Func: &ast.Ref{Name: "F"}}},
		{"`X` 면 `F` 을", false, ast.Exec{Func: &ast.Ref{Name: "F"}}},
		{"`X` 확신 75% 이상이면 한 번만 `F`", false, ast.Exec{Func: &ast.Ref{Name: "F"}, Once: true, Certainty: gate}},
		{"`X` 면 한번만 `F`", false, ast.Exec{Func: &ast.Ref{Name: "F"}, Once: true}},
		{"`X` 면 \"user\" 로 `Mail`.`Send`", false, ast.Exec{Func: &ast.Ref{Alias: "Mail", Name: "Send"}, Args: []string{"user"}}},
		{"`X` 면 한 번만 \"list\",\"money\"로 `Math`.`Sum` 해서 \"total\" 에 ", true, ast.Exec{Func: sum, Once: true, Args: []string{"list", "money"}, Output: "total"}},
		{"`X` 면 \"금액\"으로`Math`.`Sum`해서\"total\"에", true, ast.Exec{Func: sum, Args: []string{"금액"}, Output: "total"}},
		{"`X` 면 `Time`.`Now` 해서 \"now\"에 ", true, ast.Exec{Func: &ast.Ref{Alias: "Time", Name: "Now"}, Output: "now"}},
	}
	for _, c := range ok {
		got, err := parseDoExecKo(c.body, c.write, 4, "t.md")
		if err != nil {
			t.Errorf("%q: %v", c.body, err)
			continue
		}
		c.want.Kind, c.want.Node, c.want.Line = ast.DoExec, "X", 4
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q = %+v, want %+v", c.body, got, c.want)
		}
	}
	bad := []struct {
		body  string
		write bool
	}{
		{"면 `F`", false},                // missing node
		{"`X` 면", false},                // missing function ref
		{"`X` 면 그리고 `F`", false},        // stray condition text
		{"`X` 확신 150% 이상이면 `F`", false}, // bad gate
		{"`X` 면 \"a\" `F`", false},      // inputs without 로
		{"`X` 면 한 번만", false},           // once without ref
		{"`X` 면 \"a\" 로", false},        // inputs without ref
		{"`X` 면 `F` `Z`", false},        // trailing text
		{"`X` 면 `F` 해서 \"k\" 에", false}, // output with 한다
		{"`X` 면 `F` 에", true},           // 쓴다 without 해서
		{"`X` 면 `F` 해서 \"k\"", true},    // 쓴다 without 에
		{"`X` 면 `F` 해서 k 에", true},      // unquoted output key
		{"`X` 면 `F` 한 번만", false},       // once after the ref
	}
	for _, c := range bad {
		if _, err := parseDoExecKo(c.body, c.write, 1, "t.md"); err == nil {
			t.Errorf("%q (write=%v): expected error", c.body, c.write)
		}
	}
}
