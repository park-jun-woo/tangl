//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what requiredSectionsKo — report a missing or empty required 주제/사안 section
package ko

import (
	"errors"

	"github.com/park-jun-woo/tangl/ast"
	"github.com/park-jun-woo/tangl/codec/scan"
)

// requiredSectionsKo reports the required 주제 and 사안 sections when the parse
// left them empty, at line 1 like the EN parser — but only when no such header
// exists, or when the header exists yet holds no statement line at all: a
// header whose statements failed to parse already has its own diagnostics.
func requiredSectionsKo(a *ast.Document, secs []scan.Section, path string) error {
	present := map[string]bool{}
	for _, sec := range secs {
		items, _ := scan.ScanItems(sec.Lines)
		present[sec.Name] = present[sec.Name] || len(items) > 0
	}
	var errs []error
	if a.Subject == "" && !present["주제"] {
		errs = append(errs, errAtKo(path, 1, "tangl:주제 section is required"))
	}
	if len(a.Cases) == 0 && !present["사안"] {
		errs = append(errs, errAtKo(path, 1, "tangl:사안 section is required"))
	}
	return errors.Join(errs...)
}
