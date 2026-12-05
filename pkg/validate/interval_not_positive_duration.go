//ff:func feature=tangl type=validator control=sequence
//ff:what intervalNotPositiveDuration — rule: an every interval that is not a positive duration is a violation
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// intervalNotPositiveDuration is the general rule of intervalGraph: an
// `every` interval must be a duration gen accepts (normalizeInterval) and
// strictly positive.
func intervalNotPositiveDuration(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
	v, _ := ctx.Get("fact")
	d, ok := normalizeInterval(v.(string))
	return !ok || d <= 0, nil
}
