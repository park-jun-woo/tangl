//ff:func feature=cli type=command control=sequence
//ff:what TestRootArgs — rootArgs accepts no args and reports any arg as an unknown-command usageError
package tanglcli

import (
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestRootArgs(t *testing.T) {
	cmd := &cobra.Command{Use: "tangl"}
	if err := rootArgs(cmd, nil); err != nil {
		t.Fatalf("no args: %v", err)
	}
	err := rootArgs(cmd, []string{"frob"})
	var ue *usageError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want *usageError", err, err)
	}
	if !strings.Contains(err.Error(), `unknown command "frob" for "tangl"`) {
		t.Errorf("message = %q", err.Error())
	}
}
