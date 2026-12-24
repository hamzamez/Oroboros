package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A RESULT BESIDE A VARIANT IS CLAIMED (readerat-2026-12-24): `(n ∈ 0..2^63-1, r ∈ result.Result((), error))` is a claim of n as `0..2^63-1` alone is, and the sum it is proven of is held in a word.
func TestAResultBesideAVariantIsClaimed(t *testing.T) {
	const src = `use go/errors
use go/os
use go/os/File
use result
fn min(a, b) { if a < b { a } else { b } }
fn sofar(f ∈ os.File, p ∈ Array(0..255) inout) (n ∈ 0..2^63-1, r ∈ result.Result((), error)) {
    loop n = 0 {
        n >= len(p) -> (n, result.'ok(()))
        else -> {
            last = min(len(p), n + 7)
            (got, r) = File.ReadAt(f, p[n:last], n)
            case r { result.'ok(_) -> again(last); result.'err(e) -> (n + got, result.'err(e)) }
        }
    }
}
export fn f(g ∈ os.File, p ∈ Array(0..255) inout) (Int) { (n, r) = sofar(g, p); ignore(r); n }
`
	if code, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil || strings.Contains(code, "big.") {
		t.Errorf("want it in a word, got %v\n%s", err, code)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantResultBesideVariant = true
	code, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
	eval.PlantResultBesideVariant = false
	if err == nil && !strings.Contains(code, "big.") {
		t.Error("PlantResultBesideVariant: held in a word all the same, so this test cannot see the claim")
	}
}
