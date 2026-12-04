//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestLocaleFromHeader — localeFromHeader maps canonical headers, rejects malformed ones, ignores other lines
package tanglcli

import (
	"strings"
	"testing"
)

func TestLocaleFromHeader(t *testing.T) {
	cases := []struct{ line, want, wantErr string }{
		{"  ## tangl: Subject ", "en", ""},
		{"## tangl:업무", "ko", ""},
		{"## tangl:Bogus", "", "unknown section keyword"},
		{"## tangl:  ", "", "malformed tangl section header"},
		{"## TANGL:Subject", "", "malformed tangl section header"},
		{"## Overview", "", ""},
		{"text", "", ""},
	}
	for _, c := range cases {
		got, err := localeFromHeader(c.line)
		if c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)) {
			t.Errorf("%q: err = %v, want %q", c.line, err, c.wantErr)
		}
		if c.wantErr == "" && (err != nil || got != c.want) {
			t.Errorf("%q: got %q, %v; want %q", c.line, got, err, c.want)
		}
	}
}
