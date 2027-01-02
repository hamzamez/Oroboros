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
	for _, c := range []struct{ src, says string }{{adds, "t = array { 0 }, i = 1, s = 0"}, {rare, "d = "}, {named, "n = "}} {
		said, n := asked(c.src)
		if n != 0 {
			t.Errorf("a proof of what is false was sought %d times:\n%s", n, said)
		}
		if _, at, _ := strings.Cut(said, "false at: "); !strings.Contains(at, c.says) {
			t.Errorf("the refusal does not say %q: %s", c.says, said)
		}
	}
	// AND WHAT IS KNOWN IS SAID OF THE SAME VALUES: `lo < hi` was of the round before, beside `lo = 3, hi = 3` of the next
	const halves = `use io
export fn find(a ∈ Array(Int), t ∈ Int) (r ∈ Int) where 0 < len(a) && len(a) <= 1000000 ensure r <= len(a) {
    loop lo = 0, hi = len(a) invariant 0 <= lo && lo <= hi && hi <= len(a) && (hi == len(a) || t < a[hi]) {
        lo >= hi -> lo
        a[lo] < t -> again(lo + 1, hi)
        else -> again(lo, hi - 1)
    }
}
export fn main() { io.print_int(find(array { 1, 3, 5, 8 }, 5)) }
`
	round := func() string { said, _ := asked(halves); return said }
	if said := round(); strings.Contains(said, "lo < hi") || !strings.Contains(said, "false at: a = array { ") {
		t.Errorf("what is known is of the round before: %s", said)
	}
	// AND WHICH ROUND IT IS, where the claim itself names no variable of the loop: the table's entry has no name here
	const entries = `use io
fn tally(t) { var h := array { 0 : _ ∈ 0..9 }; loop i = 0 { i >= len(t) -> h; else -> { h[t[i]] := h[t[i]] + 1; again(i + 1) } } }
export fn main() { h = tally(array { 3, 1, 4, 10, 5 }); io.print_int(h[5]) }
`
	which := func() string { said, _ := asked(entries); return said }
	if said := which(); !strings.Contains(said, "is false here\n  false at: i = 3") {
		t.Errorf("which round it is is not said: %s", said)
	}
	// AND A TABLE OF TEXTS IS SAID BY ITS LENGTH: a run has a number for each, and the refusal wrote `names = array { 2, 2, 2 }`
	const texts = `fn last(t ∈ Array(Int)) (Int) where len(t) > 0 { t[len(t) - 1] }
export fn pick(names ∈ Array(String), order ∈ Array(Int)) (String) where len(order) > 0 { p = last(order)
    names[p] }
`
	text := func() string { said, _ := asked(texts); return said }
	if said := text(); !strings.Contains(said, "false at: len(names) = ") || strings.Contains(said, "names = array") {
		t.Errorf("a table of texts is not said by its length: %s", said)
	}
	if !planted.Due(t) {
		return
	}
	func() {
		ir.PlantTextsSaidAsNumbers = true
		defer func() { ir.PlantTextsSaidAsNumbers = false }()
		if said := text(); !strings.Contains(said, "names = array { ") {
			t.Errorf("the fault does not write it as numbers: %s", said)
		}
	}()
	func() {
		ir.PlantRoundUnsaid = true
		defer func() { ir.PlantRoundUnsaid = false }()
		if said := which(); strings.Contains(said, "is false here\n  false at: i = 3") {
			t.Errorf("the fault says the round: %s", said)
		}
	}()
	func() {
		ir.PlantClaimsUnrun = true
		defer func() { ir.PlantClaimsUnrun = false }()
		if said, n := asked(adds); n == 0 {
			t.Errorf("no claim is run, and no proof is sought: %s", said)
		}
	}()
	func() {
		ir.PlantNameOfTwo = true
		defer func() { ir.PlantNameOfTwo = false }()
		if said := round(); !strings.Contains(said, "lo < hi") {
			t.Errorf("a name is of two values, and the other is not said: %s", said)
		}
	}()
	func() {
		ir.PlantConstantsGuessed = true
		defer func() { ir.PlantConstantsGuessed = false }()
		// in an entry point, whose invariants no run of its definition asks first (ADR 0333)
		const constants = "use io\nexport fn main() {\n    t = array { 1, 0, 0, 5 }\n" +
			"    io.print_int(loop i = 0, s = 0 invariant 0 <= i && i <= len(t) && s >= i { i >= len(t) -> s; else -> again(i + 1, s + t[i]) })\n}\n"
		if said, n := asked(constants); n == 0 {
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

// A RUN SAYS NOTHING OF WHAT IT CANNOT CHECK: that something is so of every integer it can only try at some, so what it is given may not keep it; the claim that follows is true.
func TestARunSaysNothingOfWhatItCannotCheck(t *testing.T) {
	const src = "export fn f(n ∈ Int) (r ∈ Int) where (∀ k ∈ Int : k != 4 || n <= k + 1) ensure r <= 5 { n }\n"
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
	const whole = "export fn f(n ∈ Nat, q ∈ Int) (r ∈ Int) where n == 7 * q ensure 7 * r >= 0 { q }\n"
	if err := logicGen(t, whole); err != nil {
		t.Fatal(err)
	}
	// what a function of the program answers, where it is not run, is drawn by what is proven of it
	const day = "fn odd(t ∈ Array(0..9)) (r ∈ 0..1000, k ∈ 0..2000) ensure r < k { loop i = 0, s = 0 { i >= len(t) -> (s, 2 * s + 1 - s); else -> again(i + 1, (s + t[i] * 3) mod 900) } }\n" +
		"fn small(n ∈ Int, k ∈ Int) (Int) where n < k { k - n }\nexport fn f(t ∈ Array(0..9)) (Int) { (r, k) = odd(t); small(r, k) }\n"
	from := eval.CloseFrom
	eval.CloseFrom = 1
	defer func() { eval.CloseFrom = from }()
	if err := logicGen(t, day); err != nil {
		t.Fatal(err)
	}
	// Each fault makes up a run that is none of the program's. The prover knows its values cannot be, and the run is nothing; where it is not asked, a claim that is proven is called false.
	for _, c := range []struct {
		what, src string
		p         *bool
		known     bool // to the prover, whose own values they are not
	}{
		{"a function in a claim is made up", bits, &ir.PlantSymbolsMadeUp, true},
		{"an unknown is given a value outside its set", whole, &ir.PlantSettledOutside, true},
		{"what a run cannot check is believed", src, &ir.PlantUnsaidBelieved, false},
		{"what is proven of an answer is not read", day, &ir.PlantProvenElsewhereUnread, true},
	} {
		func() {
			*c.p = true
			defer func() { *c.p, ir.PlantUnmetRefuses = false, false }()
			if err := logicGen(t, c.src); c.known && err != nil {
				t.Errorf("%s, and the prover is not asked whether it can be: %v", c.what, err)
			}
			ir.PlantUnmetRefuses = true
			if err := logicGen(t, c.src); err == nil || !strings.Contains(err.Error(), "and a run is false at") {
				t.Errorf("%s, and nothing is found: %v", c.what, err)
			}
		}()
	}
}

// A LAW THAT A GIVEN FUNCTION BREAKS IS REFUSED AS THAT LAW, and not as what rests on it further on.
func TestALawIsRefusedAsTheLaw(t *testing.T) {
	const src = "fn sum(t ∈ Array(0..9), op ∈ fn(x ∈ Int, y ∈ Int) (Int) pure) (r ∈ Int) where len(t) == 3 {\n" +
		"    assert ∀ x ∈ Int : ∀ y ∈ Int : op(x, y) == op(y, x)\n    assert op(t[0], 5) == op(5, t[0])\n    op(t[0], t[1])\n}\n" +
		"export fn f(t ∈ Array(0..9)) (Int) where len(t) == 3 { sum(t, fn(x, y) { x - y }) }\n"
	logicAsk(t, []logicCase{{"a difference", src, "∀ x"}})
	logicPlanted(t, &ir.PlantBrokenLawUnsaid, "nothing said of a law that is broken", src, "op")
}
