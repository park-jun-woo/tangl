//ff:func feature=tangl type=util control=sequence
//ff:what TestDefNamedItems — term, SpecRef and fields
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestDefNamedItems(t *testing.T) {
	got := defNamedItems([]ast.Definition{{Name: "d", Line: 1, SpecRef: &ast.Ref{Alias: "m", Name: "F"}, Fields: []ast.Field{{Name: "x", Line: 2}}}})
	want := []namedItem{{"Definitions term", "d", 1}, {"spec reference alias", "m", 1}, {"spec reference", "F", 1}, {"field name", "x", 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
