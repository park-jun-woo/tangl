//ff:func feature=tangl type=validator control=sequence
//ff:what TestRuleIdentEntries — expression rules only; uses-rules and nameless rules skipped
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestRuleIdentEntries(t *testing.T) {
	doc := &ast.Document{Rules: []ast.InlineRule{{Name: "big amount", Line: 2}, {Name: "hosted", Using: &ast.Ref{Name: "f"}}, {Name: "中"}}}
	want := []goIdentEntry{{"bigAmount", `rule "big amount"`, 2}}
	if got := ruleIdentEntries(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}
