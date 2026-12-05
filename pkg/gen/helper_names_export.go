//ff:func feature=tangl type=codegen control=sequence
//ff:what HelperNames — every package-level helper identifier gen may emit into a generated file
package gen

// HelperNames lists every shared package-level helper function gen may
// write into a generated file (writeCaseHelper). Exported for validate, which
// reserves them so no tangl name can generate a colliding identifier.
func HelperNames() []string {
	return []string{"tanglCaseVerdict"}
}
