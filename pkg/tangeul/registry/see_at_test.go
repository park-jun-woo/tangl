//ff:func feature=tangl type=validator control=sequence
//ff:what TestSeeAt — seeAt is the See statement's span
package registry

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestSeeAt checks the span seeAt builds.
func TestSeeAt(t *testing.T) {
	if got := seeAt(ast.See{Line: 7, Col: 1, EndLine: 7, EndCol: 30}); got != (ast.Span{Line: 7, Col: 1, EndLine: 7, EndCol: 30}) {
		t.Errorf("seeAt = %+v", got)
	}
}
