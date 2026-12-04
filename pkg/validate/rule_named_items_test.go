//ff:func feature=tangl type=util control=sequence
//ff:what TestRuleNamedItems — rule name, uses ref, with terms and grounds
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestRuleNamedItems(t *testing.T) {
	got := ruleNamedItems([]ast.InlineRule{{Name: "r", Line: 1, Using: &ast.Ref{Name: "f"}, With: []string{"w"}, Grounds: []string{"g"}}})
	want := []namedItem{{"Rules entry", "r", 1}, {"function reference", "f", 1}, {"with term", "w", 1}, {"grounds name", "g", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
