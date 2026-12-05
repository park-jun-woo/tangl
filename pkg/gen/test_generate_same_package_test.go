//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestGenerateSamePackage — a case of another document of the same package compiles to that document's Checking wrapper and case graph
package gen

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/parser"
)

func TestGenerateSamePackage(t *testing.T) {
	src := "" +
		"## tangl:Subject\n- this document is `order` of `shop`\n\n" +
		"## tangl:See\n- see `bank` from `example.com/bank`\n\n" +
		"## tangl:Cases\n" +
		"- in case of `placed`\n" +
		"  1. `pay ok` is a general rule checking `paid`\n\n" +
		"## tangl:Provides\n" +
		"- provides `order`\n" +
		"  1. do `bank`.`Charge` when `paid`\n"
	doc, err := parser.ParseSource(src, "shop/order.md")
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generate(doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"package shop", "payOk := g.Rule(CheckingPaid)", "tanglCaseVerdict(paidGraph, ctx)", "func CheckingPlaced("} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "func CheckingPaid(") {
		t.Errorf("the sibling's wrapper must not be emitted here:\n%s", out)
	}
}
