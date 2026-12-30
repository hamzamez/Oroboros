package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OF ZEROS IS ONE WHATEVER ITS INDEX IS CALLED (core/scope.go's ofOneValue): the host's fresh memory, and no loop that writes zeros into it.
func TestAZeroTableNamesItsIndex(t *testing.T) {
	planted.Beside(t)
	of := func(value, k string) string {
		at := "t[i]"
		if value == "false" {
			at = "if t[i] { 1 } else { 0 }"
		}
		code, err := onGo(t, "export fn f(n ∈ 1..100, i ∈ 0..99) (Int) where i < n {\n    var t := array { "+value+" : "+k+" ∈ 0..n - 1 }\n    t[n - 1] := "+
			map[string]string{"0": "7", "false": "true"}[value]+"\n    "+at+"\n}\n")
		if err != nil {
			t.Fatalf("%s at %s: %v", value, k, err)
		}
		return code
	}
	for _, v := range []string{"0", "false"} {
		if named, plain := of(v, "k"), of(v, "_"); named != plain || strings.Contains(named, "for ") {
			t.Errorf("%s: with its index named the table is made otherwise:\n%s\n%s", v, named, plain)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantNamedIndexFilled = true
	defer func() { core.PlantNamedIndexFilled = false }()
	if named := of("0", "k"); !strings.Contains(named, "for ") {
		t.Errorf("with the named index a rule, zeros are to be written by a loop, so the witness can fail:\n%s", named)
	}
}
