package ir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// callsOn takes src's one export on windows through the compiler that ships (viagen_test.go), and returns the program
// functions its entry calls, decided.
func callsOn(t *testing.T, src string) ([]string, error) {
	t.Helper()
	return callsUnder(t, core.ActivePlants(), src)
}

// callsUnder is callsOn with the faults named on in the compiler's process alone, so two may be asked at once.
func callsUnder(t *testing.T, plants, src string) ([]string, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "t.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := compiledIn(t, []string{"ORO_PLANTS=" + plants}, "windows", path)
	if err != nil {
		return nil, err
	}
	var calls []string
	for _, n := range c.Names {
		c.decided(n).Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if s.Op == OCall && strings.HasPrefix(s.Name, natPrefix) {
					calls = append(calls, s.Name)
				}
			}
		})
	}
	return calls, nil
}

const fibSrc = "export fn f(n ∈ 0..100) (String) {\n" +
	"    decimal(loop a = 0, b = 1, i = 0 { i >= n -> a; else -> again(b, a + b, i + 1) })\n}\n"

// WHICH DEFINITIONS ARE KEPT NEVER CHANGES A VERDICT (ADR 0102, P4), when a
// call's arguments are outside its contract: with a numeral's parameter
// declared 0..1, stronger than any site's facts, each call's obligation fails,
// and the instance is inlined. THE PLANTED FAULT refuses, as ADR 0101 did, and
// the refusal is the obligation's, so the premise is computed, not assumed.
func TestACallOutsideItsContractIsInlined(t *testing.T) {
	planted.Beside(t)
	calls, err := callsOn(t, fibSrc)
	if err != nil || len(calls) == 0 {
		t.Fatalf("the program as written: want calls of program functions, got %v, %v", calls, err)
	}
	if !planted.Due(t) {
		return
	}
	PlantNarrowNumeral = true
	defer func() { PlantNarrowNumeral = false }()
	calls, err = callsOn(t, fibSrc)
	if err != nil {
		t.Fatalf("a contract stronger than the sites refuses the program: %v", err)
	}
	if len(calls) != 0 {
		t.Errorf("with every call outside its contract, still called: %v", calls)
	}
	PlantNoInlineFallback = true
	defer func() { PlantNoInlineFallback = false }()
	if _, err := callsOn(t, fibSrc); err == nil || !strings.Contains(err.Error(), "not inside its parameter's") {
		t.Errorf("with the fallback removed: want the call obligation's refusal, got %v: the witness cannot fail", err)
	}
}

// AND WHEN THE CONTRACT DOES NOT PROVE THE INSTANCE (ADR 0102, P4): div-small's
// quotient digit is ⌊(r·B + u)/k⌋, below B because r < k, a relation no
// declared set states. Inlined, the site's constant k bounds it; as a function
// under k ∈ [1, 2²⁸) nothing does, so its double-word step is unproven
// (M4b; at base 2³² its result's claim refused it, progfunc-2026-11-10). Made a
// program function, it is inlined, and the program is accepted. THE PLANTED
// FAULT refuses with the callee's reason.
func TestAnInstanceItsContractDoesNotProveIsInlined(t *testing.T) {
	const src = "export fn f(n ∈ 0..100) (String) {\n" +
		"    decimal(loop a = 0, b = 1, i = 0 { i >= n -> a; else -> again(b, a + b, i + 1) } / 7)\n}\n"
	PlantNatCalled = "div-small" // a switch, so the compiler the test runs takes it too (viagen_test.go)
	PlantFitUnasked = true       // asked of the prover it is proven since 2026-12-14 (fit.go), and no step of the library is left that is not
	defer func() { PlantNatCalled, PlantFitUnasked = "", false }()
	calls, err := callsOn(t, src)
	if err != nil {
		t.Fatalf("an instance its contract does not prove refuses the program: %v", err)
	}
	for _, c := range calls {
		if c == natPrefix+"div-small" {
			t.Errorf("div-small, unproven under its parameters' sets, is still called")
		}
	}
	if planted.Due(t) {
		PlantNoInlineFallback = true
		defer func() { PlantNoInlineFallback = false }()
		if _, err := callsOn(t, src); err == nil || !strings.Contains(err.Error(), "div-small is not decided under its parameters' sets") {
			t.Errorf("with the fallback removed: want div-small's own refusal, got %v: the witness cannot fail", err)
		}
	}
}

// A CONSTANT BELOW 0 IS IN NO UNSIGNED WORD: what the prover said of the instances that are operations is not said of an application one of whose instances was folded to one. THE PLANTED FAULT forgets it.
func TestAnInstanceBelowZeroIsInNoUnsignedWord(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	says := func(below bool) int {
		f := &Func{Body: &Region{T: TYield, Stmts: []Stmt{{Op: OAdd, Args: []V{0, 1}, Res: []V{2}, Node: 7}}}, Types: []string{"int", "int", "int"}}
		a := Said{7: {asked: true, wide: true}}
		if below {
			a.Below(7)
		}
		return SayAgain(tg, f, a, map[int]bool{})
	}
	if a, b := says(false), says(true); a != 1 || b != 0 {
		t.Errorf("said of %d, and of %d where an instance was below 0; want 1 and 0", a, b)
	}
	if !planted.Due(t) {
		return
	}
	PlantBelowUnsaid = true
	defer func() { PlantBelowUnsaid = false }()
	if says(true) != 1 {
		t.Error("with the fault it is not said either: the test cannot fail")
	}
}
