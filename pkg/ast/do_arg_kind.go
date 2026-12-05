//ff:type feature=tangl type=model
//ff:what DoArgKind — what a do argument's value is (ctx reference, string, number, object, array)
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
	// ObjectArg is a json-like object {name: value, …}; its fields are DoArg.Items.
	ObjectArg DoArgKind = "object"
	// ArrayArg is a json-like array [value, …]; its elements are DoArg.Items (Name "").
	ArrayArg DoArgKind = "array"
)
