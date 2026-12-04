//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestHasCompareSuffixKo — text ending in a comparison operator phrase
package ko

import (
	"testing"
)

func TestHasCompareSuffixKo(t *testing.T) {
	cases := map[string]bool{
		"`금액` 이 650 만 이상이면": true,
		"`금액` 이 100 보다 크면":  true,
		"`직원` 이면":           false,
		"":                  false,
	}
	for in, want := range cases {
		if got := hasCompareSuffixKo(in); got != want {
			t.Errorf("hasCompareSuffixKo(%q) = %v, want %v", in, got, want)
		}
	}
}
