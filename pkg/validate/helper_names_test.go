//ff:func feature=tangl type=util control=sequence
//ff:what TestHelperNames — the eleven tangl* helpers gen may emit
package validate

import "testing"

func TestHelperNames(t *testing.T) {
	got := helperNames()
	if len(got) != 1 || got[0] != "tanglCaseVerdict" {
		t.Fatalf("got %v", got)
	}
}
