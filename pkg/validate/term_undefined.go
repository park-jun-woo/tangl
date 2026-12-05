//ff:func feature=tangl type=validator control=sequence
//ff:what termUndefined — rule: a with term that tangl:Definitions does not define is a violation
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// termUndefined is the general rule of undefinedTermGraph: a with term must
// be defined in tangl:Definitions.
func termUndefined(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
	v, _ := ctx.Get("fact")
	return !v.(termFact).Defined, nil
}
