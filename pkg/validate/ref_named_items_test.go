//ff:func feature=tangl type=util control=sequence
//ff:what TestRefNamedItems — nothing for nil, name alone for a local ref, alias then name for a qualified one
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestRefNamedItems(t *testing.T) {
	if got := refNamedItems("f", nil, 1); got != nil {
		t.Fatalf("nil: %v", got)
	}
	if got := refNamedItems("f", &ast.Ref{Name: "n"}, 1); !reflect.DeepEqual(got, []namedItem{{"f", "n", 1}}) {
		t.Fatalf("local: %v", got)
	}
	if got := refNamedItems("f", &ast.Ref{Alias: "a", Name: "n"}, 1); !reflect.DeepEqual(got, []namedItem{{"f alias", "a", 1}, {"f", "n", 1}}) {
		t.Fatalf("qualified: %v", got)
	}
}
