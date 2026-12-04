//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestNotListHeadKo — the 다음이 아니면 head with flexible spacing
package ko

import (
	"testing"
)

func TestNotListHeadKo(t *testing.T) {
	cases := map[string]bool{"다음이 아니면": true, " 다음 이  아니면 ": true, "다음 중": false, "`x` 가 아니면": false}
	for in, want := range cases {
		if got := notListHeadKo(in); got != want {
			t.Errorf("notListHeadKo(%q) = %v, want %v", in, got, want)
		}
	}
}
