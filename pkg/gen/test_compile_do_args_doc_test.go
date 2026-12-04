//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestCompileDoArgsDoc — gen output for a KO document with do arguments go build's against variadic, fixed-arity and argument-free host functions
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/internal/demomod"
)

// TestCompileDoArgsDoc generates Go for codec/ko/testdata/do_args-ko.md, checks
// that each do edge's ctx-key arguments become Go string literals after t.Ctx(),
// and go build's the output against hand-written host packages: app/calc
// declares its do/undo actions variadic (args ...string) — called with and
// without arguments and pushed as an undo closure — app/fixed declares one with
// exactly two string parameters, and app/log keeps the argument-free
// func(toulmin.Context) error. It skips under -short.
func TestCompileDoArgsDoc(t *testing.T) {
	out, err := Generate(loadExampleDoc(t, filepath.Join("..", "codec", "ko", "testdata", "do_args-ko.md")))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`calc.Sum(t.Ctx(), "list", "money")`,
		`fixed.Pair(t.Ctx(), "list", "금액")`,
		`calc.Avg(t.Ctx(), "list")`,
		`return calc.Reset(t.Ctx())`,
		`calc.Flush(t.Ctx())`,
		`log.Done(t.Ctx())`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated code lacks %s\n%s", want, out)
		}
	}
	if testing.Short() {
		t.Skip("go build of the generated document skipped in -short mode")
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	const imp = "import \"github.com/park-jun-woo/toulmin/go/pkg/toulmin\"\n\n"
	files := map[string]string{
		"ex/do_args/gen.go": rewriteStubImports(out, exampleStubs{}),
		"stubs/app/calc/stub.go": "package calc\n\n" + imp +
			"func HasList(ctx toulmin.Context, specs toulmin.Specs) (bool, any) { return true, nil }\n" +
			"func Sum(ctx toulmin.Context, args ...string) error { return nil }\n" +
			"func Avg(ctx toulmin.Context, args ...string) error { return nil }\n" +
			"func Reset(ctx toulmin.Context, args ...string) error { return nil }\n" +
			"func Flush(ctx toulmin.Context, args ...string) error { return nil }\n",
		"stubs/app/fixed/stub.go": "package fixed\n\n" + imp +
			"func Pair(ctx toulmin.Context, list, field string) error { return nil }\n",
		"stubs/app/log/stub.go": "package log\n\n" + imp +
			"func Done(ctx toulmin.Context) error { return nil }\n",
	}
	for name, src := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := demomod.Write(dir, exampleModule, repoRoot); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build of generated do-argument document failed: %v\n%s", err, b)
	}
}
