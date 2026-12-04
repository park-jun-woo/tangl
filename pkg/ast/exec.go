//ff:type feature=tangl type=model
//ff:what Exec — an execution edge (do/undo/run) attached to a case node
package ast

// Exec is a single execution edge: do, undo, or run.
//
// A do edge may carry named arguments (Args, each a ctx reference or a literal)
// and one output (Output: a function output name written to a ctx key). Only
// the KO surface writes them so far. Args keep source order for rendering; as
// named arguments their order has no meaning.
type Exec struct {
	Kind      ExecKind   `json:"kind"`
	Func      *Ref       `json:"func,omitempty"`   // do/undo target
	Args      []DoArg    `json:"args,omitempty"`   // do named arguments, in source order
	Output    *DoOutput  `json:"output,omitempty"` // do output (nil = none)
	Case      string     `json:"case,omitempty"`   // run target case
	Node      string     `json:"node"`             // when <node> trigger
	Once      bool       `json:"once,omitempty"`
	Certainty *Certainty `json:"certainty,omitempty"`
	Line      int        `json:"line"`
}
