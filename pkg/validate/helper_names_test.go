//ff:func feature=tangl type=util control=sequence
//ff:what TestHelperNames — the eleven tangl* helpers gen may emit
package validate

import "testing"

func TestHelperNames(t *testing.T) {
	got := helperNames()
	if len(got) != 11 || got[0] != "tanglCompareVal" || got[10] != "tanglCaseVerdict" {
		t.Fatalf("got %v", got)
	}
}
