//ff:func feature=tangl type=validator control=sequence
//ff:what errAt — build a coded "path:line: message" validation diagnostic
package validate

import "github.com/park-jun-woo/tangl/pkg/diag"

// errAt returns a validation violation as an error-severity diag.Diagnostic
// with code (a diag.Code* TGV constant), rendered "path:line: message".
func errAt(path string, line int, code, format string, args ...any) error {
	return diag.Errorf(code, path, line, format, args...)
}
