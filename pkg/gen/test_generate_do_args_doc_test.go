//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestGenerateDoArgsDoc — gen hands a KO document's named arguments/outputs to the host as toulmin.InSpec/OutSpec
package gen

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateDoArgsDoc generates Go for codec/ko/testdata/do_args-ko.md, whose
// do statements carry named arguments (ctx paths, strings, numbers, kebab-case
// names) and outputs, and checks each becomes the expected toulmin.Specs
// literal in the generated call.
func TestGenerateDoArgsDoc(t *testing.T) {
	doc := loadExampleDoc(t, filepath.Join("..", "codec", "ko", "testdata", "do_args-ko.md"))
	src, err := Generate(doc)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for _, want := range []string{
		`calc.Sum(ctx, toulmin.Specs{toulmin.InSpec{Name: "list", Path: []string{"list"}}, toulmin.InSpec{Name: "key", Value: "money"}, toulmin.OutSpec{Name: "total", Path: []string{"total"}}})`,
		`toulmin.InSpec{Name: "한도", Value: int64(100)}`,
		`log.Deny(ctx, toulmin.Specs{toulmin.InSpec{Name: "code", Value: int64(403)}, toulmin.InSpec{Name: "message", Value: "exam_close"}})`,
		`calc.FindByID(ctx, toulmin.Specs{toulmin.InSpec{Name: "session-id", Path: []string{"me", "sid"}}, toulmin.OutSpec{Name: "token-hash", Path: []string{"sess"}}})`,
		`calc.Begin(ctx, nil)`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("generated source lacks %s", want)
		}
	}
}
