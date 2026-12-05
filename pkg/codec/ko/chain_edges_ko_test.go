//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestChainEdgesKo — a chain of three names desugars into its three earlier→later edges, the first keeping the chain
package ko

import (
	"fmt"
	"testing"
)

func TestChainEdgesKo(t *testing.T) {
	edges := chainEdgesKo([]string{"A", "B", "C"}, 7)
	got := ""
	for _, e := range edges {
		got += fmt.Sprintf("%s>%s@%d%v ", e.Superseder, e.Superseded, e.Line, e.Chain)
	}
	if want := "A>B@7[A B C] A>C@7[] B>C@7[] "; got != want {
		t.Errorf("chainEdgesKo = %q, want %q", got, want)
	}
}
