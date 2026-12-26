package staged

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// typesOfSubs are the types of the differences src takes, in its text for Go.
func typesOfSubs(t *testing.T, src string) string {
	t.Helper()
	var tg *emit.Target
	fs, err := staged(t, "go", src, func(x *emit.Target) func() { tg = x; return func() {} })
	if err != nil {
		return err.Error()
	}
	out := ""
	for _, f := range fs {
		if err := ir.ToP(tg, f); err != nil {
			return err.Error()
		}
		f.Walk(func(r *ir.Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == ir.OSub {
					out += f.Types[s.Res[0]] + ";"
				}
			}
		})
	}
	return out
}

func saysOfSubs(t *testing.T, src, want string, fault *bool, without string) {
	t.Helper()
	if got := typesOfSubs(t, src); got != want {
		t.Errorf("%s; want %s, of\n%s", got, want, src)
	}
	if !planted.Due(t) {
		return
	}
	*fault = true
	defer func() { *fault = false }()
	if got := typesOfSubs(t, src); got != without {
		t.Errorf("with the fault %s; want %s, of\n%s", got, without, src)
	}
}

// A DIFFERENCE IS OF THE VALUES THEMSELVES, whatever they are called. n is b in `part`, whose set it is in, under a test of it, and `a <= n` was said of n and read of b.
func TestADifferenceIsOfTheValuesThemselves(t *testing.T) {
	saysOfSubs(t, `fn part(src ∈ Array(0..127), a ∈ Nat, b ∈ Nat) (Int) where a <= b && b <= len(src) { b - a }
export fn f(src ∈ Array(0..127), a ∈ 0..100, n ∈ 0..100) (Int) where a <= n { if n <= len(src) { part(src, a, n) } else { 0 } }
`, "int 0 100;", &ir.PlantAscribedApart, "int -100 100;")
}

// WHAT IS PROVEN OF A VALUE IS KNOWN OF IT, where every run that makes the value comes to the claim.
func TestWhatIsProvenOfAValueIsKnownOfIt(t *testing.T) {
	// the prover's, of the two tables: the intervals know nothing of it
	saysOfSubs(t, `export fn g(src ∈ Array(0..127), from ∈ Array(0..309), upto ∈ Array(0..309)) (String)
    where len(from) == len(upto) && len(from) >= 1 && len(src) >= 309 && (∀ i ∈ 0..len(from)-1 : from[i] <= upto[i]) { ascii(src, from[0], upto[0] - from[0]) }
`, "int 0 309;", &ir.PlantClaimNotOfItsMaker, "int -309 309;")
	// and not of one made before the run may end: below 0 the program says so, and x was below 0 there
	saysOfSubs(t, `export fn f(a ∈ Array(0..9), b ∈ Array(0..9)) (Int) where len(a) > 0 && len(b) > 0 {
    x = a[0] - b[0]
    ignore(if x < 0 { abandon("below") } else { 1 })
    assert x >= 0
    x
}
`, "int -9 9;", &ir.PlantClaimOfEarlierMaker, "int 0 9;")
}
