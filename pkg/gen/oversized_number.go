//ff:func feature=tangl type=validator control=iteration dimension=1 pattern=recursive
//ff:what oversizedNumber — the first number literal in an argument value (nested values included) that does not fit int64
package gen

import (
	"strconv"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// oversizedNumber returns the first number literal of a's value — a itself, or
// any element/field of an object or array, depth first in source order — that
// int64 cannot hold, and false when every number fits. gen hands numbers to
// the host as int64(n) (argValueExpr), so such a literal could not compile.
func oversizedNumber(a ast.DoArg) (string, bool) {
	if a.Kind == ast.NumberArg {
		if _, err := strconv.ParseInt(a.Value, 10, 64); err != nil {
			return a.Value, true
		}
		return "", false
	}
	for _, it := range a.Items {
		if n, ok := oversizedNumber(it); ok {
			return n, true
		}
	}
	return "", false
}
