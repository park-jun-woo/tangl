//ff:func feature=tangl type=parser control=sequence
//ff:what TestParseCondTermKo — 다음 중 group, bare boolean name, 이 아니고 negation, compare, unrecognized
package ko

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
	"github.com/park-jun-woo/tangl/pkg/codec/scan"
)

func TestParseCondTermKo(t *testing.T) {
	t.Run("EitherGroup", func(t *testing.T) {
		children := []scan.Item{
			{Text: "`a` 가 비어 있으면", No: 2},
			{Text: "또는 `b` 가 비어 있으면", No: 3},
		}
		expr, err := parseCondTermKo("다음 중", children, 1, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		either, ok := expr.(ast.Either)
		if !ok || len(either.Terms) != 1 {
			t.Fatalf("got %#v, want Either", expr)
		}
		if _, ok := either.Terms[0].(ast.Logic); !ok {
			t.Fatalf("either inner = %#v, want Logic", either.Terms[0])
		}
	})

	t.Run("BareBooleanName", func(t *testing.T) {
		expr, err := parseCondTermKo("`직원` 이면", nil, 1, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := ast.Compare{Field: "직원", Op: "equals", Value: "true"}
		if expr != want {
			t.Fatalf("got %#v, want %#v", expr, want)
		}
	})

	t.Run("BareNameNegation", func(t *testing.T) {
		expr, err := parseCondTermKo("`직원` 이 아니고", nil, 1, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		not, ok := expr.(ast.Not)
		if !ok {
			t.Fatalf("got %#v, want Not", expr)
		}
		if cmp, _ := not.Term.(ast.Compare); cmp.Field != "직원" || cmp.Op != "equals" || cmp.Value != "true" {
			t.Fatalf("inner = %#v", not.Term)
		}
	})

	t.Run("Comparison", func(t *testing.T) {
		expr, err := parseCondTermKo("`신용점수` 가 650 이상이면", nil, 1, "t.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		cmp, ok := expr.(ast.Compare)
		if !ok || cmp.Field != "신용점수" || cmp.Op != "is at least" || cmp.Value != "650" {
			t.Fatalf("got %#v", expr)
		}
	})

	t.Run("UnrecognizedAndEitherTrailer", func(t *testing.T) {
		// '다음 중' with a non-empty trailer is not an Either group.
		for _, text := range []string{"바나나", "다음 중 골라"} {
			if _, err := parseCondTermKo(text, nil, 1, "t.md"); err == nil {
				t.Errorf("expected error for %q", text)
			}
		}
	})

	t.Run("EitherGroupChildError", func(t *testing.T) {
		if _, err := parseCondTermKo("다음 중", nil, 1, "t.md"); err == nil {
			t.Fatal("expected error propagated from an empty child list")
		}
	})

	t.Run("NegationWithoutBacktick", func(t *testing.T) {
		if _, err := parseCondTermKo("직원 이 아니고", nil, 1, "t.md"); err == nil {
			t.Fatal("expected error: '아니고' suffix without a backtick-quoted field")
		}
	})

	t.Run("NegationWithTrailingText", func(t *testing.T) {
		if _, err := parseCondTermKo("`직원` 뭔가 아니고", nil, 1, "t.md"); err == nil {
			t.Fatal("expected error: text after the backtick name is not only particles")
		}
	})

	t.Run("BareNameWithTrailingText", func(t *testing.T) {
		if _, err := parseCondTermKo("`직원` 뭔가", nil, 1, "t.md"); err == nil {
			t.Fatal("expected error: text after the backtick name is not only particles")
		}
	})
	t.Run("NotListLeafAndLiteralErrors", func(t *testing.T) {
		kids := []scan.Item{{Text: "`x` 가 1 과 같으면", No: 2}, {Text: "또는 `y` 이면", No: 3}}
		if n, err := parseCondTermKo("다음이 아니면", kids, 1, "t.md"); err != nil || n.(ast.Not).Term == nil {
			t.Fatalf("not-list: %#v %v", n, err)
		}
		_, e1 := parseCondTermKo("다음이 아니면", nil, 1, "t.md")
		_, e2 := parseCondTermKo("`x` 이면", kids[1:], 1, "t.md")
		_, e3 := parseCondTermKo("`x` 가 650 만 이상이면", nil, 1, "t.md")
		if e1 == nil || e2 == nil || e3 == nil || !strings.Contains(e3.Error(), "separate word") {
			t.Errorf("want errors for empty not-list, leaf with children, stray literal word: %v | %v | %v", e1, e2, e3)
		}
	})
}
