//ff:func feature=tangl type=validator control=sequence
//ff:what arrayElementObject — exception: an object that is an element of a depth-2 array may stand at depth 3
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// arrayElementObject is the exception of nestingGraph: an object that is an
// element of an argument's array (depth 3, parent array) is allowed. It
// covers that object alone — anything nested inside it is depth 4, which the
// exception does not reach (the exception's exception).
func arrayElementObject(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
	v, _ := ctx.Get("fact")
	f := v.(nestingFact)
	return f.Depth == 3 && f.Parent == ast.ArrayArg && f.Kind == ast.ObjectArg, nil
}
