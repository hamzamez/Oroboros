package main

import (
	"github.com/hamzamez/Oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A TABLE OF NUMERALS (ADR 0189 item 6; ir/ztable.go, ir/ownnum.go): where a target has no integer of any size of its own, an element past the word is K(ℕ*)'s numeral, a table,
// and the table of them owns each. cmd/build runs what these compile (TestRandomTablesOwnTheirNumerals, TestATableIsRepresentedPositionByPosition).
// They compare and do not print: a fault named builds every instance again, and rendering is most of them.
const pascal = `fn row(n ∈ 1..100) (Int) {
    var r := array { 0 : _ ∈ 0..100 }
    r[0] := 1
    loop m = 1 {
        m > n -> ()
        else -> { loop k = m { k < 1 -> (); else -> { r[k] := r[k] + r[k - 1]; again(k - 1) } }; again(m + 1) }
    }
    r[n / 2]
}
export fn f(n ∈ 1..100) (Bool) { row(n) > 10^25 }
`

func TestATableOfNumerals(t *testing.T) {
	frees := func() int {
		ll, err := genWin(t, pascal)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(ll, "num_free") + strings.Count(ll, "call i32 @HeapFree(") // the term is a function of the module where it is called often
	}
	all := frees()
	for _, p := range []struct {
		what  string
		plant *bool
	}{{"nothing a table holds freed", &ir.PlantNumeralsUnowned}, {"what a store writes over kept", &ir.PlantOverwrittenKept}} {
		*p.plant = true
		n := frees()
		*p.plant = false
		if n >= all {
			t.Errorf("%s: want fewer release sites than %d, got %d", p.what, all, n)
		}
	}
	if planted.Due(t) {
		ir.PlantRowDigitsUnread = true
		_, err := genWin(t, pascal)
		ir.PlantRowDigitsUnread = false
		if err == nil {
			t.Error("with no range of a row's digits the program should be refused")
		}
	}
	// a read used past a store to its place, and what is put in a table that is not the function's to give
	const kept = `fn pick(t ∈ Array(Int), i ∈ 0..3) (Int) where len(t) == 4 { t[i] }
export fn f(n ∈ 1..200) (Bool) {
    var b := array { 3 ^ n : _ ∈ 0..3 }
    x = b[0]
    b[0] := b[1] * 7
    b[2] := x
    x + pick(b, n % 4) > 10^20
}
`
	if _, err := genWin(t, kept); err != nil {
		t.Error(err)
	}
	for _, p := range []struct {
		what  string
		plant *bool
	}{{"a read kept past a store", &ir.PlantNumeralReadKept}, {"a value put as it is", &ir.PlantNumeralPutUncopied}, {"a read that is no one's", &ir.PlantNumeralReadUnborrowed}} {
		*p.plant = true
		_, err := genWin(t, kept)
		*p.plant = false
		if err == nil || !strings.Contains(err.Error(), "W11") {
			t.Errorf("%s: want W11's refusal, got %v", p.what, err)
		}
	}
}

// A CHOICE AMONG BORROWS IS A BORROW (ir/bigconst.go): an element read or the constant 0 is nobody's storage here, so nothing is copied for it.
func TestAChoiceAmongBorrowsIsABorrow(t *testing.T) {
	const src = `export fn f(n ∈ 1..200, i ∈ 0..7) (Bool) {
    var b := array { 0 : _ ∈ 0..3 }
    b[n % 4] := 3 ^ n
    x = if i <= 3 { b[i] } else { 0 }
    x + b[0] > 10^20
}
`
	copies := func() int {
		ll, err := genWin(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(ll, "@nat.copy(")
	}
	if n := copies(); n != 0 {
		t.Errorf("want no copy, got %d", n)
	}
	ir.PlantChoiceOfBorrowsOwned = true
	n := copies()
	ir.PlantChoiceOfBorrowsOwned = false
	if n == 0 {
		t.Error("with the constant spelled as fresh storage the element should be copied")
	}
}

// W11 ASKS WHAT BECOMES OF WHAT WAS MOVED (release.go): a numeral put in a table and used after is the table's, and only W11 stands between a pass that forgets and a read of freed memory.
func TestWhatIsMovedIsNoLongerOurs(t *testing.T) {
	const src = `export fn f(n ∈ 1..200) (Bool) {
    var b := array { 0 : _ ∈ 0..3 }
    x = 3 ^ n
    b[n % 4] := x
    b[0] := 7
    x > 10^20 && b[(n + 1) % 4] < 5
}
`
	ir.PlantNumeralPutUncopied = true
	defer func() { ir.PlantNumeralPutUncopied = false }()
	if _, err := genWin(t, src); err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("want W11's refusal, got %v", err)
	}
	ir.PlantW11MovedUnread = true
	_, err := genWin(t, src)
	ir.PlantW11MovedUnread = false
	if err != nil {
		t.Errorf("with W11 asking nothing of it: %v, so the case shows nothing", err)
	}
}

// AN ENTRY POINT'S TABLE IS ITS CALLER'S (ztable.go's tableClasses): C has no integer past the word, so a result past it is refused at the operation that leaves it.
func TestATableOfNumeralsStaysInside(t *testing.T) {
	const src = `export fn f(t ∈ Array(0..255)) (Array(Int)) {
    var s := array { 0 : _ ∈ 0..len(t)-1 }
    loop i = 0, a = 1 { i < len(t) -> { s[i] := a; again(i + 1, a * 300) }; else -> s }
}
`
	if _, err := genWin(t, src); err == nil || !strings.Contains(err.Error(), "in a * 300") {
		t.Errorf("want the product refused, got %v", err)
	}
	ir.PlantEntryTableOfNumerals = true
	_, err := genWin(t, src)
	ir.PlantEntryTableOfNumerals = false
	if err != nil && strings.Contains(err.Error(), "in a * 300") {
		t.Error("with an entry point's table free, the product should not be what is refused")
	}
}
