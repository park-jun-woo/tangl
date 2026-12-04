//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what toulminVersion — finds the toulmin module version a go.mod requires
package demomod

import (
	"fmt"
	"strings"
)

// toulminVersion scans go.mod text for the toulmin require line and returns
// its version.
func toulminVersion(gomod string) (string, error) {
	for _, line := range strings.Split(gomod, "\n") {
		fields := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "require "))
		if len(fields) >= 2 && fields[0] == toulminModule {
			return fields[1], nil
		}
	}
	return "", fmt.Errorf("demomod: go.mod does not require %s", toulminModule)
}
