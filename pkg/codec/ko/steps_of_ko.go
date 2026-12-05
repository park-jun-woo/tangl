//ff:func feature=tangl type=parser control=iteration dimension=1
//ff:what stepsOfKo — the names of captured path-step tokens
package ko

// stepsOfKo returns the backtick names of the captured path steps of a 의
// chain (`a` 의 `b` → ["a", "b"]).
func stepsOfKo(toks []tokKo) []string {
	steps := make([]string, len(toks))
	for i, t := range toks {
		steps[i] = t.Parts[0]
	}
	return steps
}
