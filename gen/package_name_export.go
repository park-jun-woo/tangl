//ff:func feature=tangl type=codegen control=sequence
//ff:what PackageName — exported packageName, the Go package clause gen derives from the Subject
package gen

// PackageName is packageName exported for validate: the Go package name gen
// writes for a tangl:Subject value.
func PackageName(subject string) string {
	return packageName(subject)
}
