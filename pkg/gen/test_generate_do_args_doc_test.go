//ff:func feature=tangl type=codegen control=sequence
//ff:what TestGenerateDoArgsDoc — gen stops with the explicit provides-do error on a KO document whose do statements carry named arguments/output
package gen

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateDoArgsDoc generates Go for codec/ko/testdata/do_args-ko.md, whose
// do statements carry named arguments and outputs. Those do statements sit in a
// provides body, whose generated structure is not decided yet, so Generate must
// refuse the document with the provides-do error naming the endpoint and the
// first do's line, rather than emit code that silently drops them. (The
// arguments/output refusal itself, checkDoSpecs, is covered by TestCheckDoSpecs.)
func TestGenerateDoArgsDoc(t *testing.T) {
	doc := loadExampleDoc(t, filepath.Join("..", "codec", "ko", "testdata", "do_args-ko.md"))
	_, err := Generate(doc)
	if err == nil {
		t.Fatal("Generate accepted provides do statements; want an explicit not-supported error")
	}
	want := fmt.Sprintf(`gen: provides "합계" line %d: do statements in a provides body are not supported yet`, doc.Provides[0].Execs[0].Line)
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want it to contain %s", err, want)
	}
}
