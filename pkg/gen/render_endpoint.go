//ff:func feature=tangl type=codegen control=sequence
//ff:what renderEndpoint — writes one Provides entry as an exported do func
package gen

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// renderEndpoint writes one Provides entry as an exported do func
// func(ctx toulmin.Context, specs toulmin.Specs) error whose body runs the
// endpoint's is-required checks and do statements in written order
// (writeDoBody, memo as given), once keys owned by the endpoint name.
func renderEndpoint(w *strings.Builder, subject string, ep ast.Endpoint, memo bool) {
	fmt.Fprintf(w, "func %s(ctx toulmin.Context, specs toulmin.Specs) error {\n", goIdentExported(ep.Name))
	writeDoBody(w, subject, ep.Name, orderBodySteps(ep.Requires, ep.Execs), memo)
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
}
