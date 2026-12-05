//ff:func feature=tangl type=codegen control=sequence
//ff:what TestCompileSyntheticDoc — Generate output actually go build's, not just gofmt's
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/tangl/internal/demomod"
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/parser"
)

// TestCompileSyntheticDoc exercises the code paths the three spec
// fixtures don't (tangl:Rules, "checking", a "check" endpoint) with a
// synthetic document that has no external `see` packages (its case do edge
// and run/check endpoints, no longer writable in markdown, are attached to the
// parsed AST by hand), so the generated file — plus one hand-written stub for
// its one local `do` function — can be fully go build'd in a throwaway module that replaces
// this repo's module locally (no network access required).
func TestCompileSyntheticDoc(t *testing.T) {
	src := "" +
		"## tangl:Subject\n- this document is `demo`\n\n" +
		"## tangl:Definitions\n- `threshold` means 5\n\n" +
		"## tangl:Rules\n- `qualifies` when `score` is at least 5\n\n" +
		"## tangl:Cases\n" +
		"- in case of `can approve`\n" +
		"  1. `amount` is required\n" +
		"  2. `qualifies` is a general rule\n\n" +
		"- in case of `can review`\n" +
		"  1. `approved` is a general rule checking `can approve`\n"
	doc, err := parser.ParseSource(src, "synthetic.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	// A case only judges and a provides body holds no run/check, so the case
	// do edge and the run/check endpoints gen still renders are attached by hand.
	doc.Cases[0].Execs = []ast.Exec{{Kind: ast.DoExec, Func: &ast.Ref{Name: "logIt"}, Node: "qualifies"}}
	doc.Provides = []ast.Endpoint{
		{Name: "approve", Requires: []ast.Require{{Field: "amount"}}, Runs: []string{"can approve"}},
		{Name: "review", Checks: []string{"can review"}},
	}
	out, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "demo.go"), []byte(out), 0o644); err != nil {
		t.Fatal(err)
	}
	stub := "package demo\n\nimport \"github.com/park-jun-woo/toulmin/go/pkg/toulmin\"\n\nfunc logIt(ctx toulmin.Context, specs toulmin.Specs) error { return nil }\n"
	if err := os.WriteFile(filepath.Join(dir, "stub.go"), []byte(stub), 0o644); err != nil {
		t.Fatal(err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := demomod.Write(dir, "demo", repoRoot); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
	cmdOut, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s\n--- generated source ---\n%s", err, cmdOut, out)
	}
	t.Logf("go build ok:\n%s", cmdOut)
}
