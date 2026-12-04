//ff:type feature=tangl type=model
//ff:what DoArgKind — what a do argument's value is (ctx reference, string literal, number literal)
package ast

// DoArgKind classifies the value of a DoArg.
type DoArgKind string

const (
	// CtxArg reads the value from ctx at run time (KO 맥락["key"], EN ctx["key"]).
	CtxArg DoArgKind = "ctx"
	// StringArg is a constant string literal ("money").
	StringArg DoArgKind = "string"
	// NumberArg is a constant number written bare (only decimal digits for now).
	NumberArg DoArgKind = "number"
)
