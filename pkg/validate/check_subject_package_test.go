//ff:func feature=tangl type=validator control=iteration dimension=1
//ff:what TestCheckSubjectPackage — keyword and main package names rejected, others accepted
package validate

import (
	"testing"

	"github.com/park-jun-woo/tangl/pkg/ast"
)

func TestCheckSubjectPackage(t *testing.T) {
	for subject, n := range map[string]int{"type": 1, "main": 1, "order": 0, "출금": 0} {
		if errs := checkSubjectPackage(&ast.Document{Subject: subject}); len(errs) != n {
			t.Errorf("subject %q: got %v", subject, errs)
		}
	}
}
