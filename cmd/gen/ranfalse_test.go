package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FALSE CLAIM IS RUN BEFORE ITS PROOF IS SOUGHT, and refused with the values it is false at (runfalse-2026-12-29).
func TestAFalseClaimIsRunFirst(t *testing.T) {
	const adds = `use io
fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r >= len(t) {
    loop i = 0, s = 0 invariant 0 <= i && i <= len(t) && s >= i { i >= len(t) -> s; else -> again(i + 1, s + t[i]) }
}
export fn main() { io.print_int(total(array { 1, 0, 0, 5 })) }
`
	// one input in 366 is wrong, which the first runs, of few numbers and small, do not meet
	const rare = "export fn day(d ∈ 0..100000) (r ∈ 0..400) ensure r == d % 366 { if d % 366 == 200 { 199 } else { d % 366 } }\n"
	const named = "export fn half(n ∈ 0..1000000) (r ∈ Int) ensure r + r == n { n / 2 }\n"
	asked := func(src string) (string, int) {
		t.Helper()
		from := ir.Searches.Get() + ir.SearchesWide.Get()
		err := logicGen(t, src)
		if err == nil {
			t.Fatalf("a false claim is accepted:\n%s", src)
		}
		return err.Error(), ir.Searches.Get() + ir.SearchesWide.Get() - from
	}
	for _, c := range []struct{ src, says string }{{adds, "s = 1"}, {rare, "d = "}, {named, "n = "}} {
		said, n := asked(c.src)
		if n != 0 {
			t.Errorf("a proof of what is false was sought %d times:\n%s", n, said)
		}
		if _, at, _ := strings.Cut(said, "false at: "); !strings.Contains(at, c.says) {
			t.Errorf("the refusal does not say %q: %s", c.says, said)
		}
	}
	if !planted.Due(t) {
		return
	}
	func() {
		ir.PlantClaimsUnrun = true
		defer func() { ir.PlantClaimsUnrun = false }()
		if said, n := asked(adds); n == 0 {
			t.Errorf("no claim is run, and no proof is sought: %s", said)
		}
	}()
	func() {
		ir.PlantConstantsGuessed = true
		defer func() { ir.PlantConstantsGuessed = false }()
		if said, n := asked(adds); n == 0 {
			t.Errorf("a table of constants is made up, and its claim is found false: %s", said)
		}
	}()
	func() {
		eval.PlantDefinitionUnnamed = true
		defer func() { eval.PlantDefinitionUnnamed = false }()
		if said, _ := asked(strings.Replace(named, "export fn half", "fn half", 1) + "export fn main() { half(4) }\n"); strings.Contains(said, "n = ") {
			t.Errorf("a definition's parameter has no name, and is said: %s", said)
		}
	}()
}

// A RUN SAYS NOTHING OF WHAT IT CANNOT CHECK: that a function given answers 5 of every integer is no question a run can ask, and none of those a run gives is so; the claim that follows is true.
func TestARunSaysNothingOfWhatItCannotCheck(t *testing.T) {
	const src = "fn at(c ∈ fn(x ∈ Int) (Int) pure) (r ∈ Int) where (∀ x ∈ Int : c(x) == 5) ensure r == 5 { c(1) }\nexport fn main() (Int) { at(fn(x) { 5 }) }\n"
	was := ir.HostsOn
	ir.HostsOn = true
	defer func() { ir.HostsOn = was }()
	if err := logicGen(t, src); err != nil {
		t.Fatal(err)
	}
	// and what a function of the language answers in a claim is computed: one made up was false of a law that is proven, and a right program was refused where the machine was slow
	const bits = "export fn low(k ∈ 0..1000) (r ∈ Int) ensure r + (k & 1) == k { k - k % 2 }\n"
	if err := logicGen(t, bits); err != nil {
		t.Fatal(err)
	}
	if !planted.Due(t) {
		return
	}
	func() {
		ir.PlantSymbolsMadeUp = true
		defer func() { ir.PlantSymbolsMadeUp = false }()
		if err := logicGen(t, bits); err == nil || !strings.Contains(err.Error(), "and a run is false at") {
			t.Errorf("a function in a claim is made up, and nothing is found: %v", err)
		}
	}()
	const whole = "use int\nexport fn f(n ∈ 0..1000) (r ∈ Int) ensure r == n { assert int.only(n, 7, n / 7, n % 7); n }\n"
	if err := logicGen(t, whole); err != nil {
		t.Fatal(err)
	}
	func() {
		ir.PlantSettledOutside = true
		defer func() { ir.PlantSettledOutside = false }()
		if err := logicGen(t, whole); err == nil || !strings.Contains(err.Error(), "and a run is false at") {
			t.Errorf("an unknown is given a value outside its set, and nothing is found: %v", err)
		}
	}()
	ir.PlantUnsaidBelieved = true
	defer func() { ir.PlantUnsaidBelieved = false }()
	if err := logicGen(t, src); err == nil || !strings.Contains(err.Error(), "and a run is false at") {
		t.Errorf("what a run cannot check is believed, and nothing is found: %v", err)
	}
}
