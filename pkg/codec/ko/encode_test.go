//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestKoCodecEncode — valid document tiles with locale ko; structure errors stop; required sections checked last
package ko

import (
	"strings"
	"testing"
)

func TestKoCodecEncode(t *testing.T) {
	ok := "## tangl:주제\n- 이 문서는 `p` 의 `t` 이다\n\n## tangl:사안\n- `c` 의 경우에\n  1. `x` 은 필수다\n"
	d, err := KoCodec{}.Encode([]byte(ok), "t.md")
	if err != nil || d.Locale != "ko" || d.AST.Subject != "t" || len(d.AST.Cases) != 1 {
		t.Fatalf("valid: d=%+v err=%v", d, err)
	}
	cases := []struct{ src, want string }{
		{"##tangl:주제\n## tangl:모름\n", "t.md:1: malformed tangl section header \"##tangl:주제\": expected `## tangl:<이름>`\nt.md:2: unknown tangl section: \"모름\""},
		{"## tangl:주제\n* x\n## tangl:사안\n## tangl:사안\n", "t.md:4: duplicate tangl:사안 section (first declared at line 3)"},
		{"## tangl:주제\n- 이 문서는 `p` 의 `t` 이다\n", "t.md:1: at least one of tangl:사안, tangl:업무, tangl:내부 sections is required"},
		{"## tangl:주제\n* x\n", "t.md:1: tangl:주제 requires '이 문서는 `패키지` 의 `이름` 이다'\nt.md:2: unreadable line in tangl section"},
	}
	for _, c := range cases {
		_, err := KoCodec{}.Encode([]byte(c.src), "t.md")
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("Encode(%q) error = %v, want prefix %q", c.src, err, c.want)
		}
	}
}
