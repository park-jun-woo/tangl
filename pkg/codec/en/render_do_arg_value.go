//ff:func feature=tangl type=parser control=selection
//ff:what renderDoArgValue — render an argument value as ctx["key"]["sub"], "string", digits, {…} object, or […] array
package en

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderDoArgValue renders one do or rule argument value by kind: a json-like
// object (renderArgObject) or array (renderArgArray) from Items, a ctx
// reference (renderCtxRef), a "string" literal, or bare digits. Items on a
// scalar, a second-level key on a non-ctx value, a string holding '"', a number
// that is not plain decimal digits, and an unknown kind have no surface form
// and are errors. It inverts parser.parseDoArgValue.
func renderDoArgValue(a ast.DoArg) (string, error) {
	switch {
	case a.Kind == ast.ObjectArg && a.Value == "" && a.Sub == "":
		return renderArgObject(a.Items)
	case a.Kind == ast.ArrayArg && a.Value == "" && a.Sub == "":
		return renderArgArray(a.Items)
	case len(a.Items) > 0:
		return "", fmt.Errorf("en: do argument %q: items apply only to an object or array value", a.Name)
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
