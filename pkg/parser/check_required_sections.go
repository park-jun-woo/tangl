//ff:func feature=tangl type=parser control=sequence
//ff:what checkRequiredSections — require the Subject and Cases sections and at least one case
package parser

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// checkRequiredSections reports a missing tangl:Subject or tangl:Cases section
// (at line 1) and a Cases section without any "in case of" item (at its
// header). It judges by section presence, not by parsed values, so a Subject
// whose item failed to parse is never misreported as missing.
func checkRequiredSections(doc *ast.Document, secs []section, path string) error {
	if _, ok := findSection(secs, "Subject"); !ok {
		return errAt(path, 1, diag.CodeRequiredSection, "tangl:Subject section is required")
	}
	casesSec, ok := findSection(secs, "Cases")
	if !ok {
		return errAt(path, 1, diag.CodeRequiredSection, "tangl:Cases section is required")
	}
	if len(doc.Cases) == 0 {
		return errAt(path, casesSec.HeaderLine, diag.CodeRequiredSection, "tangl:Cases requires at least one 'in case of `name`' item")
	}
	return nil
}
