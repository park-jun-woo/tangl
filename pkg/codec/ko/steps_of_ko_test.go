//ff:func feature=tangl type=parser control=sequence
//ff:what TestStepsOfKo — the first name of each captured step token, in order
package ko

import (
	"fmt"
	"testing"
)

func TestStepsOfKo(t *testing.T) {
	toks := []tokKo{{Kind: tkNameKo, Parts: []string{"a"}}, {Kind: tkNameKo, Parts: []string{"b"}}}
	if got := fmt.Sprint(stepsOfKo(toks)); got != "[a b]" {
		t.Errorf("stepsOfKo = %s, want [a b]", got)
	}
	if got := stepsOfKo(nil); len(got) != 0 {
		t.Errorf("stepsOfKo(nil) = %v, want empty", got)
	}
}
