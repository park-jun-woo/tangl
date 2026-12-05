//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestWriteMemoHelper — tests writeMemoHelper emits the memo key, scope and generic tanglMemo

//go:build ignore

package gen

import (
	"strings"
	"testing"
)

func TestWriteMemoHelper(t *testing.T) {
	var w strings.Builder
	writeMemoHelper(&w)
	got := w.String()
	for _, want := range []string{
		`const tanglMemoKey = "tangl:memo"`,
		"func tanglMemoScope(ctx toulmin.Context) func() {",
		"return func() { ctx.Set(tanglMemoKey, prev) }",
		"func tanglMemo[V float64 | bool](ctx toulmin.Context, specs toulmin.Specs, fn func(toulmin.Context, toulmin.Specs) (V, any)) (float64, any) {",
		`key := fmt.Sprintf("%p#%#v", fn, specs)`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}
