//ff:func feature=tangl type=analyzer control=sequence
//ff:what TestLoadFuncsTable — missing package, package without Funcs, unreadable Funcs, readable Funcs
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestLoadFuncsTable(t *testing.T) {
	doc := &ast.Document{
		Path: "testdata/funcsmod/policy.md",
		Sees: []ast.See{
			{Alias: "c", Package: "example.com/funcsmod/calls"},
			{Alias: "t", Package: "example.com/funcsmod/toulmin"},
			{Alias: "d", Package: "example.com/funcsmod/dynamic"},
			{Alias: "m", Package: "example.com/funcsmod/missing"},
		},
	}
	if got := loadFuncsTable(doc, "m"); got != nil {
		t.Errorf("missing: got %+v, want nil", got)
	}
	if got := loadFuncsTable(doc, "d"); got != nil {
		t.Errorf("dynamic: got %+v, want nil", got)
	}
	got := loadFuncsTable(doc, "t")
	if got == nil || got.Declared || got.ImportPath != "example.com/funcsmod/toulmin" || got.Entries != nil {
		t.Errorf("toulmin: got %+v", got)
	}
	got = loadFuncsTable(doc, "c")
	if got == nil || !got.Declared || got.ImportPath != "example.com/funcsmod/calls" || len(got.Entries) != 6 {
		t.Fatalf("calls: got %+v", got)
	}
	if e := got.Entries["Respond"]; e.Kind != funcKindDo || !e.UsageKnown || len(e.In) != 2 || len(e.Out) != 1 {
		t.Errorf("calls Respond: got %+v", e)
	}
}
