//ff:func feature=tangl type=util control=sequence
//ff:what TestCaseNames — case names in declaration order
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCaseNames(t *testing.T) {
	doc := &ast.Document{Cases: []ast.Case{{Name: "z"}, {Name: "a"}}}
	if got := caseNames(doc); !reflect.DeepEqual(got, []string{"z", "a"}) {
		t.Fatalf("got %v", got)
	}
}
