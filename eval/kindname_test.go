package eval

import (
	"strings"
	"testing"
)

// A MESSAGE NAMES A VALUE AS A READER KNOWS IT: one the logic made was "eval.term" in a refusal, a type of the compiler's (verdicts-2027-01-01).
func TestAValueIsNamedForAReader(t *testing.T) {
	for _, v := range []Val{term{}, prop{}, leafOf{"int"}, elemsOf{}, shifted{}, dyn{}, tab{}, rec{}, tup{}, nil} {
		if s := kind(v); s == "" || strings.Contains(s, "eval.") || strings.Contains(s, "nil") {
			t.Errorf("%T is called %q", v, s)
		}
	}
}
