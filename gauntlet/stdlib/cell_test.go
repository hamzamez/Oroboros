package stdlib

import (
	"math"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A CELL IS THE POINTER TO ITS VALUE (writtenCell): time's UnmarshalText over `self ∈ Time inout` agrees with Go's method on *Time, and a cell of another type, a cell of a type that is
// itself a pointer, *time.Location, against either pointer, and a Time by value, whose write would be lost, are each refused. Under PlantCellAnyType the cells
// pass, so the rule is not vacuous.
func TestACellIsThePointerToItsValue(t *testing.T) {
	word := core.Word{Lo: math.MinInt64, Hi: math.MaxInt64}
	spelled := func(ty string) string {
		if s, ok := map[string]string{"go/time.Time": "time.Time", "go/uuid.UUID": "uuid.UUID", "go/time.Location": "*time.Location"}[ty]; ok {
			return s
		}
		return ty
	}
	ask := func(hand, host string) error {
		p := emit.Prim{Form: "%s.UnmarshalText(%s)", Import: "time", Kind: "expr", Result: "error"}
		h, g := p, p
		h.Args, g.Args = []string{hand, "array int 0 255"}, []string{host, "array int 0 255"}
		return agreeOne(word, "UnmarshalText", h, g, spelled, func(t string) string { return t }, nil)
	}
	if err := ask("cell go/time.Time", "*time.Time"); err != nil {
		t.Errorf("a cell of a Time against Go's *Time: %v", err)
	}
	bad := [][2]string{{"cell go/uuid.UUID", "*time.Time"}, {"cell go/time.Location", "*time.Location"}, {"cell go/time.Location", "**time.Location"}, {"go/time.Time", "*time.Time"}, {"cell go/time.Time", "time.Time"}}
	for _, c := range bad {
		if err := ask(c[0], c[1]); err == nil || !strings.Contains(err.Error(), "argument 1 is") {
			t.Errorf("%s by hand for the host's %s: %v, want it refused by its argument", c[0], c[1], err)
		}
	}
	PlantCellAnyType = true
	defer func() { PlantCellAnyType = false }()
	for _, c := range bad[:3] {
		if err := ask(c[0], c[1]); err != nil {
			t.Errorf("with any cell taken, %s for %s: %v", c[0], c[1], err)
		}
	}
}
