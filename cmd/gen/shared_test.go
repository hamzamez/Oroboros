package gen

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A DEFINITION PROVEN IS TAKEN AT ITS CALLS (eval/shared.go): its claims are proven once at the unknowns of its sets, and every copy of it takes them, so what a program asks of the prover follows its source and
// not its copies. Counted in claims and not in seconds.
func TestADefinitionProvenIsTakenAtItsCalls(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	src := func(claim string, calls int) string {
		s := "fn half(n ∈ 0..1000) (r ∈ 0..500) {\n    r = n / 2\n    assert " + claim + "\n    r\n}\n" +
			"export fn f(t ∈ Array(0..500) linear, a ∈ 0..900) where len(t) == 40 {\n"
		for k := range calls {
			s += fmt.Sprintf("    t[%d] := half(a + %d)\n", k, k)
		}
		return s + "}\n"
	}
	const one, three = "2 * r <= n", "2 * r <= n\n    assert n <= 2 * r + 1\n    assert r <= n"
	// what ten calls more ask: each its argument's set and its store, which are the caller's, and its copy's body's where that is asked
	more := func(claims string) int {
		var n [2]int
		for i, calls := range []int{2, 12} {
			if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src(claims, calls)}); err != nil { // the theorem is on disk after
				t.Fatalf("%d calls: %v", calls, err)
			}
			was := ir.ProveTotal.Claims
			if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src(claims, calls)}); err != nil {
				t.Fatalf("%d calls: %v", calls, err)
			}
			n[i] = ir.ProveTotal.Claims - was
		}
		return n[1] - n[0]
	}
	if a, b := more(one), more(three); a != b {
		t.Errorf("ten calls more ask %d claims where the body asserts one thing and %d where it asserts three: the proof follows the copies", a, b)
	}
	eval.PlantProvenEachCopy = true
	a, b := more(one), more(three)
	eval.PlantProvenEachCopy = false
	if b-a != 20 {
		t.Errorf("proven at each copy, ten calls of two assertions more are to ask twenty claims more, got %d and %d", a, b)
	}
	// ONE THAT IS NOT PROVEN IS NOT TAKEN: false at n = 0, asked of each copy and refused there
	wrong := map[string]string{"p.oro": src("r > n / 3", 2)}
	if _, err := surfaceGen(t, "go", wrong); err == nil || !strings.Contains(err.Error(), "assert") {
		t.Errorf("an assertion false at 0 is accepted in a definition called twice: %v", err)
	}
	eval.PlantSharedUnproven = true
	defer func() { eval.PlantSharedUnproven = false }()
	if _, err := surfaceGen(t, "go", wrong); err != nil {
		t.Errorf("taken unproven, the false assertion is to pass, got %v", err)
	}
}

// WHAT DOES NOT STAND ALONE IS STILL ITS CALLS'. No double is 0.01, so `money` by itself has no representation, and a program compares what it gives exactly: refused at its own unknowns, it is staged at each call as
// before, and nothing is said of it.
func TestWhatDoesNotStandAloneIsItsCalls(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	src := map[string]string{"p.oro": "fn money(cents ∈ 0..10^9) { cents * 0.01 }\nexport fn dearer(a ∈ 0..10^9, b ∈ 0..10^9) (Bool) { money(a) + 0.005 < money(b) * 1.5 }\n"}
	if _, err := surfaceGen(t, "go", src); err != nil {
		t.Errorf("a comparison of two amounts is refused by its function alone: %v", err)
	}
	eval.PlantSharedClaimAsked = true
	defer func() { eval.PlantSharedClaimAsked = false }()
	if _, err := surfaceGen(t, "go", src); err == nil {
		t.Error("asked a claim its header does not make, it is to be refused, so the fault is seen")
	}
}

// A PROOF LEAVES NOTHING IN THE PROGRAM: a definition whose `var` a host's function keeps, called twice, has the two cells of its two calls and no third.
func TestAProofLeavesNothingInTheProgram(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	src := map[string]string{"p.oro": `use browser
use browser/document
use browser/EventTarget
fn up(n ∈ 0..1000 inout) () { k = n; if k < 1000 { n := k + 1 } else { () } }
fn button(id ∈ String) () {
    var n := 0
    case document.getElementById(id) { 'none -> (); 'some(e) -> EventTarget.addEventListener(e, "click", fn(v) { up(n) }) }
}
export fn main() { button("left"); button("right") }
`}
	cells := func() int {
		out, err := surfaceGen(t, "browser", src)
		if err != nil {
			t.Fatal(err)
		}
		lines := 0
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "let ") && strings.Contains(l, "ain_slot") {
				lines++
			}
		}
		return lines
	}
	if n := cells(); n != 2 {
		t.Errorf("two calls have %d cells of the program's name", n)
	}
	eval.PlantProofInTheProgram = true
	defer func() { eval.PlantProofInTheProgram = false }()
	if n := cells(); n == 2 {
		t.Error("with the proof's places the program's, a cell is to be named by the proof, so the fault is seen")
	}
}

// A CLAIMED BINDER'S ENDS ARE NO CODE'S where nothing is left to prove: `v ∈ 0..n - 1 = e` computes n - 1 for its fact alone.
func TestABindersEndsAreNoCodesWhereAllIsTaken(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	// nothing of f's own is owed: the table is each call's
	src := map[string]string{"p.oro": `fn middle(c ∈ Bool) (Int) {
    t = if c { alloc(array { i * 7 % 10 : i ∈ 0..19 }) } else { alloc(array { i * 3 % 10 : i ∈ 0..29 }) }
    n = len(t)
    loop i = 0, m = 0, s = 0
        invariant 0 <= m && m <= i && i <= n
    {
        i >= n -> s
        t[i] > 4 -> {
            at ∈ 0..n - 1 = m
            again(i + 1, at + 1, t[at])
        }
        else -> again(i + 1, m, s)
    }
}
export fn f(c ∈ Bool, d ∈ Bool) (Int) { middle(c) * 10 + middle(d) }
`}
	gen := func() string { // its text and what it says of it
		notes, err := os.CreateTemp(t.TempDir(), "notes")
		if err != nil {
			t.Fatal(err)
		}
		was := os.Stderr
		os.Stderr = notes
		out, err := surfaceGen(t, "go", src)
		os.Stderr = was
		notes.Close()
		if err != nil {
			t.Fatal(err)
		}
		said, err := os.ReadFile(notes.Name())
		if err != nil {
			t.Fatal(err)
		}
		return out + string(said)
	}
	taken := gen()
	eval.PlantProvenEachCopy = true
	each := gen()
	eval.PlantProvenEachCopy = false
	if taken != each || !strings.Contains(taken, "integer operations bounded") {
		t.Errorf("proven once, the program is another, or its count unsaid:\n%s\n%s", taken, each)
	}
	ir.PlantEndsLeft = true
	defer func() { ir.PlantEndsLeft = false }()
	if left := gen(); left == taken {
		t.Errorf("with its ends left the program is to count them:\n%s", left)
	}
}
