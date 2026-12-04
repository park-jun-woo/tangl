//ff:func feature=tangl type=model control=sequence
//ff:what operandNode — marks Call as an Operand implementation (value position)
package ast

// operandNode marks Call as an Operand implementation (value position). The
// value position is deprecated (see Call); it still works unchanged.
func (c Call) operandNode() {}
