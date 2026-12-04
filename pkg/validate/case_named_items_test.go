//ff:func feature=tangl type=util control=sequence
//ff:what TestCaseNamedItems — case, requires, nodes with refs / with / grounds, exec function refs
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCaseNamedItems(t *testing.T) {
	c := ast.Case{
		Name: "c", Line: 1,
		Requires: []ast.Require{{Field: "f", Line: 2}},
		Nodes:    []ast.Node{{Name: "n", Line: 3, Using: &ast.Ref{Name: "u"}, Checking: &ast.Ref{Name: "k"}, With: []string{"w"}, Grounds: []string{"g"}}},
		Execs:    []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "act"}, Line: 4}, {Kind: ast.RunExec, Case: "d", Line: 5}},
	}
	want := []namedItem{{"case name", "c", 1}, {"required field", "f", 2}, {"node name", "n", 3}, {"function reference", "u", 3},
		{"checking reference", "k", 3}, {"with term", "w", 3}, {"grounds name", "g", 3}, {"function reference", "act", 4}}
	if got := caseNamedItems(c); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
