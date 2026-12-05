//ff:func feature=tangl type=engine control=sequence
//ff:what hostResolver — a fakeResolver whose x.Has predicate holds when ctx "x" is "1" and x.Specs reports the Spec count
package eval

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// hostResolver returns a fakeResolver with two host predicates: `x`.`Has`
// holds when ctx key "x" is "1" (evidence: the value), and `x`.`Specs` holds
// when at least one Spec reached it (evidence: the Spec count).
func hostResolver() fakeResolver {
	return fakeResolver{predicates: map[string]func(toulmin.Context, toulmin.Specs) (bool, any){
		"x\x00Has": func(c toulmin.Context, _ toulmin.Specs) (bool, any) {
			v, _ := c.Get("x")
			return v == "1", v
		},
		"x\x00Specs": func(_ toulmin.Context, s toulmin.Specs) (bool, any) { return len(s) > 0, len(s) },
	}}
}
