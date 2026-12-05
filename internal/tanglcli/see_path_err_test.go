//ff:func feature=cli type=command control=sequence
//ff:what TestSeePathErr — seePathErr places the error on the See's package span
package tanglcli

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

// TestSeePathErr checks the code, message and span of seePathErr's error.
func TestSeePathErr(t *testing.T) {
	s := ast.See{Alias: "bank", PackageSpan: ast.Span{Line: 7, Col: 19, EndLine: 7, EndCol: 28}}
	d := seePathErr("a.md", s, "TGV-039", "see %q", s.Alias)
	if d.Code != "TGV-039" || d.Severity != diag.Error || d.Pos.Line != 7 || d.Pos.Col != 19 || d.End != (diag.Pos{Line: 7, Col: 28}) || d.Message != `see "bank"` {
		t.Errorf("seePathErr = %+v", d)
	}
}
