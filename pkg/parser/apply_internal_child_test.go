//ff:func feature=tangl type=parser control=sequence
//ff:what TestApplyInternalChild — run and check are appended; malformed and unrecognized children are errors
package parser

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestApplyInternalChild(t *testing.T) {
	var in ast.Internal
	if err := applyInternalChild(&in, item{Text: "run `a`", Line: 2}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := applyInternalChild(&in, item{Text: "check `b`", Line: 3}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(in.Runs) != 1 || in.Runs[0] != "a" || len(in.Checks) != 1 || in.Checks[0] != "b" {
		t.Fatalf("unexpected %+v", in)
	}
	if err := applyInternalChild(&in, item{Text: "run a", Line: 4}, "f.md"); err == nil {
		t.Fatal("expected a malformed run error")
	}
	if err := applyInternalChild(&in, item{Text: "do `f` when `a`", Line: 5}, "f.md"); err == nil {
		t.Fatal("expected an unrecognized statement error")
	}
}
