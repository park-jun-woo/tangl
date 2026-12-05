//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestNeedsTangl — tests needsTangl for endpoint requires, provides/internal once dos, and the not-enough branches
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestNeedsTangl(t *testing.T) {
	once := []ast.Exec{{Kind: ast.DoExec}, {Kind: ast.DoExec, Once: true}}
	plain := []ast.Exec{{Kind: ast.DoExec}}
	tests := []struct {
		name string
		doc  *ast.Document
		want bool
	}{
		{"empty document", &ast.Document{}, false},
		{"endpoint with requires", &ast.Document{Provides: []ast.Endpoint{{Name: "a"}, {Name: "b", Requires: []ast.Require{{Field: "x"}}}}}, true},
		{"endpoint once do", &ast.Document{Provides: []ast.Endpoint{{Name: "a", Execs: once}}}, true},
		{"endpoint plain do", &ast.Document{Provides: []ast.Endpoint{{Name: "a", Execs: plain}}}, false},
		{"internal once do", &ast.Document{Internals: []ast.Internal{{Execs: plain}, {Execs: once}}}, true},
		{"internal plain do", &ast.Document{Internals: []ast.Internal{{Execs: plain}}}, false},
		{"case execs are not generated", &ast.Document{Cases: []ast.Case{{Execs: once}}}, false},
	}
	for _, tt := range tests {
		if got := needsTangl(tt.doc); got != tt.want {
			t.Errorf("%s: needsTangl() = %v, want %v", tt.name, got, tt.want)
		}
	}
}
