package emit_test

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// BOUNDED-BY-DEFAULT MUST NOT BE VACUOUS INSIDE A MULTI-RESULT CONTINUATION.
//
// `evalR` met an application whose operator is itself an application, did not
// recognise it, and returned ⊤ WITHOUT WALKING THE BODY — so the interval pass
// never entered any code written after a host call with several results, which
// is how every program that opens a file is written. The identical unbounded
// multiplication was REFUSED in an ordinary function and ACCEPTED silently in a
// continuation.
//
// Same failure mode as bigrep-2026-09-02's, which found bounded-by-default
// "enforced on three targets and vacuous on the fourth" — arriving at a
// CONSTRUCT this time instead of at a target. Found by writing a tool
// (jsonfmt-2026-09-07), one day after the construct shipped. Staged by the
// compiler that ships (decideSrc), the file read by the library's `os.ReadFile`.
func TestBoundedByDefaultReachesIntoAContinuation(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	// The same loop, once directly and once under `os.ReadFile`'s continuation.
	// `a * n` on an unbounded `n` cannot be proven in the word either way.
	loop := func(n string) string {
		return "loop a = 1, k = 0 { k >= 40 -> a; else -> again(a * " + n + ", k + 1) }"
	}
	for _, c := range []struct{ what, src string }{
		{"directly", "fn f(n ∈ Int) (Int) { " + loop("n") + " }"},
		{"in a continuation", "use os\nuse result\nfn f() (Int) {\n    case os.ReadFile(\"f\") { result.'err(k) -> 0; result.'ok(b) -> " +
			loop("len(b)") + " }\n}"},
	} {
		rep := decideSrc(t, tg, c.src, "f")
		if rep.Ops == 0 {
			t.Fatalf("%s: NOTHING WAS COUNTED. The walk never reached the "+
				"arithmetic, so ADR 0019 is vacuous here and any program "+
				"written in this shape is unchecked.", c.what)
		}
		if rep.Proven == rep.Ops {
			t.Errorf("%s: %d of %d proven; an unbounded multiply must not be",
				c.what, rep.Proven, rep.Ops)
		}
	}
}
