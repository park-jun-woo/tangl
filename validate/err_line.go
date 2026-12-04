//ff:func feature=tangl type=util control=sequence
//ff:what errLine — the line number of a "path:line: message" violation, or 0 when it has none
package validate

import (
	"strconv"
	"strings"
)

// errLine extracts the line from a violation formatted by errAt as
// "path:line: message" for the given path. A violation that does not start
// with that prefix, or whose line is not a number, sorts as line 0.
func errLine(path string, err error) int {
	rest, ok := strings.CutPrefix(err.Error(), path+":")
	if !ok {
		return 0
	}
	num, _, _ := strings.Cut(rest, ":")
	n, convErr := strconv.Atoi(num)
	if convErr != nil {
		return 0
	}
	return n
}
