//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what stubSource — Go source of one stub host package declaring each used symbol with its kind's signature
package gen

import (
	"fmt"
	"sort"
	"strings"
)

// stubSource renders a stub package named name that declares every symbol in
// syms with the signature its kind requires of generated code, plus a trivial
// toulmin.Spec implementation for Spec constructors.
func stubSource(name string, syms map[string]string) string {
	sig := map[string]string{
		"rule":   "func %s(ctx toulmin.Context, specs toulmin.Specs) (bool, any) { return false, nil }\n",
		"holds":  "func %s(ctx toulmin.Context, specs toulmin.Specs) (bool, any) { return false, nil }\n",
		"result": "func %s(ctx toulmin.Context, specs toulmin.Specs) (any, error) { return nil, nil }\n",
		"do":     "func %s(ctx toulmin.Context, specs toulmin.Specs) error { return nil }\n",
		"spec":   "func %s(v any) toulmin.Spec { return stubSpec{} }\n",
	}
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\nimport %q\n\n", name, "github.com/park-jun-woo/toulmin/go/pkg/toulmin")
	b.WriteString("type stubSpec struct{}\n\nfunc (stubSpec) SpecName() string { return \"stub\" }\nfunc (stubSpec) Validate() error { return nil }\n\n")
	names := make([]string, 0, len(syms))
	for n := range syms {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, sig[syms[n]], n)
	}
	return b.String()
}
