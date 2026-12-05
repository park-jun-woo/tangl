//ff:type feature=tangl type=engine
//ff:what evalFunc — a compiled rule closure evaluating to (verdict, evidence)
package eval

// evalFunc is a compiled rule closure: given a runtime scope it returns the
// boolean verdict and the evidence the host rule function reported.
type evalFunc func(sc *scope) (bool, any)
