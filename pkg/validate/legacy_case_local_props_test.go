//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestLegacyCaseLocalProps — legacyCaseLocalProps holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestLegacyCaseLocalProps(t *testing.T) {
	for _, c := range []struct {
		fact any
		want bool
	}{{bindingFact{Declared: false}, true}, {bindingFact{Declared: true}, false}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := legacyCaseLocalProps(ctx, nil); got != c.want {
			t.Errorf("legacyCaseLocalProps(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
