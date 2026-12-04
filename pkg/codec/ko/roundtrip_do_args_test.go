//ff:func feature=tangl type=parser control=sequence
//ff:what TestRoundtripDoArgs — KO do arguments/output fixture survives KO→EN→KO: same AST both ways, canonical KO bytes back
package ko

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/codec/en"
	"github.com/park-jun-woo/tangl/pkg/tangeul"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
)

// TestRoundtripDoArgs encodes testdata/do_args-ko.md (named arguments with ctx,
// string and number values, a named output, once and certainty gates), renders
// it to EN (with {…} / into ctx["k"] as name), re-encodes the EN text to the
// same AST, and renders that back to KO byte-identical to the canonical source.
// The documents stay in memory: .geul has no slot for do arguments/output.
func TestRoundtripDoArgs(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("testdata", "do_args-ko.md"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := KoCodec{}.Encode(src, "do_args-ko.md")
	if err != nil {
		t.Fatalf("KO Encode: %v", err)
	}
	enOut, err := doc.Render(d, en.ENCodec{})
	if err != nil {
		t.Fatalf("EN Render: %v", err)
	}
	if !bytes.Contains(enOut, []byte("do `calc`.`Sum` once with {list: ctx[\"list\"], key: \"money\"} into ctx[\"total\"] as total when `목록 있음`")) {
		t.Errorf("EN rendering lacks the canonical do statement\n%s", enOut)
	}
	back, err := en.ENCodec{}.Encode(enOut, "do_args-ko.md")
	if err != nil {
		t.Fatalf("EN re-encode: %v\n%s", err, enOut)
	}
	if !tangeul.EqualIgnoringLine(d.AST, back.AST) {
		t.Fatalf("KO→EN→AST changed the AST\n%s", enOut)
	}
	koOut, err := doc.Render(back, KoCodec{})
	if err != nil {
		t.Fatalf("KO Render: %v", err)
	}
	if !bytes.Equal(koOut, src) {
		t.Fatalf("KO→EN→KO is not the canonical source\n--- got ---\n%s", koOut)
	}
}
