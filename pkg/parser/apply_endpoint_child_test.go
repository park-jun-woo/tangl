//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestApplyEndpointChild — required, run and check are appended; malformed and unrecognized children are errors
package parser

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestApplyEndpointChild(t *testing.T) {
	var ep ast.Endpoint
	for _, text := range []string{"`n` is required", "run `a`", "check `b`"} {
		if err := applyEndpointChild(&ep, item{Text: text, Line: 2}, "f.md"); err != nil {
			t.Fatalf("%q: unexpected error: %v", text, err)
		}
	}
	if len(ep.Requires) != 1 || len(ep.Runs) != 1 || len(ep.Checks) != 1 {
		t.Fatalf("unexpected %+v", ep)
	}
	for _, text := range []string{"`n` is required x", "run a", "do `f` when `a`"} {
		if err := applyEndpointChild(&ep, item{Text: text, Line: 3}, "f.md"); err == nil {
			t.Errorf("%q: expected an error", text)
		}
	}
}
