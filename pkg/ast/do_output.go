//ff:type feature=tangl type=model
//ff:what DoOutput — a do edge's output: the function output Name written to ctx Key
package ast

// DoOutput is the output of a do edge: the function's output named Name is
// written to the ctx key Key (KO `해서 맥락["total"] 에 total 을 쓴다`).
type DoOutput struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}
