//ff:func feature=tangl type=util control=sequence
//ff:what TestTermsNamedItems — each term labelled at the given line
package validate

import (
	"reflect"
	"testing"
)

func TestTermsNamedItems(t *testing.T) {
	if got := termsNamedItems("with term", []string{"a", "b"}, 3); !reflect.DeepEqual(got, []namedItem{{"with term", "a", 3}, {"with term", "b", 3}}) {
		t.Fatalf("got %v", got)
	}
}
