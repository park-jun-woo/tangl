//ff:func feature=tangl type=validator control=sequence
//ff:what constWithSpecRef — exception: a value definition with a `as`/`타입` Spec constructor produces a Spec
package validate

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

// constWithSpecRef is an exception of termSpecGraph: a value definition that
// names a Spec constructor (means 650 as `credit`.`Threshold`, or 타입 …)
// produces a Spec; without one it does not (the exception does not hold).
func constWithSpecRef(ctx toulmin.Context, _ toulmin.Specs) (float64, any) {
	v, _ := ctx.Get("fact")
	d := v.(ast.Definition)
	if d.Kind == ast.ConstDef && d.SpecRef != nil {
		return 1, nil
	}
	return -1, nil
}
