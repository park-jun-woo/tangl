//ff:func feature=tangl type=analyzer control=iteration dimension=1
//ff:what TestClosureTransfer — the previous case-attached transfer example's effect closure (do/undo/run cascade in order)
package effects

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

// TestClosureTransfer checks Closure on the previous case-attached form of the
// bank transfer example, built by hand because the parsers no longer accept
// do/undo/run inside a case (Closure still walks that form; following
// provides-body do statements is pending):
//
//	do   bank.withdraw   once   (can withdraw / balance sufficient)
//	undo bank.refund            (can withdraw / balance sufficient)
//	do   bank.deposit    once   (can deposit / recipient valid)
//	do   log.TransferComplete   (can deposit / recipient valid)
func TestClosureTransfer(t *testing.T) {
	doc := &ast.Document{
		Cases: []ast.Case{
			{Name: "can withdraw", Execs: []ast.Exec{
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "withdraw"}, Once: true, Node: "balance sufficient"},
				{Kind: ast.UndoExec, Func: &ast.Ref{Alias: "bank", Name: "refund"}, Node: "balance sufficient"},
				{Kind: ast.RunExec, Case: "can deposit", Node: "balance sufficient"},
			}},
			{Name: "can deposit", Execs: []ast.Exec{
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "bank", Name: "deposit"}, Once: true, Node: "recipient valid"},
				{Kind: ast.DoExec, Func: &ast.Ref{Alias: "log", Name: "TransferComplete"}, Node: "recipient valid"},
			}},
		},
		Provides: []ast.Endpoint{{Name: "transfer", Runs: []string{"can withdraw"}}},
	}
	entries, err := Closure(doc, "transfer")
	if err != nil {
		t.Fatalf("Closure: %v", err)
	}
	want := []Entry{
		{Kind: "do", Func: ast.Ref{Alias: "bank", Name: "withdraw"}, Once: true, Case: "can withdraw", Node: "balance sufficient"},
		{Kind: "undo", Func: ast.Ref{Alias: "bank", Name: "refund"}, Case: "can withdraw", Node: "balance sufficient"},
		{Kind: "do", Func: ast.Ref{Alias: "bank", Name: "deposit"}, Once: true, Case: "can deposit", Node: "recipient valid"},
		{Kind: "do", Func: ast.Ref{Alias: "log", Name: "TransferComplete"}, Case: "can deposit", Node: "recipient valid"},
	}
	if len(entries) != len(want) {
		t.Fatalf("Closure returned %d entries, want %d: %+v", len(entries), len(want), entries)
	}
	for i, e := range entries {
		if e != want[i] {
			t.Errorf("entries[%d] = %+v, want %+v", i, e, want[i])
		}
	}
}
