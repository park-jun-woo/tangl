//ff:func feature=tangl type=util control=sequence
//ff:what TestPackageReadErr — the directory's error, else the first unreadable document's problem, else nil
package registry

import (
	"errors"
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

func TestPackageReadErr(t *testing.T) {
	dirErr := errors.New("denied")
	if err := packageReadErr(&tanglPackage{Err: dirErr}); err != dirErr {
		t.Fatalf("directory error: %v", err)
	}
	p := &tanglPackage{Diags: diag.List{diag.Errorf(diag.CodePackageLoad, "lib/x.md", 0, "broken")}}
	if err := packageReadErr(p); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Fatalf("document error: %v", err)
	}
	if err := packageReadErr(&tanglPackage{}); err != nil {
		t.Fatalf("readable package: %v", err)
	}
}
