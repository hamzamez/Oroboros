package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// lowerOn is src's one export on windows as the compiler that ships stages it, before any pass (viagen_test.go).
func lowerOn(t *testing.T, src string) (*emit.Target, *Func) {
	t.Helper()
	c, err := compiled(t, "windows", src)
	if err != nil {
		t.Fatal(err)
	}
	return c.Target, c.entry(t, c.A)
}

// W13, A PROGRAM FUNCTION'S SIDE OF THE FRAME RULE (ADR 0101): one returning
// its parameter is refused, for the reason, and one returning a table born in
// it passes, so the check refuses something false before it passes something
// true.
func TestAProgramFunctionReturnsATableBornInIt(t *testing.T) {
	t.Parallel()
	tg, f := lowerOn(t, "export fn f(a ∈ Array(-2^63..2^63-1)) (Array(-2^63..2^63-1)) { a }\n")
	if err := CheckBornIn(tg, f); err == nil || !strings.Contains(err.Error(), "W13") {
		t.Errorf("a function returning its parameter: want W13's refusal, got %v", err)
	}
	tg, g := lowerOn(t, "export fn f(n ∈ 1..10) (Array(Int)) { var b := array { 0 : _ ∈ 0..n-1 }; b }\n")
	if err := CheckBornIn(tg, g); err != nil {
		t.Errorf("a function returning a table it made is refused: %v", err)
	}
}

// THE OBLIGATION AT A CALL (ADR 0101): a program function is decided under
// its parameters' sets, so a call whose argument table has elements outside
// them is refused. THE PLANTED FAULT asks nothing, and the call passes.
func TestACallsArgumentsAreInItsParametersSets(t *testing.T) {
	tg, f := lowerOn(t, "export fn f(a ∈ Array(-2^63..2^63-1), b ∈ Array(-2^63..2^63-1)) (Int) { len(a) + len(b) }\n")
	name, err := natCallee(tg, "add")
	if err != nil {
		t.Fatal(err)
	}
	r := V(len(f.Types))
	f.Types = append(f.Types, "array int")
	f.Body.Stmts = append([]Stmt{{Op: OCall, Name: name, Args: []V{f.Params[0], f.Params[1]}, Res: []V{r}}}, f.Body.Stmts...)
	if err := CheckCallSets(tg, f); err == nil || !strings.Contains(err.Error(), "not inside its parameter's") {
		t.Errorf("a call with tables of unknown elements: want the obligation's refusal, got %v", err)
	}
	PlantNoCallSets = true
	defer func() { PlantNoCallSets = false }()
	if err := CheckCallSets(tg, f); err != nil {
		t.Errorf("with the obligation unasked the call is still refused: the witness cannot fail: %v", err)
	}
}

// THE FRAME RULE AT A CALL (ADR 0101): a program function's result is a birth
// its caller owns, so the caller releases it at its death. THE PLANTED FAULT
// reads the call as a host's, its result owned by nobody, and fewer tables are
// released.
func TestACallsResultIsReleasedByItsCaller(t *testing.T) {
	planted.Beside(t)
	const src = "export fn f(n ∈ 0..100) (String) {\n" +
		"    decimal(loop a = 0, b = 1, i = 0 { i >= n -> a; else -> again(b, a + b, i + 1) })\n}\n"
	count := func() int {
		c, err := compiled(t, "windows", src) // by the compiler that ships, decided (viagen_test.go)
		if err != nil {
			t.Fatal(err)
		}
		f := c.entry(t, c.C)
		// a release is realized as the OS layer's free, by its size class
		n := 0
		f.Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if allocatorCall(&s) == "free" {
					n++
				}
			}
		})
		return n
	}
	want := count()
	if want < 1 {
		t.Fatalf("want the call's results released; %d releases", want)
	}
	if !planted.Due(t) {
		return
	}
	PlantCallArgsEscape = true
	defer func() { PlantCallArgsEscape = false }()
	if got := count(); got >= want {
		t.Errorf("with the call read as a host's, %d releases, not fewer than %d: the witness cannot fail", got, want)
	}
}

// A TEXT'S FUNCTIONS ARE WHAT THEY CALL, in whatever order it has them (ADR 0038): `a` does nothing but answer, since `b`, which it calls and which is written after it, does nothing else; and `c` does what the world sees.
func TestATextsFunctionsAreWhatTheyCall(t *testing.T) {
	pure := func(name string) bool {
		t.Helper()
		tg, err := emit.LoadTarget("../targets/windows")
		if err != nil {
			t.Fatal(err)
		}
		p, err := Read(`(ir 1 (target windows) (stage P) (ops add call const yield)
  (func f (params (%0 (int 0 9))) (results int)
    (region (val (%1 int) (call a~1 %0)) (val (%2 int) (call c~1 %0)) (yield %1)))
  (func a~1 (params (%0 (int 0 9))) (results int) (final)
    (region (val (%1 int) (call b~1 %0)) (yield %1)))
  (func b~1 (params (%0 (int 0 9))) (results int) (final)
    (region (yield %0)))
  (func c~1 (params (%0 (int 0 9))) (results int) (final)
    (region (val (%1 int) (call host.unknown %0)) (yield %1))))`)
		if err != nil {
			t.Fatal(err)
		}
		RegisterProgram(tg, p)
		return tg.Prims.At(name).Pure
	}
	if !pure("a~1") || !pure("b~1") || pure("c~1") {
		t.Errorf("a pure %v, b pure %v, c pure %v", pure("a~1"), pure("b~1"), pure("c~1"))
	}
	if !planted.Due(t) {
		return
	}
	defer func() { PlantRegisteredAsWritten = false }()
	PlantRegisteredAsWritten = true
	if pure("a~1") {
		t.Error("planted, functions registered as written, and one that calls a later one is pure")
	}
}
