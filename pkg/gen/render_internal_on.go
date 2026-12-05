//ff:func feature=tangl type=codegen control=sequence
//ff:what renderInternalOn — writes an unexported do func handling an on-event trigger
package gen

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderInternalOn writes an unexported do func
// func(ctx toulmin.Context, specs toulmin.Specs) error for an "on <event>"
// trigger: one execution of its do statements in written order (writeDoBody,
// memo as given),
// once keys owned by the handler's function name. Wiring the handler to its
// actual event source is left as a TODO — tangl only declares the event name,
// not a transport.
func renderInternalOn(w *strings.Builder, subject string, in ast.Internal, idx int, memo bool) {
	fnName := internalFuncName("on", in.Event, idx)
	fmt.Fprintf(w, "// %s handles the %q event. TODO: wire this to the event source.\n", fnName, in.Event)
	fmt.Fprintf(w, "func %s(ctx toulmin.Context, specs toulmin.Specs) error {\n", fnName)
	writeDoBody(w, subject, fnName, orderBodySteps(nil, in.Execs), memo)
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
}
