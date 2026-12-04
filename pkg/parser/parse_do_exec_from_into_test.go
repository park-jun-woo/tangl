//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoExecFromInto — do edges with once/from/into, and the misplaced-once and malformed-clause errors
package parser

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestParseDoExecFromInto checks the do statement's from/into clauses after the
// optional once, with and without a certainty clause, and rejects a leading
// once, once after from/into, a from/into without a literal, and a dangling comma.
func TestParseDoExecFromInto(t *testing.T) {
	sum := &ast.Ref{Alias: "Math", Name: "Sum"}
	ok := []struct {
		in   string
		want ast.Exec
	}{
		{"`Math`.`Sum` once from \"list\", \"money\" into \"total\" when `X`",
			ast.Exec{Func: sum, Once: true, Args: []string{"list", "money"}, Output: "total"}},
		{"`Math`.`Sum` from \"list\",\"money\" when `X`", ast.Exec{Func: sum, Args: []string{"list", "money"}}},
		{"`Math`.`Sum` into \"now\" when `X` if at least 75% certain",
			ast.Exec{Func: sum, Output: "now", Certainty: &ast.Certainty{Op: "at least", Percent: 75}}},
	}
	for _, c := range ok {
		got, matched, err := parseDoExec(c.in, 3, "t.md")
		if !matched || err != nil {
			t.Errorf("%q: matched=%v err=%v", c.in, matched, err)
			continue
		}
		c.want.Kind, c.want.Node, c.want.Line = ast.DoExec, "X", 3
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q = %+v, want %+v", c.in, got, c.want)
		}
	}
	for _, in := range []string{
		"once `F` when `X`",
		"`F` from \"a\" once when `X`",
		"`F` into \"k\" once when `X`",
		"`F` from when `X`",
		"`F` from \"a\", when `X`",
		"`F` into k when `X`",
		"`F` into \"k\" from \"a\" when `X`",
	} {
		if _, _, err := parseDoExec(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
