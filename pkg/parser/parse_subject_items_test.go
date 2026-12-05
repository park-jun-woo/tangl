//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseSubjectItems — every Subject shape error, the removed single-name form and the success path
package parser

import (
	"errors"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestParseSubjectItems(t *testing.T) {
	sec := section{Name: "Subject", HeaderLine: 1}
	if name, pkg, err := parseSubjectItems([]item{{Text: "this document is `t` of `p`", Line: 2}}, sec, "f.md"); err != nil || name != "t" || pkg != "p" {
		t.Fatalf("expected t of p, got %q %q %v", name, pkg, err)
	}
	for _, tc := range []struct {
		items []item
		want  string
		code  string
	}{
		{nil, "f.md:1: tangl:Subject requires", diag.CodeRequiredSection},
		{[]item{{Text: "this document is `t` of `p`", Line: 2}, {Text: "x", Line: 3}}, "f.md:3: tangl:Subject takes exactly one item", diag.CodeRequiredSection},
		{[]item{{Text: "this document is `t` of `p`", Line: 2, Children: []item{{Text: "x", Line: 3}}}}, "f.md:3: unexpected nested item", ""},
		{[]item{{Text: "hello", Line: 2}}, "f.md:2: expected 'this document is `name` of `package`'", diag.CodeUnknownStatement},
		{[]item{{Text: "this document is t", Line: 2}}, "f.md:2: expected backtick-quoted document name", diag.CodeSyntax},
		{[]item{{Text: "this document is `t`", Line: 2}}, "f.md:2: the single-name subject 'this document is `t`' was removed; write 'this document is `t` of `<package>`'", diag.CodeRemovedForm},
		{[]item{{Text: "this document is `t` x", Line: 2}}, "f.md:2: unexpected trailing text", diag.CodeTrailingText},
		{[]item{{Text: "this document is `t` of p", Line: 2}}, "f.md:2: expected backtick-quoted package name after 'of'", diag.CodeSyntax},
		{[]item{{Text: "this document is `t` of `p` x", Line: 2}}, "f.md:2: unexpected trailing text", diag.CodeTrailingText},
	} {
		_, _, err := parseSubjectItems(tc.items, sec, "f.md")
		if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("expected %q, got %v", tc.want, err)
			continue
		}
		var le *lineError
		if tc.code != "" && (!errors.As(err, &le) || le.Code != tc.code) {
			t.Errorf("%q: error %v, want code %q", tc.want, err, tc.code)
		}
	}
}
