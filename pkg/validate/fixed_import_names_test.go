//ff:func feature=tangl type=validator control=sequence
//ff:what TestFixedImportNames — fixedImportNames adds time for every triggers and the expression-rule imports for a Cond rule
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestFixedImportNames checks the always-present names and both gated groups.
func TestFixedImportNames(t *testing.T) {
	if got, want := fixedImportNames(&ast.Document{Internals: []ast.Internal{{Kind: ast.OnEvent}}}), []string{"tangl", "toulmin"}; !reflect.DeepEqual(got, want) {
		t.Errorf("plain = %v, want %v", got, want)
	}
	doc := &ast.Document{
		Internals: []ast.Internal{{Kind: ast.EveryTick}, {Kind: ast.OnEvent}},
		Rules:     []ast.InlineRule{{Name: "r"}, {Name: "x", Cond: ast.Compare{}}},
	}
	want := []string{"fmt", "reflect", "strconv", "strings", "tangl", "time", "toulmin"}
	if got := fixedImportNames(doc); !reflect.DeepEqual(got, want) {
		t.Errorf("gated = %v, want %v", got, want)
	}
}
