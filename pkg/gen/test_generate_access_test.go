//ff:func feature=tangl type=codegen control=sequence
//ff:what TestGenerateAccess — the access control example is refused (provides do); its legacy case edges render a pure run wrapper
package gen

import (
	"go/format"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/parser"
)

// TestGenerateAccess checks that the spec's access-control example (provides
// do statements) is refused with the explicit provides-do error, then, with
// the legacy case edges attached by hand, checks the "access" endpoint
// compiles to the run wrapper with no Evaluate call (it has no "checking"
// node and no check endpoint), plus the counter-node deny action and the
// required-field guard.
func TestGenerateAccess(t *testing.T) {
	doc, err := parser.Parse("../parser/testdata/access.md")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if _, err := Generate(doc); err == nil || !strings.Contains(err.Error(), `gen: provides "access" line `) {
		t.Fatalf("Generate(access.md) = %v, want the explicit provides-do error", err)
	}
	// The legacy case do edges (one on the counter node) and the run endpoint
	// are attached to the parsed AST by hand.
	doc.Cases[0].Execs = []ast.Exec{
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "policy", Name: "Allow"}, Node: "authenticate"},
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "log", Name: "AccessResult"}, Node: "authenticate"},
		{Kind: ast.DoExec, Func: &ast.Ref{Alias: "policy", Name: "Deny"}, Node: "block ip"},
	}
	doc.Provides[0].Execs = nil
	doc.Provides[0].Runs = []string{"can access"}
	src, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if _, err := format.Source([]byte(src)); err != nil {
		t.Fatalf("re-format.Source: %v", err)
	}
	if !strings.Contains(src, "package api") {
		t.Errorf("missing package clause; got:\n%s", src)
	}
	if !strings.Contains(src, `tangl.Required(ctx, "user")`) {
		t.Errorf("missing Required guard for the access endpoint")
	}
	if !strings.Contains(src, "func Access(ctx toulmin.Context) error {") {
		t.Errorf("missing the access endpoint function")
	}
	// The access endpoint itself is a pure run wrapper with no Evaluate call.
	// (Every case now also emits an exported Checking<Case> wrapper that does
	// call Evaluate, so the file-wide absence check no longer applies.)
	access := src[strings.Index(src, "func Access("):]
	if end := strings.Index(access, "\nfunc "); end >= 0 {
		access = access[:end]
	}
	if strings.Contains(access, ".Evaluate(") {
		t.Errorf("access endpoint should have no Evaluate call; got:\n%s", access)
	}
	if !strings.Contains(src, "blockIp.RunOn(func(self toulmin.TraceEntry, t toulmin.Trace) error {") {
		t.Errorf("missing the counter-node deny action RunOn handler")
	}
	if !strings.Contains(src, "policy.Deny(t.Ctx(), nil)") {
		t.Errorf("missing the policy.Deny call on the block ip counter node")
	}
}
