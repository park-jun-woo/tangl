//ff:func feature=tangl type=codegen control=sequence
//ff:what TestWriteCtxArgHelper — tests writeCtxArgHelper emits tanglCtxArg reading through toulmin Specs.Get

//go:build ignore

package gen

import (
	"strings"
	"testing"
)

func TestWriteCtxArgHelper(t *testing.T) {
	var w strings.Builder
	writeCtxArgHelper(&w)
	got := w.String()
	if !strings.Contains(got, "func tanglCtxArg(ctx toulmin.Context, path ...string) any {") ||
		!strings.Contains(got, `toulmin.Specs{toulmin.InSpec{Path: path}}.Get(ctx, "")`) {
		t.Errorf("unexpected helper: %q", got)
	}
}
