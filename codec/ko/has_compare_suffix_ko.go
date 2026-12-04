//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what hasCompareSuffixKo — report whether a condition ends in a KO comparison operator phrase
package ko

// hasCompareSuffixKo reports whether text ends in one of the 서술형 comparison
// operator phrases of compareOpsKo, i.e. whether it commits to being a
// comparison — so a malformed operand or literal reports its own error instead
// of a generic "unrecognized condition".
func hasCompareSuffixKo(text string) bool {
	for _, o := range compareOpsKo {
		if _, ok := takeSuffixKo(text, o.Ko); ok {
			return true
		}
	}
	return false
}
