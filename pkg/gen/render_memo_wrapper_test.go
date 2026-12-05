//ff:func feature=tangl type=codegen control=sequence
//ff:what TestRenderMemoWrapper — tests renderMemoWrapper writes a named rule func calling tanglMemo on the selector

//go:build ignore

package gen

import (
	"strings"
	"testing"
)

func TestRenderMemoWrapper(t *testing.T) {
	var w strings.Builder
	renderMemoWrapper(&w, "tanglRuleAuthVerify", "auth.Verify")
	want := "// tanglRuleAuthVerify evaluates auth.Verify at most once per execution for the same specs.\n" +
		"func tanglRuleAuthVerify(ctx toulmin.Context, specs toulmin.Specs) (float64, any) {\n" +
		"\treturn tanglMemo(ctx, specs, auth.Verify)\n}\n\n"
	if got := w.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
