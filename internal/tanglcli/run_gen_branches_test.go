//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestRunGenBranches — gen fails on load, validation, generation and out-flag errors
package tanglcli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestRunGenBranches covers runGen's reachable error branches — a missing file,
// a document that fails validation, a valid document gen refuses (a
// non-positive Internal interval) and a command without an "out" flag. (The
// alias-checking branch is not reachable from a .geul: the stream refuses an
// alias-qualified checking reference.)
func TestRunGenBranches(t *testing.T) {
	zero := encodeMD(t, t.TempDir(), "tick", "## tangl:Subject\n- this document is `tick`\n\n"+
		"## tangl:Cases\n- in case of `c`\n  1. `a` is a general rule\n\n"+
		"## tangl:Internal\n- every 0s\n  1. run `c`\n")
	bad := filepath.Join(t.TempDir(), "bad.geul")
	saveTangeul(t, bad, buildLintErrorDoc())
	judge := filepath.Join(t.TempDir(), "transfer.geul")
	saveTangeul(t, judge, buildJudgeTransferDoc())
	run := func(cmd *cobra.Command, path string) error {
		cmd.SetOut(&bytes.Buffer{})
		return runGen(cmd, []string{path})
	}
	for _, tt := range []struct{ name, path, want string }{
		{"load", filepath.Join(t.TempDir(), "none.geul"), "no such file"},
		{"validate", bad, `undo when "n2" has no preceding do`},
		{"generate", zero, `interval "0s" must be positive`},
	} {
		if err := run(NewGenCmd(), tt.path); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
	if err := run(&cobra.Command{}, judge); err == nil || !strings.Contains(err.Error(), "out") {
		t.Errorf("out flag: err = %v, want the undefined 'out' flag error", err)
	}
}
