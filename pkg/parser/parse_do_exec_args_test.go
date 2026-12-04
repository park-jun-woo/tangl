//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what TestParseDoExecArgs — the EN do edge has no argument/output form; any such text is an error
package parser

import "testing"

// TestParseDoExecArgs checks that the EN do edge rejects text between the ref
// (or once) and "when" — a KO-style argument block, ctx reference, or the
// retired from/into clauses — since the EN form for arguments/output is not
// decided yet, and that a leading once is not a do form.
func TestParseDoExecArgs(t *testing.T) {
	for _, in := range []string{
		"`F` {list: ctx[\"list\"]} when `X`",
		"`F` from \"a\" when `X`",
		"`F` into \"k\" when `X`",
		"`F` once into ctx[\"k\"] when `X`",
		"once `F` when `X`",
	} {
		if _, matched, err := parseDoExec(in, 1, "t.md"); !matched || err == nil {
			t.Errorf("%q: expected matched error, got matched=%v err=%v", in, matched, err)
		}
	}
}
