//ff:func feature=tangl type=util control=sequence
//ff:what TestRequireNamedItems — each required field with its line
package validate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestRequireNamedItems(t *testing.T) {
	got := requireNamedItems([]ast.Require{{Field: "amount", Line: 4}})
	if !reflect.DeepEqual(got, []namedItem{{"required field", "amount", ast.Span{Line: 4}}}) {
		t.Fatalf("got %v", got)
	}
}
