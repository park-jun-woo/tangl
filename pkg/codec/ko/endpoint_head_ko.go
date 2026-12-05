//ff:func feature=tangl type=parser control=sequence
//ff:what endpointHeadKo — match an 업무 head '`X` 를 한다면' against endpointHeadPatKo
package ko

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
)

// endpointHeadKo matches an 업무 head against endpointHeadPatKo and returns
// the endpoint with its name and line (the body is the caller's).
func endpointHeadKo(it scan.Item, path string) (ast.Endpoint, error) {
	toks, err := stmtToksKo(it, path)
	if err != nil {
		return ast.Endpoint{}, err
	}
	caps, ok := matchPatternKo(endpointHeadPatKo, toks)
	if !ok {
		return ast.Endpoint{}, formMissKo(toks, "한다면", "`X` 를 한다면", it.No, path)
	}
	return ast.Endpoint{Name: caps["name"][0].Parts[0], Line: it.No}, nil
}
