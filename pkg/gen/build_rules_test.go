//ff:func feature=tangl type=codegen control=sequence
//ff:what TestBuildRules — tests buildRules for empty, success, and error-propagation branches
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestBuildRules(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		var w strings.Builder
		if err := buildRules(&w, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if w.String() != "" {
			t.Errorf("expected no output, got %q", w.String())
		}
	})

	t.Run("success", func(t *testing.T) {
		rules := []ast.InlineRule{
			{Name: "my rule", Cond: ast.Compare{Field: "x", Op: "equals", Value: "1"}},
		}
		var w strings.Builder
		if err := buildRules(&w, rules); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(w.String(), "func myRule") {
			t.Errorf("expected rule function rendered, got:\n%s", w.String())
		}
	})

	t.Run("rule argument gen cannot register, also on a using entry", func(t *testing.T) {
		rules := []ast.InlineRule{{Name: "host", Using: &ast.Ref{Alias: "a", Name: "F"}, Line: 2,
			Args: []ast.DoArg{{Name: "n", Kind: ast.NumberArg, Value: "99999999999999999999"}}}}
		var w strings.Builder
		err := buildRules(&w, rules)
		if err == nil || err.Error() != `gen: rule "host" line 2: rule argument "n": number 99999999999999999999 does not fit int64` {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("error propagates", func(t *testing.T) {
		rules := []ast.InlineRule{
			{Name: "bad rule", Cond: nil},
		}
		var w strings.Builder
		if err := buildRules(&w, rules); err == nil {
			t.Fatal("expected error for unsupported expression node")
		}
	})
}
