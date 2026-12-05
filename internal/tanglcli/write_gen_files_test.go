//ff:func feature=cli type=command control=sequence
//ff:what TestWriteGenFiles — writeGenFiles fails on a file path that cannot be made relative to the input root
package tanglcli

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/tango"
)

// TestWriteGenFiles covers writeGenFiles's filepath.Rel error: a relative
// file path against an absolute root (tango's paths always lie under the root
// runGen passes, so only a direct call reaches it).
func TestWriteGenFiles(t *testing.T) {
	if err := writeGenFiles("/abs", t.TempDir(), []tango.File{{Path: "rel.go"}}); err == nil {
		t.Error("writeGenFiles: err = nil, want the filepath.Rel error")
	}
}
