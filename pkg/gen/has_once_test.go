//ff:func feature=tangl type=codegen control=sequence
//ff:what TestHasOnce — reports a once do among execs
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestHasOnce(t *testing.T) {
	if hasOnce(nil) || hasOnce([]ast.Exec{{Kind: ast.DoExec}}) {
		t.Error("no once do reported as once")
	}
	if !hasOnce([]ast.Exec{{Kind: ast.DoExec}, {Kind: ast.DoExec, Once: true}}) {
		t.Error("once do not reported")
	}
}
