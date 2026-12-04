//ff:type feature=tangl type=model
//ff:what DoArg — one named argument of a do edge (name → ctx reference or literal)
package ast

// DoArg is one named argument of a do edge, written `name: value` inside the
// argument braces (KO `{list: 맥락["list"], key: "money"} 로`). Value holds the
// ctx key for a CtxArg, the string contents for a StringArg, and the decimal
// digits for a NumberArg. Arguments are named, so their order carries no
// meaning; Exec.Args keeps source order only so rendering is stable.
type DoArg struct {
	Name  string    `json:"name"`
	Kind  DoArgKind `json:"kind"`
	Value string    `json:"value"`
}
