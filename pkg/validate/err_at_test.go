//ff:func feature=tangl type=validator control=sequence
//ff:what TestErrAt — tests errAt formats path:line: message and carries the span as Pos and End
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestErrAt(t *testing.T) {
	err := errAt("doc.md", ast.Span{Line: 12, Col: 3, EndLine: 12, EndCol: 9}, "TGV-000", "case %q: %s missing", "x", "thing")
	want := `doc.md:12: case "x": thing missing`
	if err.Error() != want {
		t.Fatalf("expected %q, got %q", want, err.Error())
	}
	d := err.(diag.Diagnostic)
	if d.Pos != (diag.Pos{Line: 12, Col: 3}) || d.End != (diag.Pos{Line: 12, Col: 9}) {
		t.Errorf("pos %v end %v, want 12:3 and 12:9", d.Pos, d.End)
	}
}
