//ff:func feature=tangl type=util control=sequence
//ff:what fuzzRoundTrip — a valid encoded document must survive WriteDoc→ReadDoc with the same AST
package tangeul

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
	"github.com/park-jun-woo/tangl/pkg/tangeul/stream"
	"github.com/park-jun-woo/tangl/pkg/validate"
)

// fuzzRoundTrip encodes src with c. Source the codec rejects, or whose AST
// Validate rejects (the reference errors encode is to report), is skipped;
// anything else must write, read back, pass the tiling gate and equal the
// encoder's AST up to Line — the in-memory form of encode→Save→Load.
func fuzzRoundTrip(t *testing.T, c doc.Codec, src []byte) {
	d, err := c.Encode(src, "fuzz.md")
	if err != nil || validate.Validate(d.AST) != nil {
		return
	}
	b, err := stream.WriteDoc(d)
	if err != nil {
		t.Fatalf("%s: WriteDoc of a valid document: %v", c.Locale(), err)
	}
	got, err := stream.ReadDoc(b)
	if err != nil {
		t.Fatalf("%s: ReadDoc of a written document: %v", c.Locale(), err)
	}
	if err := doc.VerifyTiling(got); err != nil {
		t.Fatalf("%s: tiling after round trip: %v", c.Locale(), err)
	}
	got.AST.Path = d.AST.Path
	if !EqualIgnoringLine(d.AST, got.AST) {
		t.Fatalf("%s: AST drifted through .geul", c.Locale())
	}
}
