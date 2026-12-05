//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoCond — none (unconditional), when, when + gate, when alias.case, unless, and the keyword/name/gate errors
package parser

import (
	"strings"
	"testing"
)

func TestParseDoCond(t *testing.T) {
	for _, rest := range []string{"", "   "} {
		node, unless, cert, err := parseDoCond(rest, 1, "f.md")
		if err != nil || node.Name != "" || unless || cert != nil {
			t.Errorf("%q: want unconditional, got %+v %v %v %v", rest, node, unless, cert, err)
		}
	}
	node, unless, cert, err := parseDoCond(" when `a`", 1, "f.md")
	if err != nil || node.Name != "a" || unless || cert != nil {
		t.Errorf("when: got %+v %v %v %v", node, unless, cert, err)
	}
	node, unless, cert, err = parseDoCond(" when `a` if at least 75% certain", 1, "f.md")
	if err != nil || node.Name != "a" || unless || cert == nil || cert.Percent != 75 {
		t.Errorf("when+gate: got %+v %v %+v %v", node, unless, cert, err)
	}
	node, unless, cert, err = parseDoCond(" when `adm`.`can manage`", 1, "f.md")
	if err != nil || node.Alias != "adm" || node.Name != "can manage" || unless || cert != nil {
		t.Errorf("when alias.case: got %+v %v %v %v", node, unless, cert, err)
	}
	node, unless, cert, err = parseDoCond(" unless `b`", 1, "f.md")
	if err != nil || node.Name != "b" || !unless || cert != nil {
		t.Errorf("unless: got %+v %v %v %v", node, unless, cert, err)
	}
	for _, tc := range []struct{ rest, want string }{
		{" sometime `a`", "f.md:2: expected 'when' or 'unless' in do edge"},
		{" when a", "f.md:2: expected backtick-quoted case after 'when'/'unless'"},
		{" unless `b` if at least 75% certain", "f.md:2: a certainty clause cannot follow 'unless'"},
		{" when `a` bogus", "f.md:2:"},
	} {
		_, _, _, err := parseDoCond(tc.rest, 2, "f.md")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: expected %q, got %v", tc.rest, tc.want, err)
		}
	}
}
