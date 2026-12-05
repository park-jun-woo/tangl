//ff:func feature=tangl type=validator control=sequence
//ff:what intervalIsClockTime — exception: a time of day (7:00) is a valid every schedule
package validate

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// intervalIsClockTime is the exception of intervalGraph: a time of day
// (`7:00`) is valid TANGEUL. Its own exception — gen does not support it — is
// a warning, TGL-004 (clockScheduleWarnings), not part of this judgment.
func intervalIsClockTime(ctx toulmin.Context, _ toulmin.Specs) (bool, any) {
	v, _ := ctx.Get("fact")
	return isClockTime(v.(string)), nil
}
