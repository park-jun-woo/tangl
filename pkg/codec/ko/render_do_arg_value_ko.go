//ff:func feature=tangl type=parser control=selection
//ff:what renderDoArgValueKo — render an argument value as 맥락["키"]["키"], "문자열", digits, {이름: 값, …} or [값, …]
package ko

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoArgValueKo renders one do or rule argument value by kind: a ctx
// reference (renderCtxRefKo), a "string" literal, bare digits, an object
// (renderDoArgsKo) or an array (renderArgArrayKo). A string holding '"', a
// number that is not plain decimal digits, a second-level key on a non-ctx
// value, an object/array carrying a scalar Value, and an unknown kind have no
// surface form and are errors. It inverts parseDoArgValueKo.
func renderDoArgValueKo(a ast.DoArg) (string, error) {
	switch {
	case a.Kind == ast.CtxArg:
		return renderCtxRefKo(a.Value, a.Sub)
	case a.Sub != "":
		return "", fmt.Errorf("ko: argument %q: a second-level key applies only to a ctx reference", a.Name)
	case a.Kind == ast.ObjectArg && a.Value == "":
		return renderDoArgsKo(a.Items)
	case a.Kind == ast.ArrayArg && a.Value == "":
		return renderArgArrayKo(a.Items)
	case a.Kind == ast.StringArg && !strings.Contains(a.Value, "\""):
		return "\"" + a.Value + "\"", nil
	case a.Kind == ast.NumberArg && a.Value != "" && strings.Trim(a.Value, "0123456789") == "":
		return a.Value, nil
	default:
		return "", fmt.Errorf("ko: argument %q has no surface form for %s value %q", a.Name, a.Kind, a.Value)
	}
}
