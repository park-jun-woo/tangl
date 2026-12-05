//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestTermInferred — termInferred holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestTermInferred(t *testing.T) {
	for _, c := range []struct {
		fact any
		want bool
	}{{termFact{Explicit: false}, true}, {termFact{Explicit: true}, false}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := termInferred(ctx, nil); got != c.want {
			t.Errorf("termInferred(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
