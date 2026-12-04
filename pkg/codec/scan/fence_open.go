//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what fenceOpen — return the fence run (``` or ~~~, 3+) opening a code block, or ""
package scan

// fenceOpen returns the run of backticks or tildes (three or more) that opens a
// fenced code block at the start of the trimmed line t, or "" when t does not
// open a fence. The returned run is the minimum closing fence.
func fenceOpen(t string) string {
	if len(t) < 3 || (t[0] != '`' && t[0] != '~') {
		return ""
	}
	n := 0
	for n < len(t) && t[n] == t[0] {
		n++
	}
	if n < 3 {
		return ""
	}
	return t[:n]
}
