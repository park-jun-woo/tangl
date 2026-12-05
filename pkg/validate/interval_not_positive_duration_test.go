//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestIntervalNotPositiveDuration — intervalNotPositiveDuration holds for its matching fact and not for the other
package validate

import (
	"testing"

	"github.com/park-jun-woo/toulmin/go/pkg/toulmin"
)

func TestIntervalNotPositiveDuration(t *testing.T) {
	for _, c := range []struct {
		fact any
		want bool
	}{{"0s", true}, {"30s", false}} {
		ctx := toulmin.NewContext()
		ctx.Set("fact", c.fact)
		if got, _ := intervalNotPositiveDuration(ctx, nil); got != c.want {
			t.Errorf("intervalNotPositiveDuration(%+v) = %v, want %v", c.fact, got, c.want)
		}
	}
}
