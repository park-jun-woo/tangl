//ff:func feature=tangl type=parser control=selection
//ff:what renderDoArgValue — render a do argument value as ctx["key"]["sub"], "string", or digits
package en

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoArgValue renders one do argument value by kind: a ctx reference
// (renderCtxRef), a "string" literal, or bare digits. A string holding '"', a
// number that is not plain decimal digits, a second-level key on a non-ctx
// value, and an unknown kind have no surface form and are errors. It inverts
// parser.parseDoArgValue.
func renderDoArgValue(a ast.DoArg) (string, error) {
	switch {
	case a.Kind == ast.CtxArg:
		return renderCtxRef(a.Value, a.Sub)
	case a.Sub != "":
		return "", fmt.Errorf("en: do argument %q: a second-level key applies only to a ctx reference", a.Name)
	case a.Kind == ast.StringArg && !strings.Contains(a.Value, "\""):
		return "\"" + a.Value + "\"", nil
	case a.Kind == ast.NumberArg && a.Value != "" && strings.Trim(a.Value, "0123456789") == "":
		return a.Value, nil
	default:
		return "", fmt.Errorf("en: do argument %q has no surface form for %s value %q", a.Name, a.Kind, a.Value)
	}
}
