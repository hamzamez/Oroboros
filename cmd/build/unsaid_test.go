package build

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION UNSAID IS KEPT (ADR 0268 item 3): flag.Func's declaration says nothing of the function it is given, so what the function writes is a place of the program's that lives as long as the
// program, and each call of it finds what the last one left. Planted: emit.PlantUnsaidGivenBack takes silence for `ensure fn' ↦ _`, as before, and the calls after the first count for nothing.
func TestAFunctionUnsaidIsKept(t *testing.T) {
	planted.Beside(t)
	const src = `use go
use go/flag
use go/flag/FlagSet
use go/fmt
export fn main() {
    var n := 0
    f = flag.NewFlagSet("p", 0)
    FlagSet.Func(f, "a", "", fn(s) { n := (n + 1) mod 100; 'none })
    ignore(FlagSet.Parse(f, array { "-a", "x", "-a", "y" }))
    fmt.Println(n)
}
`
	if out, err := runWith(t, "", src); err != nil || out != "2" {
		t.Errorf("two calls after the one that gave the function: %q, %v; want 2", out, err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantUnsaidGivenBack = true
	defer func() { emit.PlantUnsaidGivenBack = false }()
	if out, err := runWith(t, "", src); err == nil && out == "2" {
		t.Error("PlantUnsaidGivenBack: the program still counts both, so this test cannot see the rule")
	} else {
		t.Logf("planted: %q, %v", out, err)
	}
}
