//ff:func feature=tangl type=parser control=sequence
//ff:what errAtKo — build a "path:line: message" positioned error for KO parsers
package ko

import "fmt"

// errAtKo formats a KO parser error consistently as "path:line: message",
// mirroring parser.errAt so KO and EN diagnostics read the same. The result is
// a *posErrorKo so Encode can sort collected diagnostics by line.
func errAtKo(path string, line int, format string, args ...any) error {
	return &posErrorKo{Path: path, Line: line, Msg: fmt.Sprintf(format, args...)}
}
