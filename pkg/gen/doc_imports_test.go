//ff:func feature=tangl type=codegen control=sequence
//ff:what TestDocImports — toulmin always; tangl, time and strconv by flag; used See aliases last; no helper import
package gen

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestDocImports(t *testing.T) {
	paths := func(specs []importSpec) []string {
		out := make([]string, len(specs))
		for i, s := range specs {
			out[i] = s.Path
		}
		return out
	}
	if got := paths(docImports(&genContext{Doc: &ast.Document{}, Flags: genFlags{NeedsCompareVal: true, NeedsWalk: true}})); !reflect.DeepEqual(got, []string{"github.com/park-jun-woo/toulmin/go/pkg/toulmin"}) {
		t.Errorf("helper flags only = %v", got)
	}
	doc := &ast.Document{
		Sees:     []ast.See{{Alias: "bank", Package: "shop/bank"}},
		Provides: []ast.Endpoint{{Name: "pay", Execs: []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "charge"}}}}},
	}
	got := paths(docImports(&genContext{Doc: doc, Flags: genFlags{NeedsTangl: true, NeedsTime: true, NeedsItoa: true}}))
	want := []string{"github.com/park-jun-woo/toulmin/go/pkg/toulmin", "github.com/park-jun-woo/tangl/pkg/tangl", "time", "strconv", "shop/bank"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("all = %v, want %v", got, want)
	}
}
