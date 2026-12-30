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
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	src := func(claim string, calls int) string {
		s := "fn half(n ∈ 0..1000) (r ∈ 0..500) {\n    r = n / 2\n    assert " + claim + "\n    r\n}\n" +
			"export fn f(t ∈ Array(0..500) inout, a ∈ 0..900) where len(t) == 40 {\n"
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

// WHAT HAS NO FORM OF ITS OWN IS ITS CALLS'. No double is 0.01, and `money`'s header names no grid, so an export of it is refused; a program compares what two calls give exactly, and nothing is said of it. It was refused
// by itself once, asked a claim its header does not make.
func TestWhatDoesNotStandAloneIsItsCalls(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"fn money(cents ∈ 0..10^9) { cents * 0.01 }\nexport fn dearer(a ∈ 0..10^9, b ∈ 0..10^9) (Bool) { money(a) + 0.005 < money(b) * 1.5 }\n",
		"fn part(x, y) { x ÷ y }\nexport fn f(a ∈ 0..10^9, b ∈ 0..10^9) (Bool) { part(a, 3) < part(b, 7) }\n",
	} {
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil {
			t.Errorf("a comparison of two amounts is refused by its function alone: %v\n%s", err, src)
		}
	}
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": "export fn money(cents ∈ 0..10^9) { cents * 0.01 }\n"}); err == nil || !strings.Contains(err.Error(), "names no grid") {
		t.Errorf("exported, it is to be refused for its result's set: %v", err)
	}
}

// A PROOF LEAVES NOTHING IN THE PROGRAM: a definition whose `var` a host's function keeps, called twice, has the two cells of its two calls and no third.
func TestAProofLeavesNothingInTheProgram(t *testing.T) {
	planted.Beside(t)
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
	planted.Beside(t)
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

// A COPY KEEPS WHAT A HOST PROMISED (the book's finding 349). Windows' save dialog says of a path, where it answers yes, that a zero is in it. The function that asks it is called twice and proven once, and its copies
// were left without what is said of every element, a step of a proof that is done; but it promises nothing itself, so its caller had no zero, and TinyRetroPad was refused from 7a2792b3 on. Beside it the
// same where the dialog answered no, which promises nothing.
func TestACopyKeepsWhatAHostPromised(t *testing.T) {
	planted.Beside(t)
	src := func(answer string) map[string]string {
		return map[string]string{"p.oro": `use windows/commdlg
fn save_with(flags ∈ 0..2^32-1, file ∈ Array(0..255)) (Option(Array(0..255))) where len(file) == 260 {
    var o := record { hwndOwner : 'none, lpstrFilter : array { ("All Files", "*.*") }, nFilterIndex : 0,
        lpstrFile : file, lpstrInitialDir : 'none, lpstrTitle : 'none, Flags : flags,
        nFileOffset : 0, nFileExtension : 0, lpstrDefExt : 'none, FlagsEx : 0 }
    r = commdlg.GetSaveFileNameA(o)
    if r ` + answer + ` 0 { 'some(o.lpstrFile) } else { 'none }
}
fn need(p ∈ Array(0..255)) (Int) where ∃ i ∈ 0..len(p) - 1 : p[i] == 0 { if len(p) > 0 { p[0] } else { 0 } }
fn answered(path ∈ Array(0..255)) (Int) where len(path) == 260 { (case save_with(1, path) { 'some(p) -> need(p); 'none -> 0 }) + (case save_with(2, path) { 'some(p) -> need(p); 'none -> 0 }) }
export fn main(a ∈ Array(0..255), c ∈ Array(0..255)) (Int) where len(a) == 260 && len(c) == 260 { answered(a) + answered(c) }
`}
	}
	if _, err := surfaceGen(t, "windows", src("!=")); err != nil {
		t.Errorf("the path the dialog chose has a zero, which it promises: %v", err)
	}
	const want = "need requires ∃ i ∈ 0..len(p) - 1 : p(i) == 0, which does not follow here"
	if _, err := surfaceGen(t, "windows", src("==")); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a dialog that chose none promises nothing: want %q, got %v", want, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantCopyWithoutItsSteps = true
	defer func() { eval.PlantCopyWithoutItsSteps = false }()
	if _, err := surfaceGen(t, "windows", src("!=")); err == nil {
		t.Error("eval.PlantCopyWithoutItsSteps: accepted still, so this test cannot see it")
	}
}
