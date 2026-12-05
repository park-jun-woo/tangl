//ff:func feature=cli type=command control=iteration dimension=1
//ff:what TestRunGenBranches — gen fails on load, validation, import resolution, generation and out-flag errors
package tanglcli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestRunGenBranches covers runGen's error branches — a missing file, a
// document that fails validation, a See naming a TANGL package directory
// outside any Go module (registry.TanglImports), a valid document gen refuses
// (a time-of-day `every` schedule, which validate only warns about) and a
// command without an "out" flag.
func TestRunGenBranches(t *testing.T) {
	zero := filepath.Join(t.TempDir(), "tick.geul")
	saveTangeul(t, zero, buildZeroTickDoc())
	bad := filepath.Join(t.TempDir(), "bad.geul")
	saveTangeul(t, bad, buildLintErrorDoc())
	judge := filepath.Join(t.TempDir(), "transfer.geul")
	saveTangeul(t, judge, buildJudgeTransferDoc())
	nomod := t.TempDir()
	saveTangeul(t, filepath.Join(nomod, "transfer.geul"), buildJudgeTransferDoc())
	if err := os.MkdirAll(filepath.Join(nomod, "bank", "core"), 0o755); err != nil {
		t.Fatal(err)
	}
	saveTangeul(t, filepath.Join(nomod, "bank", "core", "core.geul"), buildJudgeTransferDoc())
	run := func(cmd *cobra.Command, path string) error {
		cmd.SetOut(&bytes.Buffer{})
		return runGen(cmd, []string{path})
	}
	for _, tt := range []struct{ name, path, want string }{
		{"load", filepath.Join(t.TempDir(), "none.geul"), "no such file"},
		{"validate", bad, `undo when "n2" has no preceding do`},
		{"imports", filepath.Join(nomod, "transfer.geul"), "no go.mod"},
		{"generate", zero, `7:00`},
	} {
		if err := run(NewGenCmd(), tt.path); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.want)
		}
	}
	if err := run(&cobra.Command{}, judge); err == nil || !strings.Contains(err.Error(), "out") {
		t.Errorf("out flag: err = %v, want the undefined 'out' flag error", err)
	}
}
