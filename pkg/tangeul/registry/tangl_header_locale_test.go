//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what TestTanglHeaderLocale — no header, English, the first header decides, fenced headers ignored, CRLF
package registry

import "testing"

func TestTanglHeaderLocale(t *testing.T) {
	tests := []struct{ src, want string }{
		{"# notes\n", ""},
		{"```\n## tangl:주제\n```\n", ""},
		{"~~~\n## tangl:Subject\n~~~\n## tangl:Cases\r\n", "en"},
		{"## tangl:Subject\n## tangl:사안\n", "en"},
		{"## tangl:주제\n## tangl:Cases\n", "ko"},
		{" ## tangl:Subject\n", ""},
	}
	for _, tt := range tests {
		if got := tanglHeaderLocale([]byte(tt.src)); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.src, got, tt.want)
		}
	}
}
