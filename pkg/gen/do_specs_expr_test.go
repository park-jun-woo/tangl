//ff:func feature=tangl type=codegen control=sequence
//ff:what TestDoSpecsExpr — nil without arguments/output; InSpec per argument then OutSpec otherwise
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestDoSpecsExpr checks the nil form, an arguments-only form and the full
// form with a two-step output path.
func TestDoSpecsExpr(t *testing.T) {
	if got := doSpecsExpr(ast.Exec{}); got != "nil" {
		t.Errorf("empty = %s", got)
	}
	args := ast.Exec{Args: []ast.DoArg{{Name: "code", Kind: ast.NumberArg, Value: "403"}}}
	if got, want := doSpecsExpr(args), `toulmin.Specs{toulmin.InSpec{Name: "code", Value: int64(403)}}`; got != want {
		t.Errorf("args = %s, want %s", got, want)
	}
	full := ast.Exec{
		Args:   []ast.DoArg{{Name: "session-id", Kind: ast.CtxArg, Value: "me", Sub: "sid"}},
		Output: &ast.DoOutput{Key: "user", Sub: "token", Name: "token-hash"},
	}
	want := `toulmin.Specs{toulmin.InSpec{Name: "session-id", Path: []string{"me", "sid"}}, toulmin.OutSpec{Name: "token-hash", Path: []string{"user", "token"}}}`
	if got := doSpecsExpr(full); got != want {
		t.Errorf("full = %s, want %s", got, want)
	}
	if got, want := doSpecsExpr(ast.Exec{Output: &ast.DoOutput{Key: "total", Name: "total"}}), `toulmin.Specs{toulmin.OutSpec{Name: "total", Path: []string{"total"}}}`; got != want {
		t.Errorf("output only = %s, want %s", got, want)
	}
}
