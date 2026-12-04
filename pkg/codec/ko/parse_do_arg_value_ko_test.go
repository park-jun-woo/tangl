//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoArgValueKo — the three value kinds and the unterminated-string and decimal errors
package ko

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestParseDoArgValueKo checks each value kind and the error paths not reached
// through parseDoArgKo's own test: an unterminated string and a decimal point.
func TestParseDoArgValueKo(t *testing.T) {
	if k, v, r, err := parseDoArgValueKo(" 7, b", 1, "t.md"); err != nil || k != ast.NumberArg || v != "7" || r != ", b" {
		t.Errorf("number = %v %q %q %v", k, v, r, err)
	}
	if k, v, _, err := parseDoArgValueKo("\"\"", 1, "t.md"); err != nil || k != ast.StringArg || v != "" {
		t.Errorf("empty string = %v %q %v", k, v, err)
	}
	if k, v, _, err := parseDoArgValueKo("맥락[\"k\"]", 1, "t.md"); err != nil || k != ast.CtxArg || v != "k" {
		t.Errorf("ctx = %v %q %v", k, v, err)
	}
	for _, in := range []string{"\"open", "3.14", "맥락[\"a\"][\"b\"]"} {
		if _, _, _, err := parseDoArgValueKo(in, 1, "t.md"); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
}
