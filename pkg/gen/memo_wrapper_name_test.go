//ff:func feature=tangl type=codegen control=sequence
//ff:what TestMemoWrapperName — aliased and same-package using functions get a tanglRule-prefixed exported name

//go:build ignore

package gen

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestMemoWrapperName(t *testing.T) {
	if got := memoWrapperName(&ast.Ref{Alias: "auth", Name: "verifyPassword"}); got != "tanglRuleAuthVerifyPassword" {
		t.Errorf("aliased = %q", got)
	}
	if got := memoWrapperName(&ast.Ref{Name: "isAdult"}); got != "tanglRuleIsAdult" {
		t.Errorf("local = %q", got)
	}
}
