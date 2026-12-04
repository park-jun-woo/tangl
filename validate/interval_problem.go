//ff:func feature=tangl type=util control=selection
//ff:what intervalProblem — why an every interval cannot be scheduled, or ""
package validate

// intervalProblem returns why s is not a valid `every` interval, or "": a
// time of day (`7:00`) is valid; otherwise s must be a duration gen accepts
// (time.ParseDuration extended with hour(s)/minute(s)/second(s): `30s`,
// `1hour`, `1h30m`) and strictly positive.
func intervalProblem(s string) string {
	if isClockTime(s) {
		return ""
	}
	d, ok := normalizeInterval(s)
	switch {
	case !ok:
		return "is neither a duration (e.g. 30s, 1hour) nor a time of day (e.g. 7:00)"
	case d <= 0:
		return "must be positive"
	default:
		return ""
	}
}
