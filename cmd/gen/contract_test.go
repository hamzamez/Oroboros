package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A VALUE GIVEN TWICE HAS TWO OWNERS (ir/release.go, oneJoin; law-2026-12-14): `again(i + 1, b4, b3, b4, b1)` gives one storage to two variables at one place, which the pass and W11 both counted once. Each freed it,
// and windows' heap was corrupt: exit 0xC0000374, with the right answers printed first. Found by the first run of the random programs of big integers there.
func TestAValueGivenTwiceHasTwoOwners(t *testing.T) {
	const src = "export fn f(n ∈ 0..12, k ∈ 1..9) (Int) { loop i = 0, b1 = k, b2 = k, b3 = k * 10^50, b4 = k * 10^50 { i >= n -> b2; else -> again(i + 1, b4, b3, b4, b1) } }"
	if _, err := genWin(t, src); err != nil {
		t.Fatal(err)
	}
	ir.PlantGivenUncopied = true // what is given twice is then no one's, and left
	defer func() { ir.PlantGivenUncopied = false }()
	if _, err := genWin(t, src); err != nil {
		t.Errorf("given twice and not copied, it is to be no one's: %v", err)
	}
	ir.PlantMovesByPlace = true
	_, err := genWin(t, src)
	ir.PlantMovesByPlace = false
	if err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("with its moves counted by their places, W11 is to refuse the release, got %v", err)
	}
}

// A VALUE GIVEN AND KEPT IS COPIED (ir/contract.go): what flows into a variable then has one owner, and is freed. Not copied, nothing that ever came to the variable was: 782 MB in a million rounds.
func TestAValueGivenAndKeptIsCopied(t *testing.T) {
	count := func(src string) (frees, copies int) {
		ll, err := genWin(t, src)
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		body := ll[strings.Index(ll, "f(i64"):]
		return strings.Count(ll, "call i32 @HeapFree("), strings.Count(body, "@\"nat.copy\"") + strings.Count(body, "@nat.copy(")
	}
	f := func(body string) string { return "export fn f(n ∈ 0..1000, k ∈ 1..9) (Int) { " + body + " }" }
	for what, src := range map[string]string{
		"given to two variables":         f("loop i = 0, b = 0, c = 0 { i >= n -> b + c; else -> { x = (b + i + 10^40) % 10^300; again(i + 1, x, x) } }"),
		"used after a loop begins of it": f("loop i = 0, b = k * 10^30 { i >= n -> b; else -> { y = loop j = 0, z = b { j >= 2 -> z; else -> again(j + 1, z + j) }; again(i + 1, (b + y) % 10^300) } }"),
		"used after a choice of it":      f("loop i = 0, b = k * 10^30 { i >= n -> b; else -> { y = if i % 2 == 0 { b } else { b + 1 }; again(i + 1, (b + y) % 10^300) } }"),
	} {
		with, _ := count(src)
		ir.PlantGivenUncopied = true
		without, _ := count(src)
		ir.PlantGivenUncopied = false
		if with <= without {
			t.Errorf("%s: %d places free a value, and %d with nothing copied: want more", what, with, without)
		}
	}
	for what, src := range map[string]string{
		"a constant of two": f("c = if n > 3 { 10^50 } else { 10^60 }; c + k"),
		"given once":        f("loop i = 0, b = k * 10^30 { i >= n -> b; else -> again(i + 1, (b * 3) % 10^300) }"),
	} {
		_, with := count(src)
		ir.PlantGivenUncopied = true
		_, without := count(src)
		ir.PlantGivenUncopied = false
		if with != without {
			t.Errorf("%s: %d copies, and %d without the rule: want none more", what, with, without)
		}
	}
	// and the fixed point weighs a join's copy: of two constants used once, owning them would free only the copies (contract.go, worthIt)
	ir.PlantCopyUnweighed = true
	_, unweighed := count(f("c = if n > 3 { 10^50 } else { 10^60 }; c + k"))
	ir.PlantCopyUnweighed = false
	if unweighed == 0 {
		t.Error("with every owed copy made, a join of two constants is copied no more: the test sees nothing")
	}
}
