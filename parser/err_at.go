//ff:func feature=tangl type=parser control=sequence
//ff:what errAt — build a "path:line: message" formatted error
package parser

import "fmt"

// errAt formats an error consistently as "path:line: message". The result is
// a *lineError so collected errors can be sorted by line.
func errAt(path string, line int, format string, args ...any) error {
	return &lineError{Path: path, Line: line, Msg: fmt.Sprintf(format, args...)}
}
