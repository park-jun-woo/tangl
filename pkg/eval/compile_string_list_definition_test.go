//ff:func feature=tangl type=engine control=sequence
//ff:what TestCompileDocumentStringListSpec — a string-list definition named in a rule's with clause reaches the host rule as a Spec
package eval

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestCompileDocumentStringListSpec(t *testing.T) {
	doc := &ast.Document{
		Defs:  []ast.Definition{{Name: "domains", Kind: ast.StringListDef, Strings: []string{"a,b", "c"}}},
		Rules: []ast.InlineRule{{Name: "listed", Using: &ast.Ref{Alias: "x", Name: "Specs"}, With: []string{"domains"}}},
	}
	rules, err := CompileDoc(doc, hostResolver())
	if err != nil {
		t.Fatal(err)
	}
	if got, n := rules["listed"](toulmin.NewContext(), nil); got != 1 || n != 1 {
		t.Fatalf("the list Spec did not reach the rule: %v %v", got, n)
	}
}
