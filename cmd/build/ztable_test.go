package main

import (
	"math/big"
	"strings"
	"testing"

	"oroboros/ir"
	"oroboros/ir/golang"
	"oroboros/ir/llvm"
	"oroboros/planted"
)

const ztable = `use io

// a prefix sum
fn show(a ∈ Array(0..1000)) {
    var s := array { 0 : _ ∈ 0..len(a) }
    loop i = 0 {
        i >= len(a) -> ()
        else -> { s[i + 1] := s[i] * 100000 + a[i]; again(i + 1) }
    }
    loop i = 0 {
        i > len(a) -> ()
        else -> { io.print_line(decimal(s[i])); again(i + 1) }
    }
}

// powers of a, an owned parameter that is stored
fn powers(a ∈ 2..1000) {
    var p := array { 0 : _ ∈ 0..19 }
    loop i = 0, x = 1 {
        i >= 20 -> ()
        else -> { p[i] := x; again(i + 1, x * a) }
    }
    io.print_line(decimal(p[5]) ++ " " ++ decimal(p[19]))
}

// Pascal's row: the middle of (1 + 1)^n, in place
fn row(n ∈ 1..200) {
    var c := array { 0 : _ ∈ 0..n }
    c[0] := 1
    loop i = 1 {
        i > n -> ()
        else -> {
            loop j = i {
                j < 1 -> ()
                else -> { c[j] := c[j] + c[j - 1]; again(j - 1) }
            }
            again(i + 1)
        }
    }
    io.print_line(decimal(c[n / 2]))
}

// a hole nothing wrote
fn holes() {
    var c := array { 0 : _ ∈ 0..9 }
    c[3] := 10^30
    io.print_line(decimal(c[2] + c[3]) ++ " " ++ decimal(c[2]))
}

// a literal past the word, and a rule of one
fn literal(i ∈ 0..2) {
    t = array { 1, 2^70, 0 - 3^50 }
    io.print_line(decimal(t[i]))
}
fn rule(k ∈ 0..9) {
    r = alloc(array { (j + 1)^40 : j ∈ 0..9 })
    io.print_line(decimal(r[k]))
}

// a table bound along a loop
fn fibs(n ∈ 1..300) {
    var t := array { 0 : _ ∈ 0..1 }
    t[1] := 1
    loop i = 0 {
        i >= n -> ()
        else -> { x = t[0] + t[1]; t[0] := t[1]; t[1] := x; again(i + 1) }
    }
    io.print_line(decimal(t[0]))
}

export fn main() {
    show(array { 1, 2, 3, 4, 5, 6, 7 })
    powers(7)
    row(100)
    holes()
    literal(1)
    rule(9)
    fibs(250)
}
`

// A TABLE IS REPRESENTED POSITION BY POSITION (ADR 0189 items 1, 2 and 4): ρ([0, n) → S) is
// [0, n) → ρ(S), so a table's element is a node of the rung's least fixed point and a store
// is no sink where nothing fixes the class. A prefix sum, powers kept in a table, Pascal's
// row and Fibonacci's pair in place, a hole nothing wrote, a literal and a rule past the
// word, on every target with an integer of any size; the values are math/big's. The faults:
//   - every class fixed at the word, as before: refused at the store;
//   - a boundary fixing nothing: an export's []int made of big integers;
//   - the zero fill the host's null: the hole's read fails;
//   - a stored object still written in place: the powers are all the last one.
func TestATableIsRepresentedPositionByPosition(t *testing.T) {
	var want []string
	say := func(v *big.Int) { want = append(want, v.String()) }
	pow := func(a, n int64) *big.Int { return new(big.Int).Exp(big.NewInt(a), big.NewInt(n), nil) }
	s := new(big.Int)
	say(s)
	for k := int64(1); k <= 7; k++ {
		s = new(big.Int).Add(new(big.Int).Mul(s, big.NewInt(100000)), big.NewInt(k))
		say(s)
	}
	say(pow(7, 5))
	say(pow(7, 19))
	say(new(big.Int).Binomial(100, 50))
	say(pow(10, 30))
	say(new(big.Int))
	say(pow(2, 70))
	say(pow(10, 40))
	a, b := new(big.Int), big.NewInt(1)
	for i := 0; i < 250; i++ {
		a, b = b, new(big.Int).Add(a, b)
	}
	say(a)
	expect := strings.Join(want, " ")
	for _, target := range []string{"go", "node", "java"} {
		if out, err := runOn(t, ztable, target); err != nil || out != expect {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, expect)
		}
	}
	const exported = `use io
use go
export fn sums(a ∈ Array(go.Word)) (Array(go.Word)) {
    var s := array { 0 : _ ∈ 0..len(a) }
    loop i = 0 { i >= len(a) -> (); else -> { s[i + 1] := s[i] + a[i]; again(i + 1) } }
    s
}
export fn main() { io.print_line(decimal(sums(array { 1, 2 })[2])) }
`
	if _, err := runOn(t, exported, "go"); err == nil {
		t.Error("an export's table of words is the words', and a sum past them is refused")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTableIsAWord = true
	_, err := runOn(t, ztable, "go")
	ir.PlantTableIsAWord = false
	if err == nil {
		t.Error("every class fixed at the word: the prefix sum should be refused")
	}
	ir.PlantBoundaryClassFree = true
	_, err = runOnMayFail(t, exported, "go")
	ir.PlantBoundaryClassFree = false
	if err == nil {
		t.Error("a boundary fixing nothing: []*big.Int where the export says []int should be refused")
	}
	const holes = `use io
export fn main() {
    var c := array { 0 : _ ∈ 0..9 }
    c[3] := 10^30
    io.print_line(decimal(c[2] + c[3]))
}
`
	for _, target := range []string{"go", "java", "node"} {
		ir.PlantZeroFillNil = true
		out, err := runOnMayFail(t, holes, target)
		ir.PlantZeroFillNil = false
		if err == nil && out == pow(10, 30).String() {
			t.Errorf("%s: the zero fill the host's: the read of a hole should fail", target)
		}
	}
	const powers = `use io
export fn main() {
    var p := array { 0 : _ ∈ 0..19 }
    loop i = 0, x = 1 { i >= 20 -> (); else -> { p[i] := x; again(i + 1, x * 1000) } }
    io.print_line(decimal(p[1]))
}
`
	if out, err := runOn(t, powers, "go"); err != nil || out != "1000" {
		t.Errorf("powers: printed %q, %v; want 1000", out, err)
	}
	ir.PlantStoredStillOwned = true
	out, err := runOn(t, powers, "go")
	ir.PlantStoredStillOwned = false
	if err == nil && out == "1000" {
		t.Error("a stored object written in place: p[1] should be another power")
	}
}

// A RESULT `Array(Int)` IS ρ OF ITS ELEMENTS (ADR 0189 item 3): prefix_sums over a table of
// any length answers the host's integers of any size, and over one of at most 2^20 entries
// the host's words, which one the proof. On JavaScript a sum in U past S, which its pair
// holds and no table does, is ℤ's. Its faults, with the export compiled whole, are
// cmd/gen's TestAResultTablesFaults.
func TestAResultTableIsRhoOfItsElements(t *testing.T) {
	prefix := func(where string) string {
		return `use io
export fn prefix_sums(t ∈ Array(0..255)) (Array(Int))` + where + ` {
    var s := array { 0 : _ ∈ 0..len(t)-1 }
    loop i = 0, acc = 0 {
        i < len(t) -> { s[i] := acc + t[i]; again(i + 1, acc + t[i]) }
        else -> s
    }
}
export fn main() {
    s = prefix_sums(array { 3, 4, 5 })
    if len(s) > 2 { io.print_line(decimal(s[0]) ++ " " ++ decimal(s[2])) } else { io.print_line("none") }
}
`
	}
	for _, where := range []string{"", " where len(t) <= 2^20"} {
		for _, target := range []string{"go", "browser", "java"} {
			if out, err := runOn(t, prefix(where), target); err != nil || out != "3 12" {
				t.Errorf("%s%s: printed %q, %v; want 3 12", target, where, out, err)
			}
		}
	}
}

// A SCOPE'S VALUE IS A JOIN OF THE RUNG: what a buffer's scope yields is its value, as an
// `if`'s arms are. Read as a word, a product past the word computed beside a buffer was
// refused at an export declared `Int`, whose result is ℤ. The fault is that reading.
func TestAScopesValueIsAJoinOfTheRung(t *testing.T) {
	const src = `use io
export fn f(n ∈ 0..10^12) (Int) {
    var b := array { 0 : _ ∈ 0..3 }
    b[0] := 1
    n * n * n + b[0]
}
export fn main() { io.print_line(decimal(f(10^12))) }
`
	const want = "1000000000000000000000000000000000001"
	for _, target := range []string{"go", "browser", "java"} {
		if out, err := runOn(t, src, target); err != nil || out != want {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantScopeNoJoin = true
	_, err := runOn(t, src, "go")
	ir.PlantScopeNoJoin = false
	if err == nil {
		t.Error("a scope's value read as a word: the program should be refused")
	}
}

// doubleTable is a table of products of two words, filled by one loop and read by another.
const doubleTable = `use io

fn sums(a ∈ Array(-2^62..2^62), b ∈ Array(-2^62..2^62)) where len(a) == len(b) && len(a) == 3 {
    var p := array { 0 : _ ∈ 0..len(a)-1 }
    loop k = 0 {
        k >= len(a) -> ()
        else -> { p[k] := a[k] * b[k]; again(k + 1) }
    }
    q = loop k = 0, s = 0 {
        k >= len(a) -> s
        else -> again(k + 1, (s + (p[k] >> 60)) mod 1000)
    }
    io.print_line(decimal((p[1] - 17) / 4611686018427387904) ++ " " ++ decimal(q) ++ " " ++ decimal(len(p)))
}

export fn main() { sums(array { 2^61 + 5, -2^60, 7 }, array { 2^62 - 1, 2^61 + 3, 2^62 }) }
`

// A TABLE OF THE DOUBLE WORD (ADR 0189 item 1): a class whose hull is in E and whose reads
// E computes is held as two digits a position, the residue map applied position by position,
// on Go, the JVM and windows, whose LLVM holds an i128; in ℤ on JavaScript, which has no E.
// The values are math/big's. The faults: no table the double word's, held in ℤ on Go and
// refused on windows; the digits stored swapped; W14 reading no such table, which must
// refuse the store.
func TestADoubleWordTable(t *testing.T) {
	a := []*big.Int{new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 61), big.NewInt(5)),
		new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 60)), big.NewInt(7)}
	b := []*big.Int{new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 62), big.NewInt(1)),
		new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 61), big.NewInt(3)), new(big.Int).Lsh(big.NewInt(1), 62)}
	s := new(big.Int)
	for k := range a {
		x := new(big.Int).Mul(a[k], b[k])
		s.Mod(s.Add(s, x.Rsh(x, 60)), big.NewInt(1000))
	}
	p1 := new(big.Int).Mul(a[1], b[1])
	p1.Quo(p1.Sub(p1, big.NewInt(17)), new(big.Int).Lsh(big.NewInt(1), 62))
	want := p1.String() + " " + s.String() + " 3"
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, doubleTable, target); err != nil || out != want {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTableNoDouble = true
	out, err := runOn(t, doubleTable, "go")
	_, errWin := runOn(t, doubleTable, "windows")
	ir.PlantTableNoDouble = false
	if err != nil || out != want {
		t.Errorf("no double word: Go should hold the table in ℤ: printed %q, %v", out, err)
	}
	if errWin == nil {
		t.Error("no double word: windows should refuse the table")
	}
	golang.PlantTableDigitsSwapped = true
	out, err = runOn(t, doubleTable, "go")
	golang.PlantTableDigitsSwapped = false
	if err == nil && out == want {
		t.Error("the digits stored swapped should print otherwise")
	}
	ir.PlantW14TableUnread = true
	_, err = runOn(t, doubleTable, "go")
	ir.PlantW14TableUnread = false
	if err == nil {
		t.Error("W14 reading no table of double words should refuse the store into one")
	}
}

// elemWidths holds values past each reading's end in each narrow carrier.
const elemWidths = `use io

fn show(k ∈ 0..9) {
    var b := array { 0 : _ ∈ 0..39 }
    var d := array { 0 : _ ∈ 0..39 }
    loop i = 0 {
        i >= 40 -> ()
        else -> { b[i] := k - i * 800; d[i] := k - i * 50000000; again(i + 1) }
    }
    io.print_line(decimal(b[39]) ++ " " ++ decimal(b[k]) ++ " " ++ decimal(d[39]))
}

export fn main() { show(3) }
`

// AN ELEMENT IS HELD IN THE LEAST CARRIER OF ITS SET on the LLVM layer too (ADR 0189 item
// 5): i8, i16 and i32, extended by the carrier's sign as they are read. The faults: every
// narrow element read unsigned, a negative one answering its residue; every element but a
// byte held in a word, where no i16 is stored.
func TestAnElementIsHeldInItsCarrier(t *testing.T) {
	const want = "-31197 -2397 -1949999997"
	for _, target := range []string{"go", "windows"} {
		if out, err := runOn(t, elemWidths, target); err != nil || out != want {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantElemUnsigned = true
	out, err := runOn(t, elemWidths, "windows")
	llvm.PlantElemUnsigned = false
	if err == nil && out == want {
		t.Error("every narrow element read unsigned: a negative one should be its residue")
	}
	ir.PlantElemsByteOrWord = true
	out, err = runOn(t, elemWidths, "windows")
	ir.PlantElemsByteOrWord = false
	if err != nil || out != want {
		t.Errorf("every element but a byte in a word: printed %q, %v; want %s", out, err, want)
	}
}
