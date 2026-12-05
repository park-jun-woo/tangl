//ff:func feature=tangl type=analyzer control=sequence
//ff:what TestExecEntries — one entry per do statement in source order; other kinds skipped; empty gives a non-nil slice
package effects

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestExecEntries(t *testing.T) {
	if got := execEntries("o", nil); got == nil || len(got) != 0 {
		t.Fatalf("execEntries(nil) = %#v, want empty non-nil slice", got)
	}
	got := execEntries("o", []ast.Exec{
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "b"}, Node: "y", Unless: true},
		{Kind: ast.RunExec, Case: "y"},
		{Kind: ast.DoExec, Func: &ast.Ref{Name: "a"}, Once: true},
	})
	want := []Entry{
		{Owner: "o", Func: ast.Ref{Name: "b"}, Case: "y", Unless: true},
		{Owner: "o", Func: ast.Ref{Name: "a"}, Once: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("execEntries = %+v, want %+v", got, want)
	}
}
