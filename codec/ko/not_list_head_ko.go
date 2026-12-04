//ff:func feature=tangl type=parser control=sequence
//ff:what notListHeadKo — report whether a condition item is the `다음이 아니면` nested-negation head
package ko

import "strings"

// notListHeadKo reports whether text is the nested-negation head 다음이 아니면 (EN
// `not` followed by an indented condition list), with the 이 attached or spaced.
func notListHeadKo(text string) bool {
	t := strings.Join(strings.Fields(text), " ")
	return t == "다음이 아니면" || t == "다음 이 아니면"
}
