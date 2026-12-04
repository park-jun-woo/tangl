//ff:func feature=tangl type=util control=sequence
//ff:what TestChainNames — names recovered from the first n-1 edges; unknown endpoints error
package stream

import (
	"reflect"
	"testing"

	"github.com/geul-org/gogeul/pkg/toulmin"
)

// TestChainNames recovers a, b, c from a three-name expansion and rejects an
// unknown head and an unknown later name.
func TestChainNames(t *testing.T) {
	d := newDec(testWire)
	d.nodeName[1], d.nodeName[2], d.nodeName[3] = "a", "b", "c"
	rel := []toulmin.EdgePacket{{Src: 1, DstTID: 2}, {Src: 1, DstTID: 3}, {Src: 2, DstTID: 3}}
	got, err := chainNames(d, rel, 3)
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("chainNames = %v, %v", got, err)
	}
	if _, err := chainNames(d, []toulmin.EdgePacket{{Src: 9, DstTID: 2}, {Src: 9, DstTID: 3}}, 3); err == nil {
		t.Error("unknown head: want error")
	}
	if _, err := chainNames(d, []toulmin.EdgePacket{{Src: 1, DstTID: 2}, {Src: 1, DstTID: 9}}, 3); err == nil {
		t.Error("unknown later name: want error")
	}
}
