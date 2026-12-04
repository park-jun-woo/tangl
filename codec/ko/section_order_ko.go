//ff:func feature=tangl type=parser control=sequence
//ff:what sectionOrderKo — resolve a KO section header's code and check it is known, unique, and in order
package ko

import (
	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/park-jun-woo/tangl/codec/scan"
)

// sectionOrderKo maps sec's Korean header to its SectionCode and checks it
// against maxCode, the highest code seen so far: an unknown name, a repeated
// section (code == maxCode), or a section after a later one (code < maxCode) is
// an error at the header line, worded like the EN parser.
func sectionOrderKo(sec scan.Section, maxCode toulmin.SectionCode, path string) (toulmin.SectionCode, error) {
	canon, ok := koSectionNames(sec.Name)
	if !ok {
		return 0, errAtKo(path, sec.HeaderNo, "unknown tangl section: %q", sec.Name)
	}
	code, _ := sectionCodeKo(canon)
	if code == maxCode {
		return 0, errAtKo(path, sec.HeaderNo, "duplicate tangl:%s section", sec.Name)
	}
	if code < maxCode {
		return 0, errAtKo(path, sec.HeaderNo, "tangl:%s appears out of order", sec.Name)
	}
	return code, nil
}
