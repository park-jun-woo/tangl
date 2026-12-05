//ff:func feature=tangl type=util control=sequence
//ff:what TestLoadCycleDiag — a load cycle is TGV-032 at the closing See, naming the chain back to its start
package registry

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestLoadCycleDiag(t *testing.T) {
	chain := []*tanglPackage{{Dir: "a"}, {Dir: "b"}}
	d := &packageDoc{Path: "b/b.md"}
	got := loadCycleDiag(chain, d, ast.See{Alias: "back", Package: "../a", Line: 6})
	if got.Code != diag.CodePackageLoad || got.Path != "b/b.md" || got.Pos.Line != 6 || !strings.Contains(got.Message, `"a" -> "b" -> "a"`) {
		t.Fatalf("diag = %+v", got)
	}
}
