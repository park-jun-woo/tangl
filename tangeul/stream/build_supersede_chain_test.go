//ff:func feature=tangl type=util control=iteration dimension=1
//ff:what TestBuildSupersedeChain — a full expansion rebuilds the chain; malformed runs are errors
package stream

import (
	"reflect"
	"testing"

	"github.com/geul-org/gogeul/pkg/toulmin"

	"github.com/park-jun-woo/tangl/ast"
)

// TestBuildSupersedeChain rebuilds a three-name chain into the open case and
// rejects a non-triangular edge count, a non-supersede run, a run outside a
// case, an unknown endpoint, and a run that is not the canonical expansion.
func TestBuildSupersedeChain(t *testing.T) {
	sup := toulmin.PropSupersedes
	good := []toulmin.EdgePacket{{Prop: sup, Src: 1, DstTID: 2}, {Prop: sup, Src: 1, DstTID: 3}, {Prop: sup, Src: 2, DstTID: 3}}
	rows := []struct {
		name    string
		curCase int
		rel     []toulmin.EdgePacket
		wantErr bool
	}{
		{"chain", 0, good, false},
		{"two edges", 0, good[:2], true},
		{"not supersedes", 0, []toulmin.EdgePacket{{Prop: toulmin.PropAttacks}, {}, {}}, true},
		{"outside case", -1, good, true},
		{"unknown endpoint", 0, []toulmin.EdgePacket{{Prop: sup, Src: 9, DstTID: 2}, {Prop: sup, Src: 9, DstTID: 3}, {Prop: sup, Src: 2, DstTID: 3}}, true},
		{"wrong pair", 0, []toulmin.EdgePacket{good[0], good[1], {Prop: sup, Src: 3, DstTID: 2}}, true},
		{"unknown later endpoint", 0, []toulmin.EdgePacket{good[0], good[1], {Prop: sup, Src: 2, DstTID: 9}}, true},
		{"later non-supersede", 0, []toulmin.EdgePacket{good[0], good[1], {Prop: toulmin.PropAttacks, Src: 2, DstTID: 3}}, true},
	}
	for _, r := range rows {
		d := newDec(testWire)
		d.ast.Cases = []ast.Case{{Name: "c", Supersedes: []ast.Supersede{{Superseder: "x", Superseded: "y"}}}}
		d.curCase = r.curCase
		d.nodeName[1], d.nodeName[2], d.nodeName[3] = "a", "b", "c"
		ref, err := buildSupersedeChain(d, r.rel)
		if r.wantErr && err == nil {
			t.Errorf("%s: want error", r.name)
		}
		if r.wantErr {
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", r.name, err)
		}
		if !reflect.DeepEqual(ref.Path, []int{0, 4, 1}) {
			t.Errorf("%s: ref = %+v, want path [0 4 1]", r.name, ref)
		}
		if got, want := d.ast.Cases[0].Supersedes[1:], expandChain([]string{"a", "b", "c"}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: supersedes = %+v, want %+v", r.name, got, want)
		}
	}
}
