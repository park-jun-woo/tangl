//ff:type feature=tangl type=model
//ff:what Exec — an execution edge (do/undo/run) attached to a case node
package ast

// Exec is a single execution edge: do, undo, or run.
//
// A do edge may name ctx keys: Args are the input keys in source order (KO
// `"a", "b" 로`, EN `from "a", "b"`) and Output is the key the result is written
// to (KO `해서 "k" 에 쓴다`, EN `into "k"`). They are addresses, never values. Once
// is the same flag whichever surface position (KO 앞 `한 번만` / 뒤 `한 번만`, EN
// `do once` / `do … once`) wrote it; the renderers pick the position from the
// form (with inputs/output → the do-statement form, otherwise the legacy form).
type Exec struct {
	Kind      ExecKind   `json:"kind"`
	Func      *Ref       `json:"func,omitempty"`   // do/undo target
	Args      []string   `json:"args,omitempty"`   // do input ctx keys, in source order
	Output    string     `json:"output,omitempty"` // do output ctx key ("" = none)
	Case      string     `json:"case,omitempty"`   // run target case
	Node      string     `json:"node"`             // when <node> trigger
	Once      bool       `json:"once,omitempty"`
	Certainty *Certainty `json:"certainty,omitempty"`
	Line      int        `json:"line"`
}
