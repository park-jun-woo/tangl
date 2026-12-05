//ff:func feature=tangl type=codegen control=sequence
//ff:what TestGenerateHostRuleBinding — a bare case binding inherits host function (registered directly, no memo wrapper) and With from Rules
package gen

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/parser"
	"github.com/park-jun-woo/tangl/pkg/validate"
)

func TestGenerateHostRuleBinding(t *testing.T) {
	src := "## tangl:Subject\n- this document is `gate` of `gate`\n\n" +
		"## tangl:See\n- see `ratchet` from `example/ratchet`\n\n" +
		"## tangl:Definitions\n- `max attempts` means 3 as `ratchet`.`NewMaxAttempts`\n\n" +
		"## tangl:Rules\n- `tries exhausted` uses `ratchet`.`triesExhausted` with `max attempts`\n\n" +
		"## tangl:Cases\n- in case of `gate`\n  1. `tries exhausted` is a counter rule, level fail\n"
	dir := t.TempDir()
	writeFuncsStubs(t, dir, map[string][]string{"example/ratchet": {"triesExhausted"}})
	doc, err := parser.ParseSource(src, filepath.Join(dir, "gate.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validate.Validate(doc); err != nil {
		t.Fatal(err)
	}
	out, err := Generate(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "g.Counter(ratchet.TriesExhausted).With(maxAttemptsSpec).Level(toulmin.Fail)") ||
		strings.Contains(out, "tanglMemo") || strings.Contains(out, "tanglRule") {
		t.Fatalf("generated binding missing:\n%s", out)
	}
}
