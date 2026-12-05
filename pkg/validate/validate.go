//ff:func feature=tangl type=validator control=sequence pattern=error-collection
//ff:what Validate — validates a Document, collecting every violation into one error
package validate

import "github.com/park-jun-woo/tangl/pkg/ast"

// Validate runs every structural check on doc (malformed names, duplicate
// names, dangling references, weights outside [0, 1], execution statements in a
// case, provides/internal-body statements other than do (including legacy
// run/check), unless with a gate, an unconditional do with unless or a gate, undo-without-do, do
// argument/output syntax (duplicate or empty names, arguments off a do, nesting
// depth of object/array values), rule arguments (same value checks; only on a
// host-function rule), more
// than one run per node, unschedulable every intervals, Go identifiers gen cannot emit, and the
// checking/run/don't cycle bans) and
// collects every violation into a single error (pattern=error-collection).
// It returns nil when doc has no violations.
func Validate(doc *ast.Document) error {
	errs := checkNameForms(doc)
	errs = append(errs, checkDuplicateCaseNames(doc)...)
	errs = append(errs, checkDuplicateNodeNames(doc)...)
	errs = append(errs, checkDuplicateSeeAlias(doc)...)
	errs = append(errs, checkDuplicateDefNames(doc)...)
	errs = append(errs, checkDefinitionKinds(doc)...)
	errs = append(errs, checkDuplicateRuleNames(doc)...)
	errs = append(errs, checkRuleBindings(doc)...)
	errs = append(errs, checkDuplicateEndpointNames(doc)...)
	errs = append(errs, referenceErrs(doc)...)
	errs = append(errs, checkInternalIntervals(doc)...)
	errs = append(errs, checkWithRefs(doc)...)
	errs = append(errs, checkRuleCallAliases(doc)...)
	errs = append(errs, checkExistsBinders(doc)...)
	errs = append(errs, checkWeights(doc)...)
	errs = append(errs, checkCaseExecs(doc)...)
	errs = append(errs, checkEndpointExecs(doc)...)
	errs = append(errs, checkUndoRequiresDo(doc)...)
	errs = append(errs, checkDoArgs(doc)...)
	errs = append(errs, checkRuleArgs(doc)...)
	errs = append(errs, checkSingleRunPerNode(doc)...)
	errs = append(errs, checkGoIdents(doc)...)
	errs = append(errs, checkCheckingCycle(doc)...)
	errs = append(errs, checkRunCycle(doc)...)
	errs = append(errs, checkAttackCycle(doc)...)
	errs = append(errs, checkSupersedeCycle(doc)...)
	return newMultiError(errs)
}
