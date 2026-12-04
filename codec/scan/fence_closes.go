//ff:func feature=tangl type=parser control=sequence
//ff:what fenceCloses — report whether trimmed line t closes the open fence run
package scan

import "strings"

// fenceCloses reports whether the trimmed line t closes a code block opened by
// fence: it starts with the fence run and holds only that fence character.
func fenceCloses(t, fence string) bool {
	return strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == ""
}
