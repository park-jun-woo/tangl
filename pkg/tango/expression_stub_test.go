//ff:type feature=tangl type=model
//ff:what expressionStub — the stub of tanglstd/expression for writeFuncsStubs: the functions shopTree and noCasesTree call
package tango

// expressionStub is the host package of the test trees' See `expression`
// (github.com/park-jun-woo/tanglstd/expression) as writeFuncsStubs takes it:
// the functions the trees call through it.
var expressionStub = map[string][]string{"github.com/park-jun-woo/tanglstd/expression": {"IsGreaterThan", "IsLessThan"}}
