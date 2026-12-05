//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestCompileDoSpecs — a do with number/string/2-step ctx arguments and a 2-step output runs against toulmin's in/out Specs
package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/internal/demomod"
	"github.com/park-jun-woo/tangl/pkg/parser"
)

// TestCompileDoSpecs generates a provides body whose do carries a number, a
// string and a two-step ctx argument (kebab-case names) and a two-step output,
// and runs `go test` on it in a throwaway module: the host do reads its inputs
// with toulmin.Arg (the number arrives as int64) and writes its output with
// Specs.Set, which must land at ctx["out"]["token"]. toulmin.InSpec/OutSpec
// exist only in toulmin after v0.9.1, so the test is skipped when the toulmin
// the checkout resolves (go.mod, or its local replace) has no in_spec.go.
func TestCompileDoSpecs(t *testing.T) {
	src := "## tangl:Subject\n- this document is `specs`\n\n" +
		"## tangl:Cases\n- in case of `c`\n  1. `a` is a general rule\n\n" +
		"## tangl:Provides\n- provides `pay`\n" +
		"  1. do `charge` with {code: 403, message: \"m\", session-id: ctx[\"me\"][\"sid\"]} into ctx[\"out\"][\"token\"] as token-hash\n"
	doc, err := parser.ParseSource(src, "specs.md")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}
	out, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	dir := t.TempDir()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if err := demomod.Write(dir, "specs", repoRoot); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off", "GOWORK=off")
	list := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/park-jun-woo/toulmin/go")
	list.Dir, list.Env = dir, env
	tdir, err := list.Output()
	if _, serr := os.Stat(filepath.Join(strings.TrimSpace(string(tdir)), "pkg", "toulmin", "in_spec.go")); err != nil || serr != nil {
		t.Skipf("toulmin at %q has no InSpec (released toulmin predates in/out Specs): %v %v", strings.TrimSpace(string(tdir)), err, serr)
	}
	files := map[string]string{
		"specs.go": out,
		"stub.go": "package specs\n\nimport (\n\t\"fmt\"\n\n\t\"github.com/park-jun-woo/toulmin/go/pkg/toulmin\"\n)\n\n" +
			"func a(ctx toulmin.Context, specs toulmin.Specs) (float64, any) { return 1, nil }\n\n" +
			"func charge(ctx toulmin.Context, specs toulmin.Specs) error {\n" +
			"\tcode, err := toulmin.Arg[int64](ctx, specs, \"code\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tmsg, err := toulmin.Arg[string](ctx, specs, \"message\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\tsid, err := toulmin.Arg[string](ctx, specs, \"session-id\")\n\tif err != nil {\n\t\treturn err\n\t}\n" +
			"\treturn specs.Set(ctx, \"token-hash\", fmt.Sprintf(\"%d/%s/%s\", code, msg, sid))\n}\n",
		"specs_test.go": "package specs\n\nimport (\n\t\"testing\"\n\n\t\"github.com/park-jun-woo/toulmin/go/pkg/toulmin\"\n)\n\n" +
			"func TestPay(t *testing.T) {\n\tctx := toulmin.NewContext()\n\tctx.Set(\"me\", map[string]any{\"sid\": \"S1\"})\n" +
			"\tif err := Pay(ctx, nil); err != nil {\n\t\tt.Fatal(err)\n\t}\n" +
			"\tgot, _ := ctx.Get(\"out\")\n\tif m, ok := got.(map[string]any); !ok || m[\"token\"] != \"403/m/S1\" {\n\t\tt.Fatalf(\"ctx[out] = %#v\", got)\n\t}\n}\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "test", "./...")
	cmd.Dir, cmd.Env = dir, env
	if cmdOut, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated test failed: %v\n%s\n--- generated source ---\n%s", err, cmdOut, out)
	}
}
