//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseSubjectItems — every Subject shape error and the success path
package parser

import (
	"strings"
	"testing"
)

func TestParseSubjectItems(t *testing.T) {
	sec := section{Name: "Subject", HeaderLine: 1}
	if name, err := parseSubjectItems([]item{{Text: "this document is `t`", Line: 2}}, sec, "f.md"); err != nil || name != "t" {
		t.Fatalf("expected t, got %q %v", name, err)
	}
	for _, tc := range []struct {
		items []item
		want  string
	}{
		{nil, "f.md:1: tangl:Subject requires"},
		{[]item{{Text: "this document is `t`", Line: 2}, {Text: "x", Line: 3}}, "f.md:3: tangl:Subject takes exactly one item"},
		{[]item{{Text: "this document is `t`", Line: 2, Children: []item{{Text: "x", Line: 3}}}}, "f.md:3: unexpected nested item"},
		{[]item{{Text: "hello", Line: 2}}, "f.md:2: expected 'this document is `name`'"},
		{[]item{{Text: "this document is t", Line: 2}}, "f.md:2: expected backtick-quoted subject name"},
		{[]item{{Text: "this document is `t` x", Line: 2}}, "f.md:2: unexpected trailing text"},
	} {
		if _, err := parseSubjectItems(tc.items, sec, "f.md"); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("expected %q, got %v", tc.want, err)
		}
	}
}
