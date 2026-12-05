//ff:func feature=tangl type=codegen control=iteration dimension=1
//ff:what TestHelperImports — each helper flag gates exactly the imports its helper code uses
package gen

import (
	"reflect"
	"testing"
)

func TestHelperImports(t *testing.T) {
	const tm = "github.com/park-jun-woo/toulmin/go/pkg/toulmin"
	cases := []struct {
		f    genFlags
		want []string
	}{
		{genFlags{}, nil},
		{genFlags{NeedsAnd: true, NeedsOr: true, NeedsNot: true}, nil},
		{genFlags{NeedsCaseHelper: true}, []string{tm}},
		{genFlags{NeedsCtxVal: true}, []string{tm}},
		{genFlags{NeedsSpecVal: true}, []string{tm}},
		{genFlags{NeedsHolds: true}, []string{tm}},
		{genFlags{NeedsAny: true}, []string{tm, "reflect"}},
		{genFlags{NeedsWalk: true}, []string{"reflect", "strings"}},
		{genFlags{NeedsCompareVal: true}, []string{"fmt", "strconv", "strings"}},
	}
	for _, c := range cases {
		var got []string
		for _, s := range helperImports(c.f) {
			got = append(got, s.Path)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("helperImports(%+v) = %v, want %v", c.f, got, c.want)
		}
	}
}
