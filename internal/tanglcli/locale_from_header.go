//ff:func feature=cli type=command control=sequence
//ff:what localeFromHeader — locale pinned by one line if it is a `## tangl:` header; error for a malformed one
package tanglcli

import (
	"fmt"
	"strings"
)

// localeFromHeader inspects one source line. A canonical `## tangl:<Keyword>`
// header yields its keyword's locale (or an unknown-keyword error); a
// near-miss variant of that header (see isTanglHeaderVariant) or one with an
// empty name is a "malformed tangl section header" error; any other line
// yields "" with no error.
func localeFromHeader(line string) (string, error) {
	t := strings.TrimSpace(line)
	rest, ok := strings.CutPrefix(t, "## tangl:")
	keyword := strings.TrimSpace(rest)
	if (ok && keyword == "") || (!ok && isTanglHeaderVariant(t)) {
		return "", fmt.Errorf("malformed tangl section header %q (want `## tangl:<Section>`)", t)
	}
	if !ok {
		return "", nil
	}
	return localeOfKeyword(keyword)
}
