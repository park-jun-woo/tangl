//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestContainerTooDeep — containerTooDeep holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestContainerTooDeep(t *testing.T) {
	for _, c := range []struct {
		fact any
		want bool
	}{{nestingFact{Depth: 3}, true}, {nestingFact{Depth: 2}, false}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := containerTooDeep(ctx, nil); got != c.want {
			t.Errorf("containerTooDeep(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
