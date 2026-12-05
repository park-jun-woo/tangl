//ff:func feature=tangl type=util control=sequence
//ff:what emitRule — encode a Rules rule (optional condition PREDICATE-DECLARE + RULE-DECLARE node with host attrs + label); rule arguments are rejected
package stream

import (
	"fmt"

	"github.com/geul-org/gogeul/pkg/core"
	"github.com/geul-org/gogeul/pkg/toulmin"
	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/tangeul/doc"
	"github.com/park-jun-woo/tangl/pkg/tangeul/packet"
)

// emitRule encodes a Rules-section rule: a condition rule's tree as a
// PREDICATE-DECLARE record first (so the reader finds it in the prefix), then the
// RULE-DECLARE node — carrying a host rule's function, `with` specs and `grounded
// on` facts — and its name label. The rule has no open case, which is how the
// reader tells a Rules rule from an in-case rule node. A host rule carrying
// {…} rule arguments (Args) is an error: the stream has no slot for them.
func emitRule(e *enc, ref doc.StmtRef, elem any, span toulmin.Span) ([]core.Word, error) {
	rule := elem.(ast.InlineRule)
	if len(rule.Args) > 0 {
		return nil, fmt.Errorf("tangeul/stream: rule %q: rule arguments cannot be encoded: GEUL TOULMIN has no slot for rule arguments", rule.Name)
	}
	self := e.tt.byRef[tidKey(ref)]
	var pre, body []core.Word
	if rule.Cond != nil {
		exprWords, err := packet.EncodeExpr(packet.ExprPacket{ID: issueID(e), Cond: rule.Cond}, e.wire)
		if err != nil {
			return nil, err
		}
		pre = exprWords
	}
	p := toulmin.NodePacket{TID: self, Type: toulmin.NodeRule, Span: span}
	if err := attachRuleAttrs(e, &pre, &body, rule.Using, rule.With, rule.Grounds, span, &p); err != nil {
		return nil, err
	}
	appendNode(e, &body, p)
	appendLabel(e, &pre, &body, self, rule.Name, span)
	return append(pre, body...), nil
}
