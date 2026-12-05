//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseSource — success, malformed header, section order, collected item errors, and required-section branches
package parser

import (
	"strings"
	"testing"
)

func TestParseSource(t *testing.T) {
	const ok = "\uFEFF# Title\n\n## tangl:Subject\n- this document is `t` of `p`\n\n## tangl:Cases\n- in case of `c`\n"
	doc, err := ParseSource(ok, "f.md")
	if err != nil || doc.Subject != "t" || len(doc.Cases) != 1 || doc.Path != "f.md" {
		t.Fatalf("unexpected %+v %v", doc, err)
	}
	for _, tc := range []struct{ src, want string }{
		{"##tangl:Subject\n", "f.md:1: malformed tangl section header"},
		{"## tangl:Cases\n- in case of `c`\n## tangl:Subject\n- this document is `t` of `p`\n", "f.md:3: tangl:Subject appears out of order"},
		{"## tangl:Subject\n- this document is `t` of `p`\n## tangl:Cases\n- in case of `c`\n  1. bogus\n", "f.md:5: unrecognized case statement"},
		{"## tangl:Subject\n- this document is `t` of `p`\n", "f.md:1: at least one of tangl:Cases, tangl:Provides, tangl:Internal sections is required"},
	} {
		if _, err := ParseSource(tc.src, "f.md"); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
			t.Errorf("expected %q, got %v", tc.want, err)
		}
	}
}
