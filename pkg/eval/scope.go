//ff:type feature=tangl type=model
//ff:what scope — runtime evaluation state (ctx, specs)
package eval

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// scope carries the runtime state threaded through compiled closures: the
// evaluation Context and the rule's Specs.
type scope struct {
	ctx   toulmin.Context
	specs toulmin.Specs
}
