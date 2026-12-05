//ff:func feature=tangl type=util control=sequence
//ff:what helperNames — gen's shared package-level helper identifiers (mirror of gen.HelperNames)
package validate

// helperNames mirrors gen.HelperNames: every shared tangl* helper function
// gen may write into a generated file.
func helperNames() []string {
	return []string{
		"tanglCompareVal", "tanglCtxVal", "tanglSpecVal", "tanglWalk", "tanglField",
		"tanglAnd", "tanglOr", "tanglNot", "tanglAny", "tanglHolds", "tanglCaseVerdict",
	}
}
