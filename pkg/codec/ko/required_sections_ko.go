//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what requiredSectionsKo — report a missing 주제, a document with none of 사안/업무/내부, or a 사안 section without a case
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// requiredSectionsKo mirrors the EN checkRequiredSections: a missing 주제
// section and a document with none of 사안, 업무, 내부 are reported at line 1,
// and a present 사안 section without any '`X` 의 경우에' item at its header.
// 사안 itself is optional. It judges by section presence, not by parsed values,
// so a 주제 whose statement failed is never misreported as missing.
func requiredSectionsKo(a *ast.Document, secs []scan.Section, path string) error {
	headers := map[string]int{}
	for _, sec := range secs {
		headers[sec.Name] = sec.HeaderNo
	}
	if _, ok := headers["주제"]; !ok {
		return errAtKo(path, 1, diag.CodeRequiredSection, "tangl:주제 section is required")
	}
	casesLine, hasCases := headers["사안"]
	_, hasProvides := headers["업무"]
	_, hasInternal := headers["내부"]
	if !hasCases && !hasProvides && !hasInternal {
		return errAtKo(path, 1, diag.CodeRequiredSection, "at least one of tangl:사안, tangl:업무, tangl:내부 sections is required")
	}
	if hasCases && len(a.Cases) == 0 {
		return errAtKo(path, casesLine, diag.CodeRequiredSection, "tangl:사안 requires at least one '`이름` 의 경우에' item")
	}
	return nil
}
