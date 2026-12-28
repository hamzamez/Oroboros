package eval_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// factored compiles src for windows and says how many entries were staged again calling kept definitions, how many fell back,
// and the emitted code.
func factored(t *testing.T, src string) (entries, fellBack int, code string, err error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	entries0, fell0 := eval.Factored.Entries.Get(), eval.Factored.FellBack.Get()
	units, err := compile("windows", p, "", "gen", false)
	for _, u := range units {
		code += u.Code
		for _, c := range ir.Callees(lastTarget, u.Func) { // the functions it calls, theirs too, by name
			code += "\n; callee " + c.Name
		}
	}
	return eval.Factored.Entries.Get() - entries0, eval.Factored.FellBack.Get() - fell0, code, err
}

const halves = `use win/print

fn half(x ∈ Int) (Int) { x / 3 + x % 7 }

export fn main() {
    loop i = 0 {
        i < 3 -> { ignore(print.print_int(half(4 + i))); ignore(print.print_int(half(40 + i))); again(i + 1) }
        else -> ()
    }
    loop j = 0 {
        j < 3 -> { ignore(print.print_int(half(9223372036854775808 + j))); again(j + 1) }
        else -> ()
    }
}
`

// A KEPT DEFINITION IS CALLED WHERE ITS HULL HOLDS THE CALL (factor-research §2): half's calls in S are one function, decided in
// 4..42, and its calls in U are not its calls, so each is inlined, decided under its own facts. The planted fault calls the function
// at every application whose arguments have its shape: the call in U then reaches a function decided in S, which the second
// staging's typing refuses, so the program falls back to inlining whole.
func TestAKeptDefinitionIsCalledWhereItsHullHoldsTheCall(t *testing.T) {
	n, back, code, err := factored(t, halves)
	if err != nil || n != 1 || back != 0 || !strings.Contains(code, "half#kept") {
		t.Fatalf("factored %d, fell back %d, half kept %v: %v", n, back, strings.Contains(code, "half#kept"), err)
	}
	eval.PlantShapeAnyCall = true
	n, back, _, err = factored(t, halves)
	eval.PlantShapeAnyCall = false
	if err != nil || back == 0 {
		t.Errorf("a call in U given half's function: factored %d, fell back %d, %v; want a fall back", n, back, err)
	}
}

// THE SECOND STAGING'S CLAIMS, OPERATIONS AND CALLS ARE THE FIRST'S, DECIDED (factor-research §2): staged again with its
// definitions kept, the program computes what it computed inlined, so a claim proven at each instance is believed, an operation
// proven inside the word at each is proven, and a kept function's call owes nothing. Each planted fault decides them again on the
// second staging's facts, which forget the relations a call's hull does not hold: twosum's `first` reads a[j] by j < len(a), a
// relation of its caller's, and is inlined; jsonfmt's operations are bounded only by such relations, and horner's calls' arguments
// leave their hulls by the second staging's facts, so each falls back to inlining.
func TestTheSecondStagingDecidesNothing(t *testing.T) {
	ir.ClosedLoopsRun = false // its calls of constants are the witness's subject, so code
	defer func() { ir.ClosedLoopsRun = true }()
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	kept := func(code string) int { // the kept functions the entries call
		names := map[string]bool{}
		for _, m := range regexp.MustCompile(`; callee (\S*#kept)`).FindAllStringSubmatch(code, -1) {
			names[m[1]] = true
		}
		return len(names)
	}
	for _, c := range []struct {
		name, src string
		plant     *bool
		byKept    bool // the fault inlines a definition, where the others make the program fall back
	}{{"its claims owed", "../examples/map/twosum.oro", &eval.PlantFactoredClaimsOwed, true},
		{"its operations decided anew", "../examples/io/jsonfmt.oro", &ir.PlantFactoredOpsUnheld, false},
		{"its operations taken exactly", "../examples/io/jsonfmt.oro", &ir.PlantHeldTakenExactly, false},
		{"its calls' sets owed", "../examples/callbacks/horner.oro", &ir.PlantFactoredCallsOwed, false}} {
		src := read(c.src)
		n, back, code, err := factored(t, src)
		if err != nil || n == 0 || back != 0 {
			t.Fatalf("%s: factored %d, fell back %d, %v", c.src, n, back, err)
		}
		if !planted.Due(t) {
			continue
		}
		*c.plant, ir.PlantFitUnasked = true, true // asked of the prover, what is decided again is proven again, its relations being its to know
		n2, back2, code2, err := factored(t, src)
		*c.plant, ir.PlantFitUnasked = false, false
		switch {
		case err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.byKept && kept(code2) >= kept(code):
			t.Errorf("%s: %d functions, as many as %d; want one inlined", c.name, kept(code2), kept(code))
		case !c.byKept && back2 == 0:
			t.Errorf("%s: factored %d, fell back %d; want a fall back", c.name, n2, back2)
		}
	}
}

// ONE CLASS (factor-research §2): a definition whose hull puts an operation in ℤ, which no call did (its table's length known at
// each, 2·2¹²⁴ folded), is inlined; the planted fault keeps it, computed in arbitrary precision.
func TestAKeptDefinitionHoldsNothingInZItsCallsDidNot(t *testing.T) {
	ir.ClosedLoopsRun = false // its calls of constants are the witness's subject, so code
	defer func() { ir.ClosedLoopsRun = true }()
	const src = `use win/print

fn g(t ∈ Array(Int)) (Int) { (len(t) * 4611686018427387904 * 4611686018427387904) % 1000 + t[0] % 7 }

export fn main() {
    ignore(print.print_int(g(array { 8, 9 })))
    ignore(print.print_int(g(array { 10, 11 })))
}
`
	if _, _, code, err := factored(t, src); err != nil || strings.Contains(code, "g#kept") {
		t.Fatalf("g kept %v: %v", strings.Contains(code, "g#kept"), err)
	}
	ir.PlantShapeOneClassOff = true
	_, _, code, err := factored(t, src)
	ir.PlantShapeOneClassOff = false
	if err != nil || !strings.Contains(code, "g#kept") {
		t.Errorf("a hull holding ℤ: g kept %v, %v; want it kept", strings.Contains(code, "g#kept"), err)
	}
}

// P4's NET (ADR 0102): a definition whose passes refuse at its hull is inlined, and the program is compiled as before; the
// planted fault takes the refusal for the program's. once's `twice` answers a count its callers read as a numeral, at its hull.
// (tokenize's `tokens` was the witness until a test took its count down into the word, ADR 0234.)
func TestAKeptDefinitionThatRefusesIsInlined(t *testing.T) {
	src, err := os.ReadFile("../examples/callbacks/once.oro")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := factored(t, string(src)); err != nil {
		t.Fatalf("once: %v", err)
	}
	// the size dial's second compile (Compile's general) would hide the verdict: it is the first compile's here
	eval.PlantShapeNetOff, eval.PlantGeneralVerdict = true, true
	_, _, _, err = factored(t, string(src))
	eval.PlantShapeNetOff, eval.PlantGeneralVerdict = false, false
	if err == nil {
		t.Errorf("a kept definition's refusal taken for the program's: once compiled")
	}
}

// A SHAPE IS ONE ENTRY'S (ADR 0214): an entry is a host's function of its own, specialized to its own calls, and tree's `walk`,
// called once by tree_measure and twice by tree_run, is a function of tree_run alone. The planted fault takes both entries' calls
// together: tree_measure then calls a function decided at tree_run's facts too.
func TestAShapeIsOneEntrys(t *testing.T) {
	callsWalk := func() bool {
		units, err := compile("windows", "../examples/json/tree.oro", "", "tree", false)
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range units {
			if u.Name != "tree-measure" {
				continue
			}
			for _, c := range ir.Callees(lastTarget, u.Func) {
				if strings.HasPrefix(c.Name, "walk#kept") {
					return true
				}
			}
		}
		return false
	}
	if callsWalk() {
		t.Fatalf("tree_measure calls a kept walk, decided with tree_run's calls")
	}
	eval.PlantShapeAcrossEntries = true
	got := callsWalk()
	eval.PlantShapeAcrossEntries = false
	if !got {
		t.Errorf("PlantShapeAcrossEntries: tree_measure still calls no kept walk, so the rule is not seen")
	}
}

// WHAT THE PROVER SAID OF AN OPERATION IS SAID AGAIN (arms-2026-12-26): a program that keeps a definition is staged twice, and what only the prover puts in a word was asked of it both times. THE PLANTED
// FAULT asks again; the code is the same.
func TestAFitIsAskedOnce(t *testing.T) {
	const src = `
fn step(t ∈ Array(0..999), k ∈ 1..50) (0..1000002) where len(t) <= 1000 { loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, if t[i] > k { (s * 31 + k * t[i]) % 1000003 } else { (s + t[i]) % 1000003 }) } }
export fn f(t ∈ Array(0..999), u ∈ Array(0..999), a ∈ 0..2^63-1, b ∈ 0..2^63-1, c ∈ 0..2^63-1, k ∈ 1..49) (Int) where len(t) <= 1000 && len(u) <= 1000 && a + b - c <= 1000 && a + b - c >= 0 {
  a - c + 1 + b + step(t, k) + step(u, k) + step(t, k + 1)
}
`
	asked := 0
	ir.FitsAsked = func(tg *emit.Target, f *ir.Func) { asked++ }
	defer func() { ir.FitsAsked = nil }()
	ask := func() (int, string) {
		asked = 0
		n, back, code, err := factored(t, src)
		if err != nil || n == 0 || back != 0 {
			t.Fatalf("factored %d, fell back %d, %v", n, back, err)
		}
		return asked, code
	}
	n, code := ask()
	if n == 0 {
		t.Fatal("the prover is asked nothing")
	}
	ir.PlantAskedAgain = true
	defer func() { ir.PlantAskedAgain = false }()
	if m, again := ask(); m <= n || again != code {
		t.Errorf("asked %d times, and %d with the fault; the same code: %v", n, m, again == code)
	}
}
