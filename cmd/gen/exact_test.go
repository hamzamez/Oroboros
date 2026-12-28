package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// genChecked is surfaceGen with the build's -checked.
func genChecked(t *testing.T, target, src string) (string, error) {
	t.Helper()
	dir, err := os.MkdirTemp(".", "surfacetest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "p.oro"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "p.out")
	if err := run("../../targets", filepath.Join(dir, "p.oro"), target, out, "", "../../lib", true, ""); err != nil {
		return "", err
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

// AN INTERMEDIATE PAST THE WORDS AND E IS THE INTEGER'S OWN (ADR 0150,
// sets-are-claims-research §3, ir/exact.go). Each rule against its planted
// fault, which must fail first:
//
//  1. D_A: a product of three words, past E, is held exactly on every target,
//     the program asking nothing, and reported; PlantExactDemandOff and
//     `-words` refuse it, as before A;
//  2. a remainder is exact only where its divisor is, so a·b·c % 7 returned as
//     a word is the rung's (an exact dividend's remainder by a word is a
//     word); PlantTaintThroughRem taints the dividend and refuses it;
//  3. a value that flows into a sink stays a word: a product handed to a host's
//     integer parameter is refused for its size, and under -checked trapped, where it
//     leaves the word; PlantTaintIgnored holds it exactly and the call
//     refuses it instead.
func TestAnIntermediatePastEIsTheIntegersOwn(t *testing.T) {
	const s = "-2^63..2^63-1"
	volume := "export fn volume(a ∈ " + s + ", b ∈ " + s + ", c ∈ " + s + ") (-6..6) { a * b * c % 7 }\n"
	for _, tg := range []string{"go", "java", "js", "windows", "windows32"} {
		if _, err := surfaceGen(t, tg, map[string]string{"p.oro": volume}); err != nil {
			t.Errorf("a·b·c %% 7 on %s: want the product held exactly, got %v", tg, err)
		}
	}
	if code, err := onGo(t, volume); err != nil || !strings.Contains(code, "big.Int") {
		t.Errorf("on Go, want the product a *big.Int: %v\n%s", err, code)
	}
	store := "use go\nexport fn store(a ∈ " + s + ", b ∈ " + s + ", c ∈ " + s + ") (Int) { go.wadd(a * b * c, 1) }\n"
	_, err := onGo(t, store)
	if err == nil || !strings.Contains(err.Error(), "cannot be proven") {
		t.Errorf("a product handed to a host: want it refused for its size, got %v", err)
	}
	if _, err := genChecked(t, "go", store); err != nil {
		t.Errorf("a product handed to a host, -checked: want it trapped where it leaves the word, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for name, plant := range map[string]*bool{
		"PlantExactDemandOff":    &ir.PlantExactDemandOff,
		"WordsOnly":              &ir.WordsOnly,
		"PlantTaintThroughAWord": &ir.PlantTaintThroughAWord,
	} {
		*plant = true
		_, err := onGo(t, volume)
		*plant = false
		if err == nil || !strings.Contains(err.Error(), "cannot be proven") {
			t.Errorf("with %s, a·b·c should be refused for its size, so the witness can fail: %v", name, err)
		}
	}
	ir.PlantTaintIgnored = true
	_, err = genChecked(t, "go", store)
	ir.PlantTaintIgnored = false
	if err == nil || !strings.Contains(err.Error(), "held in arbitrary precision") {
		t.Errorf("with the sink ignored, the product should be held exactly and refused at the call: %v", err)
	}
}

// A RESULT PROVEN A WORD'S IS HELD IN ONE (ADR 0079, ir/big.go), whatever its operands are held in: a quotient of two integers past every word, claimed below 2^60, and what is computed of it. Where what is held exactly reads it, it stays there
// and nothing is converted back. The fault holds all of it exactly. The divisor is past a word, for one that is a word divides the two words and no big integer is asked (ADR 0309): the same with n to 2^20.
func TestAResultProvenAWordsIsAWord(t *testing.T) {
	const src = "export fn f(n ∈ 1..2^40, s ∈ 0..2^40, q ∈ 0..2^60) (0..2^60) where s * s <= n * q { v ∈ 0..2^60 = (n * q - s * s) / (n * n) + LATER; v / 2 + 1 }\n"
	last := func(code string) string { // the statement that answers, after its quotient
		_, after, _ := strings.Cut(code, "Quo(")
		return after
	}
	plain := strings.Replace(src, " + LATER", "", 1)
	code, err := onGo(t, plain)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "big.Int") || strings.Contains(last(code), "Quo(") || !strings.Contains(last(code), ">> 1") {
		t.Errorf("half of a quotient that is a word is not a word's:\n%s", code)
	}
	// n to 2^20, and n·n is a word
	words, err := onGo(t, strings.Replace(plain, "1..2^40", "1..2^20", 1))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(words, "big.") || !strings.Contains(words, "bits.Div64(") {
		t.Errorf("two words by a word ask a big integer:\n%s", words)
	}
	// read by a product past every word, it is held as that is
	kept, err := onGo(t, "export fn f(n ∈ 1..2^20, a ∈ 0..2^62, b ∈ 0..2^62, c ∈ 1..2^62) (Int) { x = a * b * c - a * b * 7; y = x - x + n; if y * a * b * c > 5 { 1 } else { 0 } }\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(kept, "Int64()") {
		t.Errorf("a value only big integers read is brought to a word and back:\n%s", kept)
	}
	// and computed of one operand held exactly and one that two words hold, both are held exactly
	const two = "export fn g(p ∈ 1..2^100, x ∈ 0..2^62) (Int) { y = p / 2^50; v = x * x; if y < p && x < 2^20 { m ∈ 0..2^60 = v + y; if v / 2^70 > 1 { 5 } else { m + 1 } } else { if v / 2^66 > 5 { 1 } else { 0 } } }\n"
	if _, err := onGo(t, two); err != nil {
		t.Errorf("a sum of a double word and what is held exactly, that is a word: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantRungNeedsNothing = true
	_, err = onGo(t, two)
	ir.PlantRungNeedsNothing = false
	if err == nil || !strings.Contains(err.Error(), "not inside target go's signed word") {
		t.Errorf("with nothing needed of its operands: %v; the test sees nothing", err)
	}
	ir.PlantResultStaysExact = true
	defer func() { ir.PlantResultStaysExact = false }()
	if code, err := onGo(t, plain); err != nil || !strings.Contains(last(code), "Quo(") {
		t.Errorf("held exactly, as before, half of it is a big integer's: %v; the test sees nothing\n%s", err, code)
	}
}
