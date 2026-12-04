//ff:type feature=tangl type=model
//ff:what Call — a host function call escape hatch (FUNC_REF used as value or predicate)
package ast

// Call is a host function call escape hatch: a FUNC_REF used either as a
// value operand (in a "result of" position) or as a predicate term (in a
// "holds" position).
//
// The value position ("result of" / "의 결과", host signature
// func(toulmin.Context, toulmin.Specs) (any, error)) is deprecated: judgment
// belongs to rules, and computing a value belongs to a do edge that writes it
// into ctx (ast.Exec.Output). It still parses, evaluates and generates as
// before. The predicate position is not deprecated.
type Call struct {
	Fn Ref `json:"fn"`
}
