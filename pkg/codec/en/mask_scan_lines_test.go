//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestMaskScanLines — fenced lines lose their text, a leading BOM is dropped, spans are kept, the input is not modified
package en

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/codec/scan"
)

func TestMaskScanLines(t *testing.T) {
	src := []byte("\uFEFF## tangl:Subject\n```\n## tangl:Rules\n```\ntext\n")
	lines := scan.ScanLines(src)
	got := maskScanLines(lines)
	want := []string{"## tangl:Subject", "", "", "", "text"}
	for i, w := range want {
		if got[i].Text != w || got[i].Span != lines[i].Span {
			t.Errorf("line %d: got %q %+v, want %q %+v", i, got[i].Text, got[i].Span, w, lines[i].Span)
		}
	}
	if lines[2].Text != "## tangl:Rules" {
		t.Fatal("input lines were modified")
	}
	if len(maskScanLines(nil)) != 0 {
		t.Fatal("expected no lines for nil input")
	}
}
