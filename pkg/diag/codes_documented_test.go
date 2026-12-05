//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what TestCodesDocumented — every code constant has a row in DIAGNOSTICS.ko.md and every documented code is a constant
package diag

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestCodesDocumented(t *testing.T) {
	codeRe := regexp.MustCompile(`"(TG[PVL]-\d{3})"`)
	rowRe := regexp.MustCompile(`(?m)^\| (TG[PVL]-\d{3}) \|`)
	consts := map[string]bool{}
	files, _ := filepath.Glob("codes_*.go")
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range codeRe.FindAllStringSubmatch(string(src), -1) {
			if consts[m[1]] {
				t.Errorf("code %s defined twice", m[1])
			}
			consts[m[1]] = true
		}
	}
	doc, err := os.ReadFile("../../DIAGNOSTICS.ko.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]bool{}
	for _, m := range rowRe.FindAllStringSubmatch(string(doc), -1) {
		rows[m[1]] = true
		if !consts[m[1]] {
			t.Errorf("DIAGNOSTICS.ko.md documents %s, which no constant defines", m[1])
		}
	}
	for c := range consts {
		if !rows[c] {
			t.Errorf("code %s has no row in DIAGNOSTICS.ko.md", c)
		}
	}
	if len(consts) == 0 {
		t.Fatal("no codes found")
	}
}
