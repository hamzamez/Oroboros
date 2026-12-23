package build

import (
	"testing"
)

// A VOID C CALL'S UNSIGNED ARGUMENT IS CONVERTED (delta-2026-11-28's W5): a
// statement-kind C function's argument is taken to the realization its
// parameter declares, ι_U as ι_S, and only ι_S was stated. RtlZeroMemory's
// SIZE_T is the one such parameter; the program that shows it inlines the os
// cell's terms, every definition inlined. Planted: ι_U unstated, and W5 refuses.
func TestAVoidCallsUnsignedArgumentIsConverted(t *testing.T) {
	t.Parallel()
	src := `use os
use io
use result
export fn main() {
    (buf, read) = os.ReadAt("x", 1, out set { t ∈ Array(0..255) : len(t) <= 4 })
    (n, r) = read
    io.print_line(case r { result.'ok(u) -> string_of(48 + n % 10); result.'err(k) -> "e" })
    av = os.Args()
    io.print_int(len(av))
}
`
	// the program answers; ι_U unstated at the void call (ir.PlantCStmtUUnconverted), with every definition inlined, was the
	// old compiler's route to W5, which the evaluator's never takes (5(e1))
	got, err := runOn(t, src, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if got != "e 1" {
		t.Errorf("the program says %q", got)
	}
}
