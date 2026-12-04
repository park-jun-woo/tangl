//ff:func feature=tangl type=validator control=sequence
//ff:what TestValidate — nil for a clean document, every violation joined otherwise
package validate

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestValidate(t *testing.T) {
	clean := &ast.Document{Subject: "t", Cases: []ast.Case{{Name: "c", Nodes: []ast.Node{{Name: "a"}}}}}
	if err := Validate(clean); err != nil {
		t.Fatalf("clean: %v", err)
	}
	bad := &ast.Document{Path: "x.geul", Subject: "", Cases: []ast.Case{{Name: "c"}, {Name: "c"}}}
	err := Validate(bad)
	if err == nil || !strings.Contains(err.Error(), `Subject "" is empty`) || !strings.Contains(err.Error(), `duplicate case name "c"`) {
		t.Fatalf("got %v", err)
	}
}
