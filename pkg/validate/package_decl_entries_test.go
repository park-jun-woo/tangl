//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestPackageDeclEntries — expression rules, definitions, cases, endpoints and internals in that order; no reserved or import entry
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestPackageDeclEntries(t *testing.T) {
	doc := &ast.Document{
		Subject:   "shop",
		Sees:      []ast.See{{Alias: "bank", Package: "x/bank", Line: 1}},
		Rules:     []ast.InlineRule{{Name: "big", Cond: ast.Compare{Field: "x", Op: "is empty"}, Line: 2}},
		Defs:      []ast.Definition{{Name: "limit", Kind: ast.ConstDef, Line: 3}},
		Cases:     []ast.Case{{Name: "c", Line: 4}},
		Provides:  []ast.Endpoint{{Name: "pay", Line: 5}},
		Internals: []ast.Internal{{Kind: ast.OnEvent, Event: "start", Line: 6}},
	}
	var got []string
	for _, e := range packageDeclEntries(doc) {
		got = append(got, e.Ident)
	}
	want := []string{"big", "limit", "newCGraph", "cGraph", "CheckingC", "Pay", "onShopStart0"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
