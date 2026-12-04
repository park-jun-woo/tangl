//ff:func feature=tangl type=codegen control=sequence
//ff:what TestGenerateDoArgsDoc — gen stops with an explicit error on a KO document whose do statements carry ctx-key inputs/output
package gen

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateDoArgsDoc generates Go for codec/ko/testdata/do_args-ko.md, whose
// do statements carry ctx-key inputs and outputs. Turning them into the host
// function's toulmin.Specs is not decided yet, so Generate must refuse the
// document with an error naming the first such do, rather than emit a call that
// silently drops the keys.
func TestGenerateDoArgsDoc(t *testing.T) {
	_, err := Generate(loadExampleDoc(t, filepath.Join("..", "codec", "ko", "testdata", "do_args-ko.md")))
	if err == nil {
		t.Fatal("Generate accepted do inputs/output; want an explicit not-supported error")
	}
	want := `do calc.Sum has inputs ["list" "money"] / output "total"`
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want it to contain %s", err, want)
	}
}
