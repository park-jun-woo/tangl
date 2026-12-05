//ff:func feature=tangl type=parser control=sequence
//ff:what subjectItemKo — match the 주제 statement '이 문서는 `x` 이다' against subjectPatKo
package ko

import "github.com/park-jun-woo/tangl/pkg/codec/scan"

// subjectItemKo matches the 주제 statement against subjectPatKo and returns
// the subject name.
func subjectItemKo(it scan.Item, path string) (string, error) {
	toks, err := stmtToksKo(it, path)
	if err != nil {
		return "", err
	}
	caps, ok := matchPatternKo(subjectPatKo, toks)
	if !ok {
		return "", formMissKo(toks, "이다", "이 문서는 `이름` 이다", it.No, path)
	}
	return caps["name"][0].Parts[0], nil
}
