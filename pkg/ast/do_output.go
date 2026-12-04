//ff:type feature=tangl type=model
//ff:what DoOutput — a do edge's output: the function output Name written to a ctx key (one or two levels)
package ast

// DoOutput is the output of a do edge: the function's output named Name is
// written to the ctx key Key (KO `해서 맥락["total"] 에 total 을 쓴다`, EN
// `into ctx["total"] as total`). Sub is the optional second-level key
// (맥락["user"]["token"], ctx["user"]["token"]); "" means a top-level key.
type DoOutput struct {
	Key  string `json:"key"`
	Sub  string `json:"sub,omitempty"`
	Name string `json:"name"`
}
