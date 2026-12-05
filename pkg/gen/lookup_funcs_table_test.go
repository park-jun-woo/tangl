//ff:func feature=tangl type=analyzer control=sequence
//ff:what TestLookupFuncsTable — cached tables (nil included) are reused, a miss loads and caches
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestLookupFuncsTable(t *testing.T) {
	doc := &ast.Document{
		Path: "testdata/funcsmod/policy.md",
		Sees: []ast.See{{Alias: "t", Package: "example.com/funcsmod/toulmin"}},
	}
	sentinel := &funcsTable{ImportPath: "cached"}
	cache := map[string]*funcsTable{"x": sentinel, "n": nil}
	if got := lookupFuncsTable(doc, "x", cache); got != sentinel {
		t.Errorf("cached: got %+v", got)
	}
	if got := lookupFuncsTable(doc, "n", cache); got != nil {
		t.Errorf("cached nil: got %+v", got)
	}
	got := lookupFuncsTable(doc, "t", cache)
	if got == nil || got.ImportPath != "example.com/funcsmod/toulmin" || cache["t"] != got {
		t.Errorf("miss: got %+v, cache %+v", got, cache["t"])
	}
	if again := lookupFuncsTable(doc, "t", cache); again != got {
		t.Errorf("second lookup: got %p, want %p", again, got)
	}
}
