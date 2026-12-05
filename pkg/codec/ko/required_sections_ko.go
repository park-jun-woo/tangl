//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what requiredSectionsKo — report a missing 주제/사안 section or a 사안 section without a case
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// requiredSectionsKo mirrors the EN checkRequiredSections: a missing 주제 or 사안
// section is reported at line 1, and a 사안 section without any '`X` 의 경우에'
// item at its header. It judges by section presence, not by parsed values, so a
// 주제 whose statement failed is never misreported as missing.
func requiredSectionsKo(a *ast.Document, secs []scan.Section, path string) error {
	headers := map[string]int{}
	for _, sec := range secs {
		headers[sec.Name] = sec.HeaderNo
	}
	if _, ok := headers["주제"]; !ok {
		return errAtKo(path, 1, diag.CodeRequiredSection, "tangl:주제 section is required")
	}
	casesLine, ok := headers["사안"]
	if !ok {
		return errAtKo(path, 1, diag.CodeRequiredSection, "tangl:사안 section is required")
	}
	if len(a.Cases) == 0 {
		return errAtKo(path, casesLine, diag.CodeRequiredSection, "tangl:사안 requires at least one '`이름` 의 경우에' item")
	}
	return nil
}
