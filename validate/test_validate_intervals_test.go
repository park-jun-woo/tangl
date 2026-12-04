//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestValidateIntervals — every intervals: garbage, negative and zero are errors, durations pass, 7:00 passes with a Lint warning
package validate

import (
	"strings"
	"testing"
)

// TestValidateIntervals pins B8: Validate rejects an `every` interval gen
// cannot schedule (`banana`, `30 bananas`, `-5s`, `0s`, a misspelled until
// swallowed into the interval) and accepts gen's duration forms; a time of
// day passes Validate but draws the Lint warning.
func TestValidateIntervals(t *testing.T) {
	cases := []struct{ iv, want string }{
		{"30s", ""},
		{"1hour", ""},
		{"2hours", ""},
		{"1h30m", ""},
		{"500ms", ""},
		{"7:00", ""},
		{"23:59", ""},
		{"banana", "every interval \"banana\" is neither a duration (e.g. 30s, 1hour) nor a time of day (e.g. 7:00)"},
		{"30 bananas", "every interval \"30 bananas\" is neither"},
		{"30s untill `c`", "every interval \"30s untill `c`\" is neither"},
		{"24:00", "every interval \"24:00\" is neither"},
		{"-5s", "every interval \"-5s\" must be positive"},
		{"0s", "every interval \"0s\" must be positive"},
	}
	for _, tc := range cases {
		src := "## tangl:Subject\n- this document is `t`\n\n## tangl:See\n- see `m` from `x/m`\n\n## tangl:Cases\n- in case of `c`\n" +
			"  - `a` is a general rule using `m`.`isA`\n  - do `m`.`act` once when `a`\n\n## tangl:Internal\n- every " + tc.iv + "\n  - run `c`\n"
		err := validateSource(t, src)
		if (tc.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), "iv.md:13: tangl:Internal: "+tc.want)) {
			t.Errorf("every %s: Validate = %v, want %q", tc.iv, err, tc.want)
		}
	}
}
