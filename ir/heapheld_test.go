package ir

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// heldLib is a host that may keep the text or the table it is given: its declarations say nothing of giving it back.
const heldLib = `provides windows held {
    pub fn keep(s ∈ String) (r ∈ -2^31..2^31-1) where nulfree(s) { host expr call lstrlenA stdcall lib "kernel32" }
    pub fn hold(p ∈ Array(0..255)) (r ∈ -2^31..2^31-1) ensure p' == p { host expr call lstrlenA stdcall lib "kernel32" }
}
`

// heldHead is two definitions of the program's that give the host what they were given, long enough to be kept as functions. A text is the definition's to give back, and a table its caller's.
const heldHead = `use held
fn note(s ∈ String, k ∈ 0..99) (0..2000) {
    b = utf8_encode(s)
    x = loop i = 0, x = 0 { i >= len(b) -> x; else -> again(i + 1, (x * 3 + b[i]) % 1001) }
    if nulfree(s) { ignore(held.keep(s)) } else { () }
    x + k
}
fn filled(n ∈ 3..99, c ∈ 0..255) (Array(0..255)) where n >= 3 ensure len(result) == n {
    var b := array { c : _ ∈ 0..n - 1 }
    b[2] := 7
    b
}
fn mark(b ∈ Array(0..255), k ∈ 0..99) (0..2000) {
    x = loop i = 0, x = 0 { i >= len(b) -> x; else -> again(i + 1, (x * 3 + b[i]) % 1001) }
    ignore(held.hold(b))
    x + k
}
`

// heldProgram writes a program beside its host's declaration.
func heldProgram(t *testing.T, src string) string {
	t.Helper()
	p := program(t, src)
	d := filepath.Join(filepath.Dir(p), "held")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "windows.oro"), []byte(heldLib), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// WHAT A HOST MAY KEEP IS ALIVE AT THE END (ownership-research §6, step 1): random programs of texts and tables, where a host that says nothing of giving back is given some, by the program and by a definition of its own; the host reads them again when all is
// done. ORO_WORDS is how many programs, from ORO_SEED.
func TestWhatAHostKeepsIsAliveAtTheEnd(t *testing.T) {
	fresh, n := planted.Seed(t)%(1<<40), planted.Sample(16)
	if v, _ := strconv.Atoi(os.Getenv("ORO_WORDS")); v > 0 {
		n = v
	}
	if v, err := strconv.ParseInt(os.Getenv("ORO_SEED"), 10, 64); err == nil {
		fresh = v
	}
	ns := []int64{0, 1, 3, 5}
	var points [][]cval
	for _, x := range ns {
		points = append(points, ints(x))
	}
	search := func(from int64, n int) (o ownedRuns) {
		for k := 0; k < n; k++ {
			seed := from + int64(k)
			src, _ := wordsOf(seed, 0, true)
			p, err := ownedOf(t, heldProgram(t, src), points, func(k int) string { _, w := wordsOf(seed, ns[k], true); return w })
			if err != nil {
				t.Errorf("seed %d: %v\n%s", seed, err, src)
				continue
			}
			o.runs += p.runs
			for _, x := range append(p.faults, p.wrong...) {
				o.faults = append(o.faults, "seed "+strconv.FormatInt(seed, 10)+": "+x+"\n"+src)
			}
			for w := range p.ended {
				t.Logf("seed %d ended early: %s", seed, w)
			}
		}
		return o
	}
	o := search(fresh, n)
	t.Logf("%d programs from seed %d, %d runs", n, fresh, o.runs)
	for _, x := range o.faults {
		t.Error(x)
	}
	if o.runs < 2*n {
		t.Errorf("%d runs of %d programs: the test sees nothing", o.runs, n)
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		what  string
		plant *bool
	}{{"a host keeps no text", &PlantHostKeepsNoText}, {"a definition keeps nothing", &PlantProgramKeepsNothing}} {
		*p.plant, PlantReleasesUnchecked = true, true
		o := search(1, 12)
		*p.plant, PlantReleasesUnchecked = false, false
		if len(o.faults) == 0 {
			t.Errorf("%s: twelve programs and nothing the host kept was given back: the witness cannot fail", p.what)
		}
	}
}

// A MAP OF EACH PASS IS GIVEN BACK AT ITS END: a `var` of a map around a jump, its keys texts made there. No round's is lost, and none is read after.
func TestAMapOfEachPassIsGivenBack(t *testing.T) {
	const src = `export fn f(n ∈ 0..5) (Int) {
    loop i = 0, s = 0 {
        i < n -> {
            var m := map(8)
            m["k" ++ decimal(n + i % 2)] := i
            ks = keys(m)
            again(i + 1, s + len(ks))
        }
        else -> s
    }
}
`
	o, err := ownedOf(t, program(t, src), [][]cval{ints(0), ints(1), ints(4)}, func(k int) string { return []string{"0", "1", "4"}[k] })
	if err != nil || o.runs != 3 || len(o.faults)+len(o.leaks)+len(o.wrong) > 0 {
		t.Errorf("%v, %d runs, faults %v, leaks %v, wrong %v, ended %v", err, o.runs, o.faults, o.leaks, o.wrong, o.ended)
	}
}

// A WORD A HOST KEEPS IS ITS OWN (wrong-answers.md): read out of a table, a map's value or a cell, and given to a host that may keep it, it is used from then on by who keeps it, so a store over its place in the table ends it for the
// table alone. It was asked only whether something written after the store reads it.
func TestAWordAHostKeepsIsItsOwn(t *testing.T) {
	planted.Beside(t)
	const table = "var t := array { \"w\" ++ decimal(n + 447), \"w\" ++ decimal(n + 5) }\n"
	const over = "t[0] := \"w\" ++ decimal(n + 1905)\nlen(utf8_encode(t[0]))"
	programs := []struct{ what, body string }{
		{"by a name", table + "h = t[0]\nif nulfree(h) { ignore(held.keep(h)) } else { () }\n" + over},
		{"read in the arm that gives it", table + "if nulfree(t[0]) { ignore(held.keep(t[0])) } else { () }\n" + over},
		{"in a loop", table + "loop i = 0 { i >= 2 -> (); else -> { h = t[i]; if nulfree(h) { ignore(held.keep(h)) } else { () }; again(i + 1) } }\n" + over},
		{"read after the store, in a loop", table + "loop i = 0 { i >= 3 -> (); else -> { t[0] := \"w\" ++ decimal(n + i); if nulfree(t[0]) { ignore(held.keep(t[0])) } else { () }; again(i + 1) } }\nlen(utf8_encode(t[1]))"},
		{"its bytes", table + "ignore(held.hold(utf8_encode(t[0])))\n" + over},
		{"a map's value", "var m := map(8)\nm[\"a\"] := \"w\" ++ decimal(n + 447)\nh = case m[\"a\"] { 'some(s) -> s; 'none -> \"\" }\nif nulfree(h) { ignore(held.keep(h)) } else { () }\nm[\"a\"] := \"w\" ++ decimal(n + 1905)\nlen(m)"},
	}
	run := func(body string) (ownedRuns, error) {
		return ownedOf(t, heldProgram(t, heldHead+"export fn f(n ∈ 0..5) (Int) {\n"+body+"\n}\n"), [][]cval{ints(0), ints(3)}, nil)
	}
	for _, p := range programs {
		o, err := run(p.body)
		if err != nil {
			t.Errorf("%s: %v", p.what, err)
			continue
		}
		if o.runs != 2 || len(o.faults) > 0 {
			t.Errorf("%s: %d runs, want 2, and %v", p.what, o.runs, o.faults)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantKeptUseEnds = true
	for _, p := range programs {
		if _, err := run(p.body); err == nil || !strings.Contains(err.Error(), "W11") {
			t.Errorf("PlantKeptUseEnds, %s: the store ends what the host has, and W11 says %v", p.what, err)
		}
	}
	PlantKeptUseEnds = false
}
