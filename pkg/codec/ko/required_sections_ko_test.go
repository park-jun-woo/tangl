//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRequiredSectionsKo — missing 주제/사안 at line 1, 사안 without a case at its header
package ko

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
)

func TestRequiredSectionsKo(t *testing.T) {
	subj := scan.Section{Name: "주제", HeaderNo: 1}
	cases := scan.Section{Name: "사안", HeaderNo: 6}
	withCase := &ast.Document{Cases: []ast.Case{{Name: "c"}}}
	tests := []struct {
		name string
		a    *ast.Document
		secs []scan.Section
		want string
	}{
		{"ok", withCase, []scan.Section{subj, cases}, ""},
		{"no subject", withCase, []scan.Section{cases}, "t.md:1: tangl:주제 section is required"},
		{"no cases", withCase, []scan.Section{subj}, "t.md:1: tangl:사안 section is required"},
		{"empty cases", &ast.Document{}, []scan.Section{subj, cases}, "t.md:6: tangl:사안 requires at least one '`이름` 의 경우에' item"},
	}
	for _, c := range tests {
		err := requiredSectionsKo(c.a, c.secs, "t.md")
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
