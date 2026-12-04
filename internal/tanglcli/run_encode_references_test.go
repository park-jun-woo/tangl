//ff:func feature=cli type=command control=sequence
//ff:what TestRunEncodeReferences — encode reports every undeclared reference with its .md line before writing any .geul
package tanglcli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunEncodeReferences pins B9: references the .geul stream cannot write
// (undeclared node / case / alias) are reported by encode all at once, each
// as "<file>.md:<line>: ...", instead of the stream's first-only, location-
// less error; no .geul is written. Cycles stay a check-stage error.
func TestRunEncodeReferences(t *testing.T) {
	registerCodecs()
	dir := t.TempDir()
	p := filepath.Join(dir, "refs.md")
	src := "## tangl:Subject\n- this document is `x`\n\n" +
		"## tangl:Cases\n- in case of `c`\n  - `a` is a general rule\n" +
		"  - don't `a` when `ghost`\n  - run `nowhere` when `a`\n  - do `q`.`act` when `a`\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	err := runEncode(NewEncodeCmd(), []string{p})
	want := p + ":7: case \"c\": don't attacker \"ghost\" is not a registered node"
	if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "refs.md:8: ") || !strings.Contains(err.Error(), "refs.md:9: ") {
		t.Fatalf("err = %v, want every reference error with its .md line (e.g. %q)", err, want)
	}
	if _, serr := os.Stat(filepath.Join(dir, "refs.geul")); !os.IsNotExist(serr) {
		t.Fatalf("no .geul may be written: %v", serr)
	}
	cyc := filepath.Join(dir, "cyc.md")
	cycSrc := "## tangl:Subject\n- this document is `x`\n\n## tangl:Cases\n" +
		"- in case of `c1`\n  - `a` is a general rule\n  - run `c2` when `a`\n" +
		"- in case of `c2`\n  - `a` is a general rule\n  - run `c1` when `a`\n"
	if err := os.WriteFile(cyc, []byte(cycSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runEncode(NewEncodeCmd(), []string{cyc}); err != nil {
		t.Fatalf("a run cycle is a check-stage error, encode must pass: %v", err)
	}
}
