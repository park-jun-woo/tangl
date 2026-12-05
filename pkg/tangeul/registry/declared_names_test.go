//ff:func feature=tangl type=util control=sequence
//ff:what TestDeclaredNames — definitions, rules and cases in section order with their kinds and lines
package registry

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestDeclaredNames(t *testing.T) {
	if got := declaredNames(&ast.Document{}); got != nil {
		t.Fatalf("empty document: %v", got)
	}
	d := &ast.Document{
		Cases: []ast.Case{{Name: "c", Line: 9}},
		Rules: []ast.InlineRule{{Name: "r", Line: 5}},
		Defs:  []ast.Definition{{Name: "d", Line: 2}},
	}
	want := []declaredName{{"definition", "d", 2}, {"rule", "r", 5}, {"case", "c", 9}}
	if got := declaredNames(d); !reflect.DeepEqual(got, want) {
		t.Fatalf("declaredNames = %v, want %v", got, want)
	}
}
