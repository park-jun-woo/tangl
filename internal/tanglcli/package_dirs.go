//ff:func feature=cli type=command control=sequence
//ff:what packageDirs — the TANGL package directories under root that tangl check and tangl gen walk (.tgignore applied)
package tanglcli

// packageDirs returns the TANGL package directories under root that
// walkPackages keeps — those .tgignore does not leave out.
func packageDirs(root string) []string {
	kept, _ := walkPackages(root)
	return kept
}
