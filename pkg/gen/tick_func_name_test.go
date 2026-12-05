//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestTickFuncName — tests tickFuncName for first-do-condition seed, unconditional first do, and no do statements
package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestTickFuncName(t *testing.T) {
	tests := []struct {
		name string
		in   ast.Internal
		idx  int
		want string
	}{
		{"first do condition seeds", ast.Internal{Execs: []ast.Exec{{Node: "caseA"}, {Node: "caseB"}}}, 0, "tickCaseA0"},
		{"unconditional first do falls back to tick", ast.Internal{Execs: []ast.Exec{{}, {Node: "caseB"}}}, 1, "tickTick1"},
		{"default tick seed without do statements", ast.Internal{}, 2, "tickTick2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tickFuncName(tt.in, tt.idx)
			if got != tt.want {
				t.Errorf("tickFuncName() = %q, want %q", got, tt.want)
			}
		})
	}
}
