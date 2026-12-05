//ff:func feature=cli type=command control=sequence
//ff:what TestReportCheck — reportCheck prints "ok" with no error (warnings on stderr) and returns the sorted, located lines as the error otherwise
package tanglcli

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/diag"
)

// TestReportCheck covers every branch of reportCheck: no diagnostics prints
// "ok" and nothing on stderr; warnings only are printed to stderr and "ok"
// to stdout; an error diagnostic returns every line (sorted by path, columns
// located) as the error; a Funcs error alone also fails, after the
// diagnostic lines.
func TestReportCheck(t *testing.T) {
	run := func(diags diag.List, funcErrs []error) (string, string, error) {
		cmd := NewCheckCmd()
		var out, errOut bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		err := reportCheck(cmd, diags, funcErrs)
		return out.String(), errOut.String(), err
	}
	dir := t.TempDir()
	md := filepath.Join(dir, "a.md")
	writeCheckFile(t, md, "# a\n\n- item\n")

	if out, errOut, err := run(nil, nil); err != nil || out != "ok\n" || errOut != "" {
		t.Errorf("none: %q, %q, %v", out, errOut, err)
	}

	warn := diag.Warnf(diag.CodePackageDirName, md, 3, "w")
	if out, errOut, err := run(diag.List{warn}, nil); err != nil || out != "ok\n" || errOut != md+":3:3: TGL-005 warning: w\n" {
		t.Errorf("warning: %q, %q, %v", out, errOut, err)
	}

	zero := filepath.Join(dir, "0.md")
	errDiag := diag.Errorf(diag.CodeCycle, zero, 2, "e")
	out, errOut, err := run(diag.List{warn, errDiag}, nil)
	want := zero + ":2:0: TGV-027 error: e\n" + md + ":3:3: TGL-005 warning: w"
	if err == nil || err.Error() != want || out != "" || errOut != "" {
		t.Errorf("error: %q, %q, %v, want error %q", out, errOut, err, want)
	}

	out, _, err = run(diag.List{warn}, []error{errors.New("a.md:3: no Funcs")})
	if err == nil || err.Error() != md+":3:3: TGL-005 warning: w\na.md:3: no Funcs" || out != "" {
		t.Errorf("funcs: %q, %v", out, err)
	}
}
