//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what TestInternalFuncName — tick names from the first run / check case or "tick", on names from the event or the index alone
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestInternalFuncName(t *testing.T) {
	cases := []struct {
		in   ast.Internal
		want string
	}{
		{ast.Internal{Kind: ast.EveryTick, Runs: []string{"can serve"}}, "tickCanServe2"},
		{ast.Internal{Kind: ast.EveryTick, Checks: []string{"x"}}, "tickX2"},
		{ast.Internal{Kind: ast.EveryTick}, "tickTick2"},
		{ast.Internal{Kind: ast.OnEvent, Event: "中"}, "on2"},
		{ast.Internal{Kind: ast.OnEvent, Event: "sensor.press"}, "onSensorpress2"},
	}
	for _, tc := range cases {
		if got := internalFuncName(tc.in, 2); got != tc.want {
			t.Errorf("internalFuncName(%+v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
