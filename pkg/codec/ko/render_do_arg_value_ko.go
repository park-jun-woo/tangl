//ff:func feature=tangl type=parser control=selection
//ff:what renderDoArgValueKo — render a do argument value as 맥락["키"], "문자열", or digits
package ko

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoArgValueKo renders one do argument value by kind: a ctx reference
// 맥락["key"], a "string" literal, or bare digits. A key or string holding '"', a
// number that is not plain decimal digits, and an unknown kind have no surface
// form and are errors. It inverts parseDoArgValueKo.
func renderDoArgValueKo(a ast.DoArg) (string, error) {
	switch {
	case (a.Kind == ast.CtxArg || a.Kind == ast.StringArg) && strings.Contains(a.Value, "\""):
		return "", fmt.Errorf("ko: do argument %q value %q contains a double quote, which has no surface form", a.Name, a.Value)
	case a.Kind == ast.CtxArg:
		return "맥락[\"" + a.Value + "\"]", nil
	case a.Kind == ast.StringArg:
		return "\"" + a.Value + "\"", nil
	case a.Kind == ast.NumberArg && a.Value != "" && strings.Trim(a.Value, "0123456789") == "":
		return a.Value, nil
	default:
		return "", fmt.Errorf("ko: do argument %q has no surface form for %s value %q", a.Name, a.Kind, a.Value)
	}
}
