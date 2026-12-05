//ff:func feature=tangl type=validator control=sequence
//ff:what containerTooDeep — rule: an object or array deeper than an argument's own value (depth > 2) is a violation
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// containerTooDeep is the general rule of nestingGraph: an object or array
// value is allowed only as an argument's own value (depth 2).
func containerTooDeep(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
	v, _ := ctx.Get("fact")
	return v.(nestingFact).Depth > 2, nil
}
