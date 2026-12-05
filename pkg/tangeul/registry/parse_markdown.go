//ff:func feature=tangl type=parser control=sequence
//ff:what parseMarkdown — parses a TANGL markdown document with the codec of its locale
package registry

import (
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/ko"
	"github.com/park-jun-woo/tangl/pkg/parser"
)

// parseMarkdown parses the markdown text src of the document at path: with
// the Korean codec (ko.KoCodec.Encode) when the first section header is Korean
// (tanglHeaderLocale), otherwise with the English parser
// (parser.ParseSource). A parse error is the parsers' diag.List (TGP codes,
// statement positions).
func parseMarkdown(path string, src []byte) (*ast.Document, error) {
	if tanglHeaderLocale(src) != "ko" {
		return parser.ParseSource(string(src), path)
	}
	d, err := ko.KoCodec{}.Encode(src, path)
	if err != nil {
		return nil, err
	}
	return d.AST, nil
}
