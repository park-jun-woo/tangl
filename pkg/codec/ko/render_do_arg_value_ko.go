//ff:func feature=tangl type=parser control=selection
//ff:what renderDoArgValueKo — render a do argument value as 맥락["키"]["키"], "문자열", or digits
package ko

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoArgValueKo renders one do argument value by kind: a ctx reference
// (renderCtxRefKo), a "string" literal, or bare digits. A string holding '"', a
// number that is not plain decimal digits, a second-level key on a non-ctx
// value, and an unknown kind have no surface form and are errors. It inverts
// parseDoArgValueKo.
func renderDoArgValueKo(a ast.DoArg) (string, error) {
	switch {
	case a.Kind == ast.CtxArg:
		return renderCtxRefKo(a.Value, a.Sub)
	case a.Sub != "":
		return "", fmt.Errorf("ko: do argument %q: a second-level key applies only to a ctx reference", a.Name)
	case a.Kind == ast.StringArg && !strings.Contains(a.Value, "\""):
		return "\"" + a.Value + "\"", nil
	case a.Kind == ast.NumberArg && a.Value != "" && strings.Trim(a.Value, "0123456789") == "":
		return a.Value, nil
	default:
		return "", fmt.Errorf("ko: do argument %q has no surface form for %s value %q", a.Name, a.Kind, a.Value)
	}
}
