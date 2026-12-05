//ff:func feature=tangl type=util control=sequence
//ff:what TestPackageCases — the case names of every document of a package as one set
package registry

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestPackageCases(t *testing.T) {
	p := &tanglPackage{Docs: []*packageDoc{
		{AST: &ast.Document{Cases: []ast.Case{{Name: "x"}, {Name: "y"}}}},
		{AST: &ast.Document{}},
		{AST: &ast.Document{Cases: []ast.Case{{Name: "z"}}}},
	}}
	want := map[string]bool{"x": true, "y": true, "z": true}
	if got := packageCases(p); !reflect.DeepEqual(got, want) {
		t.Fatalf("packageCases = %v, want %v", got, want)
	}
}
