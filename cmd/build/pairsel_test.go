package build

import (
	"github.com/hamzamez/oroboros/eval"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PAIR LEAVES FOR THE INTEGERS WHERE IT CANNOT COMPUTE (ADR 0151). On
// JavaScript the unsigned word U is two 32-bit digits (ADR 0083), and a value
// of U is held there exactly when the pair covers its uses; one it cannot
// compute with, a division by 3, a digit loop's division by 10, is ℤ's, the
// rung's BigInt, with what it touches. Two operations the pair now has:
//
//  1. comparison, the lexicographic order of (h, l): 65537² < 92682² with the
//     low digits the other way round (131073 > 18532), so PlantPairCompareLowOnly
//     answers wrongly; 65537² < 65536² with the high digits equal;
//  2. the signed reading of a result in the word from its residue's digits,
//     h − 2³²·[h ≥ 2³¹]: (a·a) | −1024 is −1015 and −1023, and
//     PlantPairUnsignedReading answers 2⁶⁴ − 1015.
//
// Each program runs on all four targets with one answer; each rule's fault
// fails first.
func TestAPairLeavesForTheIntegers(t *testing.T) {
	const src = "use io\n\n" +
		"fn below(a ∈ 0..2^32-1, b ∈ 0..2^32-1) (0..1) { if a * a < b * b { 1 } else { 0 } }\n\n" +
		"fn low(a ∈ 0..2^32-1) (Int) { (a * a) | -1024 }\n\n" +
		"fn third(a ∈ 0..2^32-1) (Int) { a * a / 3 }\n\n" +
		"fn digits(x ∈ 0..2^64-1) (Int) { loop v = x, s = 0 { v == 0 -> s; else -> again(v / 10, s + v % 10) } }\n\n" +
		"export fn main() {\n" +
		"    t = array { 65536, 65537, 4294967295, 3, 92682, 4294967290, 4294967291, 5, 4294967295, 4294967292 }\n" +
		"    loop j = 0 {\n" + // twice round, of five entries each: what is read is one of two, and so not known
		"        j < 2 -> {\n            i = 5 * j\n" +
		"            io.print_int(below(t[i + 1], t[i]))\n" +
		"            io.print_int(below(t[i], t[i + 1]))\n" +
		"            io.print_int(below(t[i + 1], t[i + 4]))\n" +
		"            io.print_int(low(t[i + 3]))\n" +
		"            io.print_int(low(t[i + 2]))\n" +
		"            io.print_int(third(t[i + 2]))\n" +
		"            io.print_int(digits(t[i + 2] * t[i + 2]))\n" +
		"            again(j + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const want = "0 1 1 -1015 -1023 6148914688373205675 81 0 1 1 -1023 -999 8 7"
	for _, tg := range []string{"js", "go", "java", "windows"} {
		if got, err := runOn(t, src, tg); err != nil || got != want {
			t.Errorf("%s: want %s, got %q, %v", tg, want, got, err)
		}
	}
	// A WORD DIVIDED BY A PAIR ABOVE IT is the identity: |a| < b, so a rem b = a
	// and a / b = 0, and no digit of the divisor is read. The Mersenne hash's
	// first step, (0·K + 0) % (2⁶¹ − 1), meets it. The step after reads
	// h = (2⁴¹ − 1)·2²⁰ + 5, past JavaScript's word, made by arithmetic: a
	// table's element is a word by storage.
	const mersenne = "use io\n\n" +
		"fn step(h ∈ 0..2^61-2, i ∈ 0..1000) (0..2^61-2) { (h * 1234567890123456789 + i % 251) % (2^61 - 1) }\n\n" +
		"export fn main() {\n" +
		"    t = array { 0, 7, 2199023255551 }\n" +
		"    loop i = 0 {\n" +
		"        i < 1 -> {\n" +
		"            io.print_int(t[i + 1] % (2^61 - 1))\n" +
		"            io.print_int(t[i + 1] / (2^61 - 1))\n" +
		"            io.print_int(step(t[i + 2] * 2^20 + 5, t[i + 1]))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const wantM = "7 0 1694627943690564991"
	for _, tg := range []string{"js", "go"} {
		if got, err := runOn(t, mersenne, tg); err != nil || got != wantM {
			t.Errorf("the Mersenne step on %s: want %s, got %q, %v", tg, wantM, got, err)
		}
	}

	// A VALUE OF U HELD EXACTLY LEAVES AS U DOES: at a host's any, the decimal
	// string `pair-box` would give (console.log prints it so), and the
	// division's value reaches it unrefused
	const logged = "use js/console\n\n" +
		"fn third(a ∈ 0..2^32-1) (Int) { a * a / 3 }\n\n" +
		"export fn main() {\n" +
		"    t = array { 4294967295 }\n" +
		"    loop i = 0 {\n" +
		"        i < 1 -> { console.log(third(t[i])); again(i + 1) }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	if got, err := runOn(t, logged, "js"); err != nil || got != "6148914688373205675" {
		t.Errorf("a division of U logged on JavaScript: want 6148914688373205675, got %q, %v", got, err)
	}
	// and in a list of many, a product a pair holds beside it
	const many = "use js/console\n\n" +
		"fn show(a ∈ 0..2^32-1) () { console.log(\"at\", a * a, a * a / 3, a) }\n\n" +
		"export fn main() {\n    t = array { 4294967295 }\n    loop i = 0 { i < 1 -> { show(t[i]); again(i + 1) }; else -> () }\n}\n"
	const wantMany = "at 18446744065119617025 6148914688373205675 4294967295"
	if got, err := runOn(t, many, "js"); err != nil || got != wantMany {
		t.Errorf("a list of U's values logged on JavaScript: want %s, got %q, %v", wantMany, got, err)
	}
	if !planted.Due(t) {
		return
	}
	// the operations' faults answer wrongly
	for name, plant := range map[string]*bool{
		"PlantPairCompareLowOnly":  &ir.PlantPairCompareLowOnly,
		"PlantPairUnsignedReading": &ir.PlantPairUnsignedReading,
	} {
		*plant = true
		got, err := runJSMayFail(t, src)
		*plant = false
		if err == nil && got == want {
			t.Errorf("with %s the program still answers %s on JavaScript: the witness cannot fail", name, got)
		}
	}
	// the selection's faults refuse: every value of U kept in its pair, a
	// division by 3 is not built; the rebuilt word unascribed, its hi·2³² + lo
	// is unproven; the rung's facts unascribed, the digit sum's accumulator,
	// bounded by the trip count of a loop whose v is now a BigInt, is unbounded
	for name, c := range map[string]struct {
		plant *bool
		why   string
	}{
		"PlantPairsKeepAll":       {&ir.PlantPairsKeepAll, "not a power of two"},
		"PlantPairWordUnascribed": {&ir.PlantPairWordUnascribed, "cannot be proven"},
		"PlantRungFactsForgotten": {&ir.PlantRungFactsForgotten, "cannot be proven"},
	} {
		// what was proven of an operation is carried past the rung by a rule of its own, which knows the accumulator too
		ir.PlantSquareForgotten = c.plant == &ir.PlantRungFactsForgotten
		*c.plant = true
		_, err := runJSMayFail(t, src)
		*c.plant = false
		ir.PlantSquareForgotten = false
		if err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("with %s: want a refusal saying %q, got %v", name, c.why, err)
		}
	}

	ir.PlantPairSmallByLarge, ir.PlantPairOpStays = true, true
	_, err := runJSMayFail(t, mersenne)
	ir.PlantPairSmallByLarge, ir.PlantPairOpStays = false, false
	if err == nil || !strings.Contains(err.Error(), "not a power of two") {
		t.Errorf("with PlantPairSmallByLarge: want 7 %% (2^61 - 1) refused on JavaScript, got %v", err)
	}
	ir.PlantListOfAnyApart = true
	if got, err := runJSMayFail(t, many); err == nil && got == wantMany {
		t.Error("with PlantListOfAnyApart the list still answers: the witness cannot fail")
	}
	ir.PlantListOfAnyApart = false
	ir.PlantPairSinks = true
	got, err := runJSMayFail(t, logged)
	ir.PlantPairSinks = false
	if err == nil && got == "6148914688373205675" {
		t.Errorf("with PlantPairSinks the logged division still answers: the witness cannot fail")
	}

	// x·3/4 past a declared S₆₄, which stopped here, answers since ADR 0152:
	// TestTheOneSetIsCheckedWhereItClaims (oneset_test.go)
}

// runJSMayFail builds src for JavaScript and runs it, a build's refusal or a
// run's failure returned, not fatal: a planted fault may cause either.
func runJSMayFail(t *testing.T, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art := filepath.Join(dir, "p.mjs")
	if err := run("../../targets", path, "js", art, "../../lib", false, false, ""); err != nil {
		return "", err
	}
	b, err := program("node", art).Output()
	return strings.Join(strings.Fields(string(b)), " "), err
}

// A LOOP FROM A CONSTANT PAST U IS THE INTEGERS' on JavaScript: `loop v = 25! { … again(v / 10^8, …) }`, the constant past 2⁶⁴, is
// ℤ's BigInt, and so is v / 10^8, which lies in U; seeded as a pair, that division made the loop variable a pair, and its initial
// value, which no pair holds, refused a correct program (found running a static loop by staging, which folds render's (25 + n)!
// to such a constant; the shipping compiler refused the program written so). On every target, one answer. THE PLANTED FAULT seeds
// the division again.
func TestALoopFromAConstantPastUIsTheIntegers(t *testing.T) {
	loopsAsCode(t) // its loops over constants are the witness's subject, so code (ADR 0250)
	everyLoopCode(t)
	const src = "use io\n\nexport fn main() {\n    n = loop v = 15511210043330985984000000, k = 0 {\n        k >= 10 -> k\n" +
		"        v > 0 -> again(v / 100000000, k + 1)\n        else -> k\n    }\n    io.print_int(n)\n}\n"
	for _, tg := range []string{"js", "go", "java", "windows"} {
		if got, err := runOn(t, src, tg); err != nil || got != "4" {
			t.Errorf("%s: want 4, got %q, %v", tg, got, err)
		}
	}
	ir.PlantPairSeedOfBig = true
	defer func() { ir.PlantPairSeedOfBig = false }()
	if _, err := runOn(t, src, "js"); err == nil || !strings.Contains(err.Error(), "a loop's initial value") {
		t.Errorf("under the planted fault: want the initial value refused, got %v", err)
	}
}

// everyLoopCode stages every loop as code for the test (ADR 0217's fuel 0): a witness whose program's loops read only literals,
// and whose subject is what the decision does with such a loop, would otherwise see it run by staging.
func everyLoopCode(t *testing.T) {
	t.Helper()
	was := eval.StaticLoopFuel
	eval.StaticLoopFuel = 0
	t.Cleanup(func() { eval.StaticLoopFuel = was })
}

// A PAIR IS RENDERED BY ITS DIGITS (ir/pairs.go; hidden-2026-12-19): `decimal` of a residue of U on JavaScript, which its facts do not keep in
// the word, was the word's rendering, the pair composed into the word for it and a correct program refused. Beside it the same shifted into
// the word, which the host's formatting renders, and the signed word's extremes. The values are ℤ's, by hand.
func TestAPairIsRenderedByItsDigits(t *testing.T) {
	planted.Beside(t)
	const src = "use io\n\nfn shown(n ∈ 0..1) (String) {\n    x = 2^63 - n\n    y = (x << 2) mod 2^64\n" +
		"    decimal(y) ++ \" \" ++ decimal(y >> 40) ++ \" \" ++ decimal((x * 3) mod 2^64)\n}\n\nexport fn main() {\n    t = array { 0, 1 }\n" +
		"    loop i = 0 {\n        i < 2 -> { io.print_line(shown(t[i])); again(i + 1) }\n        else -> ()\n    }\n}\n"
	const want = "0 0 9223372036854775808 18446744073709551612 16777215 9223372036854775805"
	for _, tg := range []string{"js", "go", "windows"} {
		if got, err := runOn(t, src, tg); err != nil || got != want {
			t.Errorf("%s: want %s, got %q, %v", tg, want, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPairDecimalOfTheWord = true
	defer func() { ir.PlantPairDecimalOfTheWord = false }()
	if _, err := runJSMayFail(t, src); err == nil || !strings.Contains(err.Error(), "cannot be proven to stay inside the word") {
		t.Errorf("with the pair rendered by the word's decimal: want it refused, got %v", err)
	}
}

// AN OPERATION THE PAIR HAS NOT IS THE INTEGERS', WHATEVER ITS OWN VALUE (ir/rows.go's order rule, big.go's offPair; hidden-2026-12-19). A
// residue of U stays two digits on JavaScript, and its quotient by 1000, past the word, was computed exactly, where its remainder, a word, was
// refused: so were a quotient that fits the word, the residue by 7, and a comparison with what may be negative. The values are ℤ's, by hand.
func TestAnOperationThePairHasNotIsTheIntegers(t *testing.T) {
	planted.Beside(t)
	const src = "use io\n\nfn shown(n ∈ 0..7) (String) {\n    x = 2^63 - n\n    y = (x << 2) mod 2^64\n" +
		"    decimal(y % 1000) ++ \" \" ++ decimal(y / 10^16) ++ \" \" ++ decimal(y mod 7) ++ \" \" ++ decimal((y % 10) + (y / 10) % 10)\n}\n\nexport fn main() {\n    t = array { 0, 1, 7 }\n" +
		"    loop i = 0 {\n        i < 3 -> { io.print_line(shown(t[i])); again(i + 1) }\n        else -> ()\n    }\n}\n"
	const want = "0 0 0 0 612 1844 5 3 588 1844 2 16"
	for _, tg := range []string{"js", "go", "windows"} {
		if got, err := runOn(t, src, tg); err != nil || got != want {
			t.Errorf("%s: want %s, got %q, %v", tg, want, got, err)
		}
	}
	// an order with what may be negative, which Go and windows refuse (ADR 0033)
	const signed = "use js/console\n\nfn below(n ∈ 0..7) (Int) {\n    x = 2^63 - n\n    y = (x << 2) mod 2^64\n" +
		"    (if y < 2 * n - 3 { 1 } else { 0 }) + (if n - 1 < y { 10 } else { 0 })\n}\n\nexport fn main() {\n    t = array { 0, 1, 7 }\n" +
		"    loop i = 0 { i < 3 -> { console.log(below(t[i])); again(i + 1) }; else -> () }\n}\n"
	if got, err := runOn(t, signed, "js"); err != nil || got != "10 10 10" {
		t.Errorf("js: want 10 10 10, got %q, %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPairOpStays = true
	defer func() { ir.PlantPairOpStays = false }()
	if _, err := runJSMayFail(t, src); err == nil || !strings.Contains(err.Error(), "not a power of two") {
		t.Errorf("with the operation left to the pair: want it refused, got %v", err)
	}
}
