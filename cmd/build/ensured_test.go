package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
)

// A DEFINITION'S `ensure` IS A FACT OF ITS CALLER (core/ensured.go, the book's 159), and
// so is its results' sets and an assertion, for every obligation after it: what is proven
// of f's results, over every argument, holds where a call binds them, in a block, before a
// jump and through a record, whether or not the body, in the call's place, shows it again.
// A parameter lent to the call is another value after it, so what the claim says of it is
// read only where it is its length; a claim about a function it is given is no fact.
//
// The faults: the claim forgotten; a proven claim erased with the marks, so that an index
// does not know it; a lent buffer's value after the call read as the one before it.
func TestAnEnsureIsItsCallersFact(t *testing.T) {
	const fs = `use io
fn f(n ∈ 0..100) (a ∈ 0..700, b ∈ 0..700) ensure a <= b {
    loop i = 0, j = 0 {
        i >= n -> if j < i { (j, i) } else { (i, j) }
        else -> again(i + 1, (i * 13) % 700)
    }
}
fn g(n ∈ 0..100) (r ∈ 0..700) ensure r > n {
    loop i = 0 {
        i > n -> i
        i >= 100 -> 101
        else -> again(i + (i * i) % 3 + 1)
    }
}
set P = record { l ∈ 0..700, h ∈ 0..700 }
fn p(n ∈ 0..100) (r ∈ P) ensure r.l <= r.h {
    (x, y) = f(n)
    record { l : x, h : y }
}
`
	block := fs + `export fn main() {
    t = alloc(array { k % 10 : k ∈ 0..700 })
    loop n = 0 {
        n >= 5 -> ()
        else -> {
            (x, y) = f(n)
            io.print_int(t[y - x])
            z = g(n)
            io.print_int(t[z - n - 1])
            again(n + 1)
        }
    }
}
`
	rec := fs + `export fn main() {
    t = alloc(array { k % 10 : k ∈ 0..700 })
    loop n = 0 {
        n >= 5 -> ()
        else -> {
            r = p(n)
            io.print_int(t[r.h - r.l])
            again(n + 1)
        }
    }
}
`
	for what, c := range map[string][2]string{
		"in a block":       {block, "0 0 1 1 1 0 3 0 5 1"},
		"through a record": {rec, "0 1 1 3 5"},
	} {
		for _, target := range []string{"go", "js", "windows"} {
			if got, err := runOn(t, c[0], target); err != nil || got != c[1] {
				t.Errorf("%s on %s: %q, %v; want %s", what, target, got, err, c[1])
			}
		}
	}
	func() {
		defer oldPath()() // the old reducer's faults: their rules and these witnesses go at step 5(e1)
		for what, plant := range map[string]*bool{"forgotten": &core.PlantEnsureForgotten, "erased": &core.PlantProvenErased} {
			*plant = true
			_, err := runOnMayFail(t, block, "go")
			*plant = false
			if err == nil || !strings.Contains(err.Error(), "does not follow") {
				t.Errorf("%s: want the index refused, got %v", what, err)
			}
		}
	}()
	// a claim false of one argument is refused at its definition, whoever calls it
	bad := strings.Replace(block, "ensure r > n", "ensure r > n + 1", 1)
	if _, err := runOnMayFail(t, bad, "go"); err == nil || !strings.Contains(err.Error(), "ensure") {
		t.Errorf("a false claim: want it refused, got %v", err)
	}
	lent := `use io
fn take(b ∈ Array(0..9) linear) (r ∈ 0..9) where len(b) > 0 ensure r == b[0] {
    k = b[0]
    b[0] := 0
    k
}
export fn main() {
    var b := array { 7, 8 }
    r = take(b)
    assert r == b[0]
    io.print_int(r)
}
`
	if _, err := runOnMayFail(t, lent, "go"); err == nil {
		t.Error("a lent buffer's old value read as its new one: want the assertion refused")
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantEnsureAnyValue = true
	got, err := runOnMayFail(t, lent, "go")
	core.PlantEnsureAnyValue = false
	emit.PlantLentResultWhole = true
	_, lerr := runOnMayFail(t, strings.Replace(lent, "assert r == b[0]", "", 1), "go")
	emit.PlantLentResultWhole = false
	if lerr == nil || !strings.Contains(lerr.Error(), "does not establish") {
		t.Errorf("a claim on the one result beside a buffer, read of the tuple: want it refused, got %v", lerr)
	}
	if err != nil {
		t.Errorf("a lent buffer's value after the call taken for the one before: want the false assertion accepted, got %q, %v", got, err)
	}
}

// ONE RESULT BESIDE A LENT BUFFER (the book's 164): its set and what is claimed of it are
// decided of the tuple's last component, proven where true and refused where not. The
// fault: the definition lowered with its one result, which its body does not give.
func TestOneResultBesideALentBuffer(t *testing.T) {
	src := func(head, body string) string {
		return `use io
fn take(b ∈ Array(0..9) linear` + head + ` {
    ` + body + `
}
export fn main() {
    var b := array { 7, 8 }
    r = take(b)
    io.print_int(r * 10 + b[0])
}
`
	}
	const body = "k = b[0]\n    b[0] := 0\n    k"
	good := map[string]string{
		"a set":               src(") (r ∈ 0..9) where len(b) > 0", body),
		"a bound":             src(") (r ∈ 0..9) where len(b) > 0 ensure r >= 0", body),
		"a half-line":         src(") (r ∈ 0..) where len(b) > 0", body),
		"a relation":          src(") (r ∈ 0..9) where len(b) > 0 ensure r == b[0]", body),
		"a set, by the logic": src(") (r ∈ 0..9) where len(b) > 0", "k = b[0]\n    b[0] := 0\n    if k > 4 { k } else { 9 - (9 - k) }"),
	}
	for what, s := range good {
		for _, target := range []string{"go", "windows"} {
			if got, err := runOn(t, s, target); err != nil || got != "70" {
				t.Errorf("%s on %s: %q, %v; want 70", what, target, got, err)
			}
		}
	}
	for what, s := range map[string]string{
		"a set":      src(") (r ∈ 0..8) where len(b) > 0", body),
		"a bound":    src(") (r ∈ 0..9) where len(b) > 0 ensure r >= 1", body),
		"a relation": src(") (r ∈ 0..9) where len(b) > 0 ensure r > b[0]", body),
	} {
		if _, err := runOnMayFail(t, s, "go"); err == nil || !strings.Contains(err.Error(), "establish") {
			t.Errorf("%s, false: want it refused, got %v", what, err)
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantLentAscribedWhole = true
	_, herr := runOnMayFail(t, good["a half-line"], "go")
	core.PlantLentAscribedWhole = false
	if herr == nil || !strings.Contains(herr.Error(), "2 values where one is wanted") {
		t.Errorf("the ascription of the whole tuple: want it refused, got %v", herr)
	}
	ir.PlantLentResultAlone = true
	_, err := runOnMayFail(t, good["a set"], "go")
	ir.PlantLentResultAlone = false
	if err == nil || !strings.Contains(err.Error(), "declares 1 result(s)") {
		t.Errorf("lowered with its one result: want it refused, got %v", err)
	}
}

// A LENT BUFFER AFTER THE CALL (ADR 0066 item 7): `b'` in a definition's `ensure` is what
// it hands back, decided at each value its body gives, by its loops' invariants, and what
// the caller's name is from the call on, until it writes again. With several lent, each is
// its own; with a result beside them, or none. The faults: one lent buffer's value taken
// for another's, which a false claim passes; a primed name with no value at the caller.
func TestALentBuffersEnsure(t *testing.T) {
	const fill = `use io
fn fill(b ∈ Array(0..9) linear, v ∈ 0..9) () ensure ∀ i ∈ 0..len(b) - 1 : b'[i] == v {
    loop k = 0 invariant 0 <= k && k <= len(b) && (∀ i ∈ 0..k - 1 : b[i] == v) {
        k >= len(b) -> ()
        else -> { b[k] := v; again(k + 1) }
    }
}
fn upto(b ∈ Array(0..9) linear, n ∈ 0..9) (r ∈ 0..) where n <= len(b) ensure r == n && len(b') == len(b) &&
    (∀ i ∈ 0..n - 1 : b'[i] == 1) {
    loop k = 0 invariant 0 <= k && k <= n && n <= len(b) && (∀ i ∈ 0..k - 1 : b[i] == 1) {
        k >= n -> k
        else -> { b[k] := 1; again(k + 1) }
    }
}
fn both(a ∈ Array(0..9) linear, b ∈ Array(0..9) linear) () where len(a) > 0 && len(b) > 0 ensure a'[0] == 1 && b'[0] == 2 {
    a[0] := 1
    b[0] := 2
}
`
	prog := func(body string) string {
		return fill + "export fn main() {\n    var b := array { 5, 6, 7, 8 }\n    var c := array { 3, 4 }\n" + body + "}\n"
	}
	for body, want := range map[string]string{
		"    fill(b, 4)\n    assert b[3] == 4\n    io.print_int(b[0] + b[3])\n":                             "8",
		"    fill(b, 4)\n    fill(c, 2)\n    assert b[3] + c[1] == 6\n    io.print_int(b[0] + c[0])\n":      "6",
		"    fill(b, 4)\n    b[1] := 0\n    assert b[0] == 4 && b[1] == 0\n    io.print_int(b[0] + b[1])\n": "4",
		"    both(b, c)\n    assert b[0] == 1 && c[0] == 2\n    io.print_int(b[0] * 10 + c[0])\n":           "12",
	} {
		for _, target := range []string{"go", "windows"} {
			if got, err := runOn(t, prog(body), target); err != nil || got != want {
				t.Errorf("%s on %s: %q, %v; want %s", body, target, got, err, want)
			}
		}
	}
	for what, s := range map[string]string{
		"written after":           prog("    fill(b, 4)\n    b[3] := 0\n    assert b[3] == 4\n    io.print_int(b[0])\n"),
		"another buffer":          prog("    fill(b, 4)\n    assert c[0] == 4\n    io.print_int(b[0])\n"),
		"a false claim":           strings.Replace(prog("    fill(b, 4)\n    io.print_int(b[0])\n"), "b'[i] == v", "b'[i] == v + 1", 1),
		"a claim of the old one":  strings.Replace(prog("    fill(b, 4)\n    io.print_int(b[0])\n"), "b'[i] == v", "b[i] == v", 1),
		"one taken for the other": strings.Replace(prog("    both(b, c)\n    io.print_int(b[0])\n"), "a'[0] == 1 && b'[0] == 2", "a'[0] == 2 && b'[0] == 1", 1),
	} {
		_, err := runOnMayFail(t, s, "go")
		if err == nil {
			t.Errorf("%s: want it refused", what)
		}
		if what == "one taken for the other" {
			defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
			emit.PlantPrimedComponentShifted = true
			_, err := runOnMayFail(t, s, "go")
			emit.PlantPrimedComponentShifted = false
			if err != nil {
				t.Errorf("one lent buffer's value for another's: want the false claim accepted, got %v", err)
			}
		}
	}
	// a store after a call that hands the buffer back beside its answer
	after := prog("    r = upto(b, 2)\n    b[1] := 0\n    assert b[0] == 1 && r == 2\n    io.print_int(b[0] * 10 + b[1])\n")
	if got, err := runOn(t, after, "go"); err != nil || got != "10" {
		t.Errorf("a store after: %q, %v; want 10", got, err)
	}
	for what, p := range map[string]struct {
		plant *bool
		src   string
		want  string
	}{
		"a loop's tuple frozen":    {&emit.PlantLoopsTupleFrozen, after, "a frozen table"},
		"a version's store unread": {&emit.PlantStoreLetUnread, prog("    both(b, c)\n    io.print_int(b[0])\n"), "does not establish"},
		"a claim a closure":        {&core.PlantClaimIsAClosure, prog("    fill(b, 4)\n    c[0] := 1\n    b[1] := 0\n    io.print_int(b[0] + c[0])\n"), "a function that mentions a cell"},
	} {
		if what != "a version's store unread" {
			if _, err := runOn(t, p.src, "go"); err != nil {
				t.Errorf("%s: %v", what, err)
			}
		}
		*p.plant = true
		_, err := runOnMayFail(t, p.src, "go")
		*p.plant = false
		if err == nil || !strings.Contains(err.Error(), p.want) {
			t.Errorf("%s: want it refused (%s), got %v", what, p.want, err)
		}
	}
	core.PlantPrimedIsTheOld = true
	_, err := runOnMayFail(t, prog("    fill(b, 4)\n    assert b[3] == 4\n    io.print_int(b[0])\n"), "go")
	core.PlantPrimedIsTheOld = false
	if err == nil || !strings.Contains(err.Error(), "assert") {
		t.Errorf("no value at the caller: want the assertion refused, got %v", err)
	}
}

// AN ASSERTION IS NEVER RUN (ADR 0049): it is a claim, and a condition that would write a
// place or call a host is refused and not run, as it was (w's write was the program's).
// What it reads is the state at its point, a write after it or not.
func TestAnAssertionIsNeverRun(t *testing.T) {
	const head = `use io
fn w(n ∈ 0..10 inout) (0..10) { n := 5; 5 }
export fn main() {
    var n := 1
    var b := array { 1, 2 }
`
	for what, c := range map[string][2]string{
		"before writes": {head + "    assert n == 1 && b[1] == 2\n    n := n + 1\n    b[1] := 7\n    assert n == 2 && b[1] == 7 && b[0] == 1\n" +
			"    io.print_int(n + b[1])\n}\n", "9"},
		"quantified, before a write": {head + "    b[0] := 4\n    assert ∀ i ∈ 0..len(b) - 1 : i == 0 ⇒ b[i] == 4\n    b[1] := 0\n    io.print_int(b[0] + n)\n}\n", "5"},
	} {
		if got, err := runOn(t, c[0], "go"); err != nil || got != c[1] {
			t.Errorf("%s: %q, %v; want %s", what, got, err, c[1])
		}
	}
	src := head + "    assert w(n) == 5\n    n := n + 1\n    io.print_int(n + b[0])\n}\n"
	if _, err := runOnMayFail(t, src, "go"); err == nil || !strings.Contains(err.Error(), "writes a place") {
		t.Errorf("an assertion that writes: want it refused, got %v", err)
	}
	restore := oldPath() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantAssertedWriteLost = true
	_, err := runOnMayFail(t, src, "go")
	core.PlantAssertedWriteLost = false
	restore()
	if err != nil && strings.Contains(err.Error(), "writes a place") {
		t.Errorf("the plant unseen: %v", err)
	}
	func() { // the evaluator's: a claim decided as a formula, its write taken and lost
		defer newPath()()
		eval.PlantClaimWriteTaken = true
		defer func() { eval.PlantClaimWriteTaken = false }()
		if _, err := runOnMayFail(t, src, "go"); err != nil && strings.Contains(err.Error(), "writes a place") {
			t.Errorf("eval.PlantClaimWriteTaken: still refused, so this test cannot see it: %v", err)
		}
	}()
	stale := head + "    assert b[1] == 2\n    b[1] := 7\n    assert b[1] == 2\n    io.print_int(b[1] + n)\n}\n"
	if _, err := runOnMayFail(t, stale, "go"); err == nil || !strings.Contains(err.Error(), "assert") {
		t.Errorf("an assertion of the value before a write, after it: want it refused, got %v", err)
	}
}
