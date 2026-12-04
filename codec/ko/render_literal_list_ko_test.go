//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestRenderLiteralListKo — each list item quoted independently
package ko

import (
	"testing"
)

func TestRenderLiteralListKo(t *testing.T) {
	cases := map[string]string{"A, B C, D": `A, "B C", D`, "A": "A", "다음, x": `"다음", x`}
	for in, want := range cases {
		if got := renderLiteralListKo(in); got != want {
			t.Errorf("renderLiteralListKo(%q) = %q, want %q", in, got, want)
		}
	}
}
