//ff:func feature=tangl type=parser control=sequence
//ff:what TestCheckRequiredSections — missing Subject, missing Cases, empty Cases, and the success path
package parser

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCheckRequiredSections(t *testing.T) {
	subj := section{Name: "Subject", HeaderLine: 1}
	cases := section{Name: "Cases", HeaderLine: 4}
	full := &ast.Document{Cases: []ast.Case{{Name: "c"}}}
	if err := checkRequiredSections(full, []section{subj, cases}, "f.md"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := checkRequiredSections(full, []section{cases}, "f.md"); err == nil || !strings.Contains(err.Error(), "f.md:1: tangl:Subject section is required") {
		t.Fatalf("expected missing Subject, got %v", err)
	}
	if err := checkRequiredSections(full, []section{subj}, "f.md"); err == nil || !strings.Contains(err.Error(), "f.md:1: tangl:Cases section is required") {
		t.Fatalf("expected missing Cases, got %v", err)
	}
	if err := checkRequiredSections(&ast.Document{}, []section{subj, cases}, "f.md"); err == nil || !strings.Contains(err.Error(), "f.md:4: tangl:Cases requires at least one") {
		t.Fatalf("expected empty Cases at line 4, got %v", err)
	}
}
