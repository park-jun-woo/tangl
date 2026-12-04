//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoExecArgs — do edges with once/with/into, and the misplaced-clause and malformed-clause errors
package parser

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestParseDoExecArgs checks the EN do edge's with/into clauses after the
// optional once, with and without a certainty clause, and rejects a leading
// once, once after with/into, into before with, the retired from clause, the KO
// spelling 맥락[...], a quoted output key without ctx[...], an output without
// "as <name>", and a three-level ctx path for an argument or the output; a
// two-level path is accepted for both.
func TestParseDoExecArgs(t *testing.T) {
	sum := &ast.Ref{Alias: "math", Name: "Sum"}
	args := []ast.DoArg{{Name: "list", Kind: ast.CtxArg, Value: "list"}, {Name: "key", Kind: ast.StringArg, Value: "money"}}
	ok := []struct {
		in   string
		want ast.Exec
	}{
		{"`math`.`Sum` with {list: ctx[\"list\"], key: \"money\"} into ctx[\"total\"] as total when `X`",
			ast.Exec{Func: sum, Args: args, Output: &ast.DoOutput{Key: "total", Name: "total"}}},
		{"`math`.`Sum` once with {list:ctx[\"list\"],key:\"money\"} when `X` if at least 75% certain",
			ast.Exec{Func: sum, Once: true, Args: args, Certainty: &ast.Certainty{Op: "at least", Percent: 75}}},
		{"`math`.`Sum` into ctx[\"now\"] as now when `X`", ast.Exec{Func: sum, Output: &ast.DoOutput{Key: "now", Name: "now"}}},
		{"`math`.`Sum` with {id: ctx[\"user\"][\"id\"]} into ctx[\"user\"][\"token\"] as token when `X`",
			ast.Exec{Func: sum, Args: []ast.DoArg{{Name: "id", Kind: ast.CtxArg, Value: "user", Sub: "id"}}, Output: &ast.DoOutput{Key: "user", Sub: "token", Name: "token"}}},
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
		"`F` with {a: 1} once when `X`",
		"`F` into ctx[\"k\"] with {a: 1} when `X`",
		"`F` from \"a\" when `X`",
		"`F` with {a: 맥락[\"a\"]} when `X`",
		"`F` into \"k\" when `X`",
		"`F` into ctx[\"a\"][\"b\"][\"c\"] as a when `X`",
		"`F` with {a: ctx[\"a\"][\"b\"][\"c\"]} when `X`",
		"`F` into ctx[\"k\"] when `X`",
		"`F` with {a: 1} into when `X`",
	} {
		if _, matched, err := parseDoExec(in, 1, "t.md"); !matched || err == nil {
			t.Errorf("%q: expected matched error, got matched=%v err=%v", in, matched, err)
		}
	}
}
