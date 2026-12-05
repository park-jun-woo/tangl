//ff:type feature=tangl type=model
//ff:what Exec — an execution statement (do in a provides body; do/undo/run in a legacy case)
package ast

// Exec is a single execution statement. In a tangl:Provides endpoint body or a
// tangl:Internal trigger body it is a do statement whose Node is the condition
// case name: the do fires when that case is established, or — when Unless is
// set (KO `이 아니면`, EN `unless`) — when it is not. An empty Node is an
// unconditional do that always fires. Cases only judge, so an Exec inside a Case (do, undo, run
// attached to a node) is no longer valid; the field remains so older ASTs and
// streams can still be read and rejected.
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
	Node      string     `json:"node"`             // when <node> trigger (a case name in a provides/internal body; "" = unconditional do)
	Unless    bool       `json:"unless,omitempty"` // negated condition: fires when Node is not established
	Once      bool       `json:"once,omitempty"`
	Certainty *Certainty `json:"certainty,omitempty"`
	Line      int        `json:"line"`
}
