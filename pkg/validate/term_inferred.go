//ff:func feature=tangl type=validator control=sequence
//ff:what termInferred — exception: a term inferred from a spec operand need not be defined (the host supplies it)
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// termInferred is the exception of undefinedTermGraph: a term only inferred
// from a rule expression's `spec`/`기준` operand, never written in a with
// clause, may be left undefined — the host supplies that Spec at evaluation.
func termInferred(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
	v, _ := ctx.Get("fact")
	return !v.(termFact).Explicit, nil
}
