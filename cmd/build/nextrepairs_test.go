package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// What the library's first modules of the design (std-compare §4) asked of the compiler, and the book's findings 383 to 388 (gauntlet/results/nextrepairs-2026-12-26.md). Each is a program that was refused, or stopped the
// compiler, or answered wrongly, and is held here to what it prints.

// answersOn holds src to what it prints on each target; a want that begins with ! is what its refusal says.
func answersOn(t *testing.T, src, want string, targets ...string) {
	t.Helper()
	for _, target := range targets {
		if got, ok := answeredOn(t, src, want, target); !ok {
			t.Errorf("%s: %s; want %s, of\n%s", target, got, want, src)
		}
	}
}

func answeredOn(t *testing.T, src, want, target string) (string, bool) {
	t.Helper()
	got, err := runOnMayFail(t, src, target)
	if why, refused := strings.CutPrefix(want, "!"); refused {
		if err == nil {
			return "accepted, printing " + got, false
		}
		return err.Error(), strings.Contains(err.Error(), why)
	}
	if err != nil {
		return err.Error(), false
	}
	return got, got == want
}

// notWithout is asked while a fault stands: the program no longer does what answersOn held it to.
func notWithout(t *testing.T, src, want, target string) {
	t.Helper()
	defer func() { _ = recover() }() // a compiler that stops does not either
	if got, ok := answeredOn(t, src, want, target); ok {
		t.Errorf("%s: with the fault it still gives %s, of\n%s", target, got, src)
	}
}

// A TABLE OF A CLAIM'S PROOF IS MADE AGAIN where the program asks for it: the proof is put away with all it made, and the table was given back out of it, a value nothing defines, which stopped the compiler.
func TestATableOfATrialIsMadeAgain(t *testing.T) {
	const src = `use io
use os
fn here(b ∈ Array(0..255), p ∈ Array(0..255), i ∈ Nat) (r ∈ Bool) {
    if i > len(b) - len(p) { false } else {
        loop j = 0 { j >= len(p) -> true; b[i + j] != p[j] -> false; else -> again(j + 1) }
    }
}
fn next(b ∈ Array(0..255), p ∈ Array(0..255), i ∈ Nat) (r ∈ Nat) where i <= len(b) ensure i <= r && r <= len(b) {
    loop i = i { i >= len(b) -> i; here(b, p, i) -> i; else -> again(i + 1) }
}
fn fits(t ∈ Array(String), sep ∈ String) (Bool) {
    p = utf8_encode(sep)
    m = len(t)
    loop i = 0 {
        i >= m -> true
        else -> {
            b = utf8_encode(t[i] ++ sep)
            f = next(b, p, 0)
            if f == len(b) { again(i + 1) } else { false }
        }
    }
}
fn join(t ∈ Array(String), sep ∈ String) (String) where fits(t, sep) {
    loop i = 0, s = "" { i >= len(t) -> s; else -> again(i + 1, s ++ t[i]) }
}
export fn main() {
    t = array { decimal(len(os.Args()) % 2) ++ "a", "1" }
    x = decimal(len(os.Args()) % 2)
    io.print_line(if fits(t, "/") { join(t, "/") } else { "n" })
}
`
	answersOn(t, src, "n", "go")
	if !planted.Due(t) {
		return
	}
	eval.PlantTableOfATrialKept = true
	notWithout(t, src, "n", "go")
	eval.PlantTableOfATrialKept = false
}

// A PAGE'S OWN NAMES ARE NO MODULES. `let … in` of an expression began with a word the printer read as a module's name, and imported it.
func TestATextIsReadInsideAnExpression(t *testing.T) {
	const src = `use io

fn show(t ∈ Array(0..255)) (String) { if utf8_valid(t) { utf8_decode(t) } else { "?" } }

export fn main() {
    loop n = 0 {
        n > 2 -> ()
        else -> { io.print_line(show(alloc(array { 97 + n : _ ∈ 0..n }))); again(n + 1) }
    }
}
`
	answersOn(t, src, "a bb ccc", "go", "browser")
	if !planted.Due(t) {
		return
	}
	js.PlantLetIsAModule = true
	notWithout(t, src, "a bb ccc", "browser")
	js.PlantLetIsAModule = false
}

// A `}` THAT CLOSES NOTHING ENDS NO FILE: what followed was not read, and a module lost the rest of its names in silence.
func TestABraceTooManyIsRefused(t *testing.T) {
	const src = `use io
fn f(n ∈ 0..9) (0..9) { n }
}
export fn main() { io.print_int(f(3)) }
`
	answersOn(t, src, "!closes nothing", "go")
	if !planted.Due(t) {
		return
	}
	core.PlantBraceEndsFile = true
	notWithout(t, src, "!closes nothing", "go")
	core.PlantBraceEndsFile = false
}

// AN OPERAND OF A CLAIM IS THE VALUE IT IS, and has its place when the claim is whole. A function of the logic opened in one claim named its table by its place there, and in the next, where the place was another's, the compiler stopped.
func TestATermIsOfItsValueInAnyClaim(t *testing.T) {
	const src = `use io
fn summed(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { summed(t, n - 1) + t[n - 1] } }
fn total(t, n) { summed(array { t[k] : k ∈ 0..len(t) - 1 }, n) }
fn f(z ∈ 0..5, t ∈ Array(0..9)) (r ∈ Int) where len(t) <= 100
    ensure z <= 5 && r == total(array { t[k] : k ∈ 0..len(t) - 1 }, len(t)) {
    loop i = 0, s = 0 invariant i <= len(t) && s == total(array { t[k] : k ∈ 0..len(t) - 1 }, i) { i >= len(t) -> s; else -> again(i + 1, s + t[i]) } }
export fn main() { io.print_int(f(3, array { 5, 7, 9 })) }
`
	const wrong = `use io
fn summed(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { summed(t, n - 1) + t[n - 1] } }
fn total(t, n) { summed(array { t[k] : k ∈ 0..len(t) - 1 }, n) }
fn f(z ∈ 0..5, t ∈ Array(0..9)) (r ∈ Int) where len(t) <= 100
    ensure z <= 5 && r == total(array { t[k] : k ∈ 0..len(t) - 1 }, len(t)) { 0 }
export fn main() { io.print_int(f(3, array { 5, 7, 9 })) }
`
	answersOn(t, src, "21", "go", "windows")
	answersOn(t, wrong, "!does not establish", "go")
	if !planted.Due(t) {
		return
	}
	eval.PlantOperandByPlace = true
	notWithout(t, src, "21", "go")
	eval.PlantOperandByPlace = false
}

// ONE COMPUTATION HAS ONE TEXT, however it was staged: what its claims rest on, a constant and the table that holds it are no part of what it computes. `if fits(t, s) { join(t, s) }` was refused, the condition asked twice being two.
func TestAConditionAskedTwiceIsOneCondition(t *testing.T) {
	const src = `use io
use os
fn next(b ∈ Array(0..255), p ∈ Array(0..255), i ∈ Nat) (r ∈ Nat) where i <= len(b) && len(p) == 1 ensure i <= r && r <= len(b) {
    loop i = i { i >= len(b) -> i; b[i] == p[0] -> i; else -> again(i + 1) }
}
fn fits(t ∈ Array(String), sep ∈ String) (Bool) {
    p = utf8_encode(sep)
    m = len(t)
    if len(p) != 1 { false } else {
    loop i = 0 { i >= m -> true; else -> { b = utf8_encode(t[i]); if next(b, p, 0) == len(b) { again(i + 1) } else { false } } } }
}
fn join(t ∈ Array(String), sep ∈ String) (String) where fits(t, sep) { sep }
export fn main() { x = decimal(len(os.Args()) % 2); t = array { x ++ "a", x }; io.print_line(if fits(t, "/") { join(t, "/") } else { "n" }); io.print_line(if fits(t, "1") { join(t, "1") } else { "n" }) }
`
	// A linked list reversed in place, proven. A list is a table of links: the cell after k is next[k], and 8, no cell, is its end; at(next, h, k) is the k-th cell from h. reverse turns the m cells from h,
	// a the table as it was given, and answers the last cell, now the first; up is why a table in which each cell's link is to the one above it is a list of all 8.
	const linked = `use io

fn at(next ∈ Array(0..8), h ∈ 0..8, k ∈ Nat) (Int) { if k == 0 { h } else { if at(next, h, k - 1) == 8 { 8 } else { next[at(next, h, k - 1)] } } }

fn reverse(a ∈ Array(0..8), next ∈ Array(0..8) inout, h ∈ 0..8, m ∈ 0..8) (r ∈ 0..8)
        where len(a) == 8 && len(next) == 8 && (∀ j ∈ 0..7 : next[j] == a[j]) &&
              at(a, h, m) == 8 && (∀ k ∈ 0..m-1 : at(a, h, k) != 8) &&
              (∀ i ∈ 0..m-1 : ∀ j ∈ 0..m-1 : i < j ⇒ at(a, h, i) != at(a, h, j))
        ensure (m > 0 ⇒ r == at(a, h, m - 1) && next'[h] == 8) && (m == 0 ⇒ r == 8) &&
               (∀ j ∈ 1..m-1 : next'[at(a, h, j)] == at(a, h, j - 1)) {
    loop p = h, r = 8, n = 0
        invariant n <= m && p == at(a, h, n) && (n == 0 ⇒ r == 8) && (n > 0 ⇒ r == at(a, h, n - 1)) &&
                  (∀ j ∈ n..m-1 : next[at(a, h, j)] == a[at(a, h, j)]) &&
                  (n > 0 ⇒ next[h] == 8) && (∀ j ∈ 1..n-1 : next[at(a, h, j)] == at(a, h, j - 1)) {
        p == 8 -> r
        else -> { q = next[p]; next[p] := r; again(q, p, n + 1) }
    }
}

fn show(next ∈ Array(0..8), h ∈ 0..8) () where len(next) == 8 {
    loop p = h, n = 0 {
        p == 8 || n >= 8 -> ()
        else -> { io.print_int(p); again(next[p], n + 1) }
    }
}

fn up(a ∈ Array(0..8), m ∈ 0..7) () where len(a) == 8 && (∀ j ∈ 0..7 : a[j] == j + 1) ensure ∀ k ∈ 0..m : at(a, 0, k) == k {
    if m > 0 { assert up(a, m - 1) }
}

export fn main() () {
    a = array { k + 1 : k ∈ 0..7 }
    var next := array { a[k] : k ∈ 0..7 }
    show(next, 0)
    assert up(a, 7)
    first = reverse(a, next, 0, 8)
    show(next, first)
}
`
	answersOn(t, src, "/ n", "go", "windows")
	answersOn(t, linked, "0 1 2 3 4 5 6 7 7 6 5 4 3 2 1 0", "go")
	if !planted.Due(t) {
		return
	}
	ir.PlantClaimsOperandsWritten = true
	notWithout(t, src, "/ n", "go")
	ir.PlantClaimsOperandsWritten = false
}

// A CLAIM TRUE BY ITS CONSTANTS ALONE IS NO CLAIM, so a loop that makes one is run while compiling; and a proof with no claim left in it is taken out.
func TestATableOfTextsIsReadInALoopThatIsRun(t *testing.T) {
	const src = `use io
use split
export fn main() { io.print_line(split.join(array { "a", "b" }, ", ")) }
`
	const held = `use io
fn fits(t ∈ Array(String), sep ∈ String) (Bool) { b = utf8_encode(t[0]); loop i = 0 { i >= len(b) -> true; b[i] == 98 -> false; else -> again(i + 1) } }
fn join(t ∈ Array(String), sep ∈ String) (String) where fits(t, sep) { t[0] }
export fn main() { io.print_line(join(array { "a", "b" }, ",")) }
`
	answersOn(t, src, "a, b", "go", "windows")
	answersOn(t, held, "a", "go")
	if !planted.Due(t) {
		return
	}
	eval.PlantLoopNotOpened = true // a claim's loop of known rounds is its rounds, and then neither claim is left (comparing-2026-12-30)
	eval.PlantPlainClaimOwed = true
	notWithout(t, src, "a, b", "go")
	eval.PlantPlainClaimOwed = false
	ir.PlantEmptyProofStays = true
	notWithout(t, held, "a", "go")
	ir.PlantEmptyProofStays = false
	eval.PlantLoopNotOpened = false
}

// WHAT A COMPARISON SAID IS OF ITS VALUES. Two texts compared with one, by `||`: the first arm's fact was dropped by its name, which the second had given another.
func TestTwoTextsAreComparedWithOne(t *testing.T) {
	const src = `use io
use os
fn f(s ∈ String, t ∈ String, x ∈ String) (Int) { if s == x || t == x { 1 } else { 0 } }
fn g(s ∈ String, t ∈ String, x ∈ String) (Int) { if s != x && s != t { 1 } else { 0 } }
export fn main() {
    a = decimal(len(os.Args()) % 2)
    io.print_int(f(a, a ++ "b", a ++ "b") * 1000 + f(a, a ++ "b", "c") * 100 + g(a, a, a ++ "b") * 10 + g(a, "c", "d"))
}
`
	answersOn(t, src, "1001", "go", "windows")
	if !planted.Due(t) {
		return
	}
	ir.PlantDiagonalFactByName = true
	notWithout(t, src, "1001", "go")
	ir.PlantDiagonalFactByName = false
}

// A TABLE THAT OUTLIVES WHO LENT IT A WORD HAS ITS OWN: a round's table of texts gives one to a table beside the loop, and dies.
func TestATableKeepsAWordOfARoundsTable(t *testing.T) {
	const src = `use io
use os
fn parts(s ∈ String) (Array(String)) { alloc(array { s ++ "a", s ++ "b" }) }
export fn main() {
    n = len(os.Args()) % 2
    var names := array { "" : _ ∈ 0..3 }
    loop i = 0 invariant len(names) == 4 { i >= 3 -> io.print_line(names[1]); else -> { p = parts(decimal(i + n)); names[i] := p[1]; again(i + 1) } }
}
`
	const moved = `use io
use os
export fn main() {
    n = len(os.Args()) % 2
    var names := array { "" : _ ∈ 0..3 }
    loop i = 0 invariant len(names) == 4 { i >= 3 -> io.print_line(names[1] ++ names[2]); else -> { p = alloc(array { decimal(i + n + k) ++ "a" : k ∈ 0..1 }); names[i] := p[1]; names[2] := names[0]; again(i + 1) } }
}
`
	answersOn(t, src, "2b", "go", "windows")
	answersOn(t, moved, "3a2a", "go", "windows")
	if !planted.Due(t) {
		return
	}
	ir.PlantPutPastItsOwner = true
	notWithout(t, src, "2b", "windows")
	ir.PlantPutPastItsOwner = false
}

// A TABLE PUT IN ANOTHER IS THE TABLE IT WAS THEN (ADR 0205, P3): a store into it after, where the other is still read, answered 14 for 12 (the book's finding 383).
func TestATablePutInATableStaysWhatItWas(t *testing.T) {
	const src = `use io
export fn main() {
    var line := array { 5, 5 }
    t = alloc(array { line, array { 1 } })
    line[0] := 7
    r = t[0]
    io.print_int((if len(r) > 0 { r[0] } else { 0 }) + line[0])
}
`
	const copied = `use io
export fn main() {
    var line := array { 5, 5 }
    t = alloc(array { alloc(line), array { 1 } })
    line[0] := 7
    r = t[0]
    io.print_int((if len(r) > 0 { r[0] } else { 0 }) + line[0])
}
`
	const fresh = `use io
export fn main() {
    var all := array { array { 0 } : _ ∈ 0..2 }
    loop i = 0 invariant len(all) == 3 { i >= 3 -> (); else -> { l = { var line := array { 5, 5 }; line[0] := i; line }; all[i] := l; again(i + 1) } }
    r = all[1]
    io.print_int(if len(r) > 0 { r[0] } else { 0 })
}
`
	answersOn(t, src, "!was put in another before this store", "go", "windows", "browser")
	answersOn(t, copied, "12", "go", "windows", "browser")
	answersOn(t, fresh, "1", "go", "windows")
	if !planted.Due(t) {
		return
	}
	ir.PlantHeldWrittenOver = true
	notWithout(t, src, "!was put in another before this store", "go")
	ir.PlantHeldWrittenOver = false
}

// A SET OF RECORDS WITH A CLAIM OF ITS OWN IS A PAYLOAD'S: `p.lo` in the claim is p's field, the binder deciding what a.b is, there as in a body.
func TestASetOfRecordsIsAPayload(t *testing.T) {
	const src = `use io
use os
set Pair = record { lo ∈ 0..100, hi ∈ 0..100 }
set Span = set { p ∈ Pair : p.lo <= p.hi }
fn make(n ∈ 0..9) (Option(Span)) { if n == 3 { 'none } else { 'some(record { lo : n, hi : n + 3 }) } }
export fn main() { n = len(os.Args()) % 9; case make(n) { 'none -> io.print_int(0); 'some(p) -> { assert p.lo <= p.hi; io.print_int(p.hi) } } }
`
	const wrong = `use io
use os
set Pair = record { lo ∈ -9..100, hi ∈ -9..100 }
set Span = set { p ∈ Pair : p.lo <= p.hi }
fn make(n ∈ 0..9) (Option(Span)) { if n == 3 { 'none } else { 'some(record { lo : n, hi : n - 1 }) } }
export fn main() { n = len(os.Args()) % 9; case make(n) { 'none -> io.print_int(0); 'some(p) -> { assert p.lo <= p.hi; io.print_int(p.hi) } } }
`
	answersOn(t, src, "4", "go", "windows")
	answersOn(t, wrong, "!the body does not establish its `ensure`, result ∈ Option(set { p ∈ record", "go")
	if !planted.Due(t) {
		return
	}
	core.PlantFieldInClaimUnread = true
	notWithout(t, src, "4", "go")
	core.PlantFieldInClaimUnread = false
}

// WHAT A STORE SAYS OF A BUFFER IS OF THAT BUFFER. A definition opened at numbers and at a variant makes two tables at one place of the source.
func TestADefinitionsTableIsOfItsCallsSet(t *testing.T) {
	const src = `use io
fn g(n, z, f) { var a := array { z : _ ∈ 0..1 }
    a[n] := f(n)
    a[0] }
export fn main() { loop r = 0 { r >= 2 -> (); else -> {
    io.print_int(g(r, 0, fn(x) { x + 5 }))
    io.print_int(case g(r, 'none, fn(x) { 'some(x + 7) }) { 'none -> 0; 'some(x) -> x })
    again(r + 1) } } }
`
	answersOn(t, src, "5 7 0 0", "go", "windows")
	if !planted.Due(t) {
		return
	}
	eval.PlantShapeOfThePlace = true
	notWithout(t, src, "5 7 0 0", "go")
	eval.PlantShapeOfThePlace = false
}

// A ROW IS A TABLE, whose elements are owed its set as any table's: read out of a `var` table of tables it was asked nothing, and the program stopped as a claim nobody was asked of (the book's finding 384).
func TestARowIsInItsSet(t *testing.T) {
	const src = `use io
fn head(r ∈ Array(0..255)) (0..255) { if len(r) > 0 { r[0] } else { 0 } }
export fn main() {
    var all := array { array { 0 } : _ ∈ 0..1 }
    all[0] := array { 5, 5 }
    io.print_int(head(all[0]))
}
`
	const wrong = `use io
fn head(r ∈ Array(0..255)) (0..255) { if len(r) > 0 { r[0] } else { 0 } }
export fn main() {
    var all := array { array { 0 } : _ ∈ 0..1 }
    all[0] := array { 5, 500 }
    io.print_int(head(all[0]))
}
`
	answersOn(t, src, "5", "go", "windows", "browser")
	answersOn(t, wrong, "!head's parameter r is in Array(0..255), and is given a value outside it", "go")
	if !planted.Due(t) {
		return
	}
	eval.PlantRowUnasked = true
	notWithout(t, wrong, "!head's parameter r is in Array(0..255), which is not proven here", "go")
	eval.PlantRowUnasked = false
}

// WHAT A MAP HOLDS IS AS ITS TYPE SAYS: a table of fives was bytes and the map one of words, which Go does not build. Windows makes its own maps, of words, and says so.
func TestATableInAMapIsAsTheMapHoldsIt(t *testing.T) {
	const src = `use io
export fn main() {
    var m := map(4)
    var line := array { 5, 5 }
    line[0] := 7
    m[1] := line
    case m[1] { 'some(r) -> io.print_int(len(r)); 'none -> io.print_int(9) }
}
`
	answersOn(t, src, "2", "go", "browser")
	answersOn(t, src, "!a map whose values are tables is not built on windows", "windows")
	if !planted.Due(t) {
		return
	}
	ir.PlantMapRowsApart = true
	notWithout(t, src, "2", "go")
	ir.PlantMapRowsApart = false
	ir.PlantMapOfTablesUntold = true
	notWithout(t, src, "!a map whose values are tables", "windows")
	ir.PlantMapOfTablesUntold = false
}

// TestASizeIsFoundWhereItWasAsked: what is proven of a table's size in the function with its claims is brought back to the statement it was asked of, where a pass between has numbered the function again (a residue's product); by the number it was refused, or another
// difference would have had the answer.
func TestASizeIsFoundWhereItWasAsked(t *testing.T) {
	const src = `use io
use os
use go/bytes
fn after(b ∈ Array(0..255), at ∈ Nat, n ∈ Nat) (String) where len(b) <= 2^20 && at <= len(b) - n {
    f = alloc(array { b[at + n + k] : k ∈ 0..len(b) - n - at - 1 })
    if utf8_valid(f) { utf8_decode(f) } else { "?" }
}
export fn main() {
    k = len(os.Args()) % 3
    h = ((k + 14695981039346656037) * 1099511628211) mod 2^64
    io.print_int(h % 7)
    b = utf8_encode("abcde")[0:5]
    w = utf8_encode(if len(os.Args()) % 2 == 3 { "x" } else { "bc" })
    i = bytes.Index(b, w)
    io.print_line(if i < 0 { "none" } else { after(b, i, len(w)) })
}
`
	got, ok := answeredOn(t, src, "6 de", "go")
	if !ok {
		t.Errorf("it answers %q", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantSizeByItsNumber = true
	defer func() { ir.PlantSizeByItsNumber = false }()
	if _, ok := answeredOn(t, src, "6 de", "go"); ok {
		t.Error("brought back by its number it is found all the same")
	}
}

// THE SIZE OF AN ALLOCATION IS A CLAIM: what the intervals do not say of it the prover is asked, as it is of an operation's fit.
func TestASizeIsAClaim(t *testing.T) {
	const src = `use io
use os

export fn main() {
    b = utf8_encode("abcde")[0:5]
    lo = len(os.Args()) % 3
    hi = (lo * 7 + 3) % 6
    io.print_line({ if lo > hi { "" } else { f = b[lo:hi]
if utf8_valid(f) { utf8_decode(f) } else { "?" } } })
}
`
	const stated = `use io
use os
set Ends = set { t ∈ Array(Nat) : len(t) >= 2 && t[0] <= t[1] && t[1] <= 5 }
fn cut(b ∈ Array(0..255), e ∈ Ends) (String) where len(b) == 5 {
    f = b[e[0]:e[1]]
if utf8_valid(f) { utf8_decode(f) } else { "?" }
}
export fn main() {
    n = len(os.Args()) % 3
    io.print_line(cut(utf8_encode("abcde")[0:5], alloc(array { k + n : k ∈ 0..2 })))
}
`
	// what follows a part of a table: a claim of the definition says it is inside, and once proven it is gone from the text
	const owed = `use io
use os
use go/bytes
fn after(b ∈ Array(0..255), at ∈ Nat, n ∈ Nat) (String) where len(b) <= 2^20 && at <= len(b) - n {
    f = alloc(array { b[at + n + k] : k ∈ 0..len(b) - n - at - 1 })
    if utf8_valid(f) { utf8_decode(f) } else { "?" }
}
export fn main() {
    b = utf8_encode("abcde")[0:5]
    w = utf8_encode(if len(os.Args()) % 2 == 3 { "x" } else { "bc" })
    i = bytes.Index(b, w)
    io.print_line(if i < 0 { "none" } else { after(b, i, len(w)) })
}
`
	const wrong = `use io
use os
export fn main() {
    n = len(os.Args()) % 3
    m = (n * 7 + 3) % 6
    io.print_int(len(alloc(array { k : k ∈ 0..n - m })))
}
`
	answersOn(t, src, "bcd", "go", "windows")
	answersOn(t, stated, "b", "go", "windows")
	answersOn(t, owed, "de", "go")
	answersOn(t, wrong, "!cannot be proven to have a size", "go")
	if !planted.Due(t) {
		return
	}
	ir.PlantSizeUnasked = true
	notWithout(t, src, "bcd", "go")
	ir.PlantSizeUnasked = false
	ir.PlantSizeWithoutClaims = true
	notWithout(t, owed, "de", "go")
	ir.PlantSizeWithoutClaims = false
}

// A CELL HOLDS ITS VALUE AS ITSELF: a text left by a function the host calls was stored as a word, which clang refuses.
func TestATextIsLeftInACellByACallback(t *testing.T) {
	const src = `use io
use windows/winuser
export fn main() {
    var last := "none"
    var n := 0
    var any := false
    ignore(winuser.EnumWindows(fn(h) { n := if n < 3 { n + 1 } else { n }; last := decimal(n) ++ "!"; any := true; if n < 3 { 1 } else { 0 } }))
    io.print_line(last)
    io.print_line(if any { "yes" } else { "no" })
}
`
	answersOn(t, src, "3! yes", "windows")
	if !planted.Due(t) {
		return
	}
	llvm.PlantOwnCellAWord = true
	notWithout(t, src, "3! yes", "windows")
	llvm.PlantOwnCellAWord = false
}

// beside builds and runs main.oro among other files, on Go.
func beside(t *testing.T, files map[string]string) (string, error) {
	t.Helper()
	return besideAs(t, "main.oro", files)
}

// besideAs is beside of the program in the file main.
func besideAs(t *testing.T, main string, files map[string]string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	for n, text := range files {
		p := filepath.Join(dir, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	art, mk := artifact(dir, "go")
	cmd, err := built(mk, func() error {
		return run("../../targets", filepath.Join(dir, main), "go", art, "../../lib", false, false, "")
	})
	if err != nil {
		return "", err
	}
	b, err := cmd.Output()
	return strings.Join(strings.Fields(string(b)), " "), err
}

// A MODULE'S FAULT IS TOLD TO WHO USES IT: one alias for two paths in a fragment refused every program of the folder, one that names nothing of it included (the book's finding 385).
func TestAnAliasOfTwoModulesIsItsModulesFault(t *testing.T) {
	const crate = "provides go crate {\n    use go/bytes as b\n    use go/strings as b\n    pub fn new(s ∈ go.bytestring) (r ∈ b.Buffer) ensure r ↦ _ { host expr \"bytes.NewBufferString(${s})\" import \"bytes\" }\n}\n"
	alone := map[string]string{"main.oro": "use io\nexport fn main() { io.print_int(3) }\n", "crate/go.oro": crate}
	if got, err := beside(t, alone); err != nil || got != "3" {
		t.Errorf("a program that names nothing of it: %s, %v", got, err)
	}
	used := map[string]string{"main.oro": "use io\nuse crate\nexport fn main() { ignore(crate.new); io.print_int(3) }\n", "crate/go.oro": crate}
	if _, err := beside(t, used); err == nil || !strings.Contains(err.Error(), "module crate, which the program uses, binds b to both go/bytes and go/strings") {
		t.Errorf("a program that uses it: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantTwiceInOneScopeRefusesAll = true
	defer func() { emit.PlantTwiceInOneScopeRefusesAll = false }()
	if _, err := beside(t, alone); err == nil {
		t.Error("the fault refuses nobody")
	}
}

// A PATH NAMES ONE MODULE (ADR 0166): tea.oro and what a target provides of `tea` were two under one name, the file taken in silence (the book's finding 386).
func TestAPathNamesOneModule(t *testing.T) {
	files := map[string]string{"main.oro": "use io\nuse tea\nexport fn main() { io.print_int(tea.leaf(3)) }\n", "tea.oro": "pub fn leaf(n ∈ 0..9) (0..9) { n }\n",
		"tea/go.oro": "provides go tea {\n    pub fn brew(n ∈ 0..9) (0..18) pure { host expr \"(${n} * 2)\" }\n}\n"}
	if _, err := beside(t, files); err == nil || !strings.Contains(err.Error(), "tea is two modules: the file ") {
		t.Errorf("a file and a target's part of one name: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantFileHidesFragment = true
	defer func() { core.PlantFileHidesFragment = false }()
	if got, err := beside(t, files); err != nil || got != "3" {
		t.Errorf("the fault takes the file in silence: %s, %v", got, err)
	}
}

// A MODULE SAYS WHAT IT HIDES (hamza, 2026-12-31): a person's own sort.oro beside the program is the module `sort`, and what is asked of the library's is refused with both files named.
func TestAModuleSaysWhatItHides(t *testing.T) {
	const main = "use io\nuse sort\nexport fn main() { io.print_int(sort.WHAT) }\n"
	own := func(what string) map[string]string {
		return map[string]string{"main.oro": strings.Replace(main, "WHAT", what, 1), "sort.oro": "pub fn mine(n ∈ 0..9) (0..9) { n }\n"}
	}
	if got, err := beside(t, own("mine(4)")); err != nil || got != "4" {
		t.Errorf("one's own module is the nearest: %s, %v", got, err)
	}
	lacks := own("count(array { 1, 1 }, 2, 1)")
	if _, err := beside(t, lacks); err == nil || !strings.Contains(err.Error(), "module sort has no member count. It is ") || !strings.Contains(err.Error(), "/sort.oro, which is found before ../../lib/sort.oro") {
		t.Errorf("the library's is hidden: %v", err)
	}
	if _, err := beside(t, map[string]string{"main.oro": strings.Replace(main, "WHAT", "no_such(1)", 1)}); err == nil || strings.Contains(err.Error(), "is found before") {
		t.Errorf("nothing is hidden, and it says so: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantHiddenUnsaid = true
	defer func() { core.PlantHiddenUnsaid = false }()
	if _, err := beside(t, lacks); err == nil || strings.Contains(err.Error(), "is found before") {
		t.Errorf("the fault says nothing of it: %v", err)
	}
}

// A LIBRARY IS NOT THE PROGRAM'S TO CHANGE: a name is looked up from where it is written, so what a library's module uses is the library's, whatever files stand beside the program. Where the program uses a file of
// its own of that path, one path would be two modules, and both are named. And a program is no module, so fold.oro that uses `fold` has the library's.
func TestALibraryIsNotTheProgramsToChange(t *testing.T) {
	const main = "use io\nuse format\nexport fn main() { io.print_line(format.in_base(255, 16)) }\n"
	const own = "pub fn letter(c ∈ 0..127) (Bool) { c == 0 }\npub fn digit(c ∈ 0..127) (Bool) { c == 0 }\n"
	if got, err := beside(t, map[string]string{"main.oro": main, "chars.oro": own}); err != nil || got != "ff" {
		t.Errorf("a file of the program's that it does not use: %q, %v", got, err)
	}
	both := map[string]string{"main.oro": strings.Replace(strings.Replace(main, "use io\n", "use io\nuse chars\n", 1), "format.in_base(255, 16)", "if chars.digit(48) { \"a\" } else { format.in_base(255, 16) }", 1), "chars.oro": own}
	refused := func() bool {
		_, err := beside(t, both)
		return err != nil && strings.Contains(err.Error(), "chars is two modules here: ") && strings.Contains(err.Error(), "/chars.oro, which the program uses, and ../../lib/chars.oro, which the library's module format uses")
	}
	if !refused() {
		t.Error("one path, two files, and it is not said")
	}
	fold := map[string]string{"fold.oro": "use io\nuse fold\nexport fn main() { io.print_int(fold.over(array { 1, 2, 3 }, fold.sum())) }\n"}
	if got, err := besideAs(t, "fold.oro", fold); err != nil || got != "6" {
		t.Errorf("fold.oro that uses `fold`: %q, %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantLibrarySeesTheProgram = true
	still := refused()
	core.PlantLibrarySeesTheProgram = false
	if still {
		t.Error("PlantLibrarySeesTheProgram: refused all the same")
	}
	core.PlantProgramIsAModule = true
	_, err := besideAs(t, "fold.oro", fold)
	core.PlantProgramIsAModule = false
	if err == nil {
		t.Error("PlantProgramIsAModule: it has the library's all the same")
	}
}

// A TABLE FILLED IN A LOOP HAS THE SET ITS HEADER CLAIMS. What a claim says of every element is tried as what the loop that makes the table keeps, and the set is asked where it
// stands and not of the storage, which was zeros first: `var t := array { 1 : _ }` filled with 1 + i / 20 was refused Array(1..9), "its elements are [0, 6]".
func TestATableFilledHasItsClaimedSet(t *testing.T) {
	src := func(set, value, use string) string {
		return "use io\nuse os\nfn s(n ∈ 0..100) (Array(" + set + ")) {\n    var t := array { " + map[bool]string{true: "(0, 1)", false: "1"}[strings.Contains(set, "×") || strings.HasPrefix(set, "(")] + " : _ ∈ 0..n }\n" +
			"    loop i = 0 invariant len(t) == n + 1 { i > n -> t; else -> { t[i] := " + value + "; again(i + 1) } }\n}\nexport fn main() { t = s(len(os.Args()) % 5 + 40); " + use + " }\n"
	}
	one := src("1..9", "1 + i / 20", "io.print_int(t[0] * 10 + t[25])")
	two := src("(0..7, 1..9)", "(i % 8, 1 + i % 9)", "(a, b) = t[10]; io.print_int(a * 10 + b)")
	answersOn(t, one, "12", "go", "windows")
	answersOn(t, two, "22", "go", "windows")
	answersOn(t, src("1..9", "i / 20", "io.print_int(t[0])"), "!does not establish that its result is in Array(1..9)", "go")
	answersOn(t, src("(0..7, 1..7)", "(i % 8, 1 + i % 9)", "(a, b) = t[10]; io.print_int(a * 10 + b)"), "!does not establish that its result is in", "go")
	// the storage read before it is filled is zero, whatever it is claimed to be after
	answersOn(t, "use io\nuse os\nfn d(n ∈ 0..9) (Array(1..9)) { var t := array { 0 : _ ∈ 0..n }; io.print_int(t[0]); loop i = 0 { i > n -> t; else -> { t[i] := 1; again(i + 1) } } }\nexport fn main() { t = d(len(os.Args()) % 5); io.print_int(t[0]) }\n", "0 1", "go", "windows")
	answersOn(t, "fn d(n ∈ 0..9) (Array(1..9)) { var t := array { 0 : _ ∈ 0..n }; x = t[0]; assert x >= 1; loop i = 0 { i > n -> t; else -> { t[i] := 1; again(i + 1) } } }\nuse io\nexport fn main() { t = d(3); io.print_int(t[0]) }\n", "!an `assert` is false", "go")
	// and what a function is lent, given or leaves is asked as before
	answersOn(t, "use io\nuse os\nfn d(t ∈ Array(1..9), i ∈ Nat) (1..9) where i < len(t) { t[i] }\nexport fn main() { n = len(os.Args()) % 5; var t := array { 0 : _ ∈ 0..n }; x = d(t, n); t[0] := 1; io.print_int(x) }\n", "!d's parameter t is in Array(1..9)", "go")
	answersOn(t, "use io\nfn w(t ∈ Array(1..9) inout, i ∈ Nat) () where i < len(t) { t[i] := i / 20 }\nexport fn main() { var t := array { 3, 4 }; w(t, 1); io.print_int(t[1]) }\n", "!what it leaves in the buffer it is lent is in Array(1..9)", "go")
	if !planted.Due(t) {
		return
	}
	ir.PlantElementsClaimUntried = true
	ir.PlantZerosStayWritten = true // a table written whole has the set of what was stored (ir/fill.go)
	notWithout(t, two, "22", "go")
	ir.PlantZerosStayWritten = false
	ir.PlantElementsClaimUntried = false
}

// A TABLE HANDED TO A FUNCTION IS READ AT THE WIDTH IT WAS WRITTEN. A join's rows were written eight bytes each and given to a kept search reading four, which found none: on Windows every table is a
// pointer, and the host's type was asked for the width. Both the choice and the verifier know better now, and either alone is enough.
func TestATableHandedOnIsReadAtOneWidth(t *testing.T) {
	const src = `use relation as rel
use io
fn next(s) { s * 48271 % 2147483647 }
fn some(s0, n) {
    var t := array { 0 : _ ∈ 0..n - 1 }
    s = loop i = 0, s = s0 invariant 0 <= i { i >= n -> s; else -> { a = next(s); b = next(a); t[i] := rel.row(a / 64 % 6, b / 64 % 6); again(i + 1, b) } }
    (s, rel.of(alloc(t)))
}
export fn main() {
    loop k = 0, s0 = 7 {
        k >= 12 -> io.print_line("done")
        else -> {
            (s1, a) = some(s0, k)
            (s2, b) = some(s1, k + 7)
            u = rel.turned(b)
            n = case rel.compose(a, b) { 'some(t) -> len(t); 'none -> 99 }
            io.print_int(n * 100 + len(u))
            again(k + 1, s2)
        }
    }
}
`
	const want = "6 208 207 409 511 912 811 1311 1612 2013 1313 2014 done"
	answersOn(t, src, want, "go", "windows")
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantHeldByHostType, ir.PlantHandedWidthUnchecked = false, false }()
	// asked of bodies compiled apart, one that answers the table and one that is handed it, of a table whose set the prover alone knows: the one above is proven wherever it is held since armsChoice (2026-12-31)
	defer func(n int) { eval.CloseFrom, ir.PlantAnsweredWidthUnchecked = n, false }(eval.CloseFrom)
	eval.CloseFrom = 1
	const rests = `use time
use io
fn rests(n ∈ 0..100, m ∈ 0..1000000) (r ∈ Array(0..99)) ensure len(r) == n && (∀ j ∈ 0..n - 1 : 0 <= r[j] && r[j] <= 99) {
    var t := array { 0 : _ ∈ 0..n - 1 }
    loop i = 0 invariant 0 <= i && (∀ j ∈ 0..n - 1 : 0 <= t[j] && t[j] <= 99) { i >= n -> (); else -> { x = m + i * 7919; q = x / 100; t[i] := x - q * 100; again(i + 1) } }
    alloc(t)
}
fn after(t ∈ Array(0..99), v ∈ 0..99) (Int) {
    loop i = 0, s = 0 invariant 0 <= i && 0 <= s && s <= 200 * i { i >= len(t) || i >= 100 -> s; t[i] > v -> again(i + 1, s + t[i]); t[i] == v -> again(i + 1, s + 1); else -> again(i + 1, s + 2) }
}
export fn main() {
    loop k = 0 {
        k >= 4 -> io.print_line("done")
        else -> {
            m = time.unix() mod 1 + k * 1234
            a = rests(5 + k, m)
            b = rests(9, m + 3)
            io.print_int(after(a, 50) * 1000 + after(b, 20))
            io.print_int(after(b, 70) + after(a, 1))
            again(k + 1)
        }
    }
}
`
	const said = "139395 383 222506 558 306414 633 244311 445 done"
	answersOn(t, rests, said, "go", "windows")
	ir.PlantHeldByHostType = true
	answersOn(t, rests, said, "windows") // the verifier refuses the form, and another is taken
	ir.PlantAnsweredWidthUnchecked, ir.PlantHandedWidthUnchecked = true, true
	notWithout(t, rests, said, "windows")
	ir.PlantHeldByHostType = false
	answersOn(t, rests, said, "windows")
}
