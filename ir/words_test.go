package ir

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE WORD SELECTION KEEPS EVERY ANSWER (ADR 0033, ir/words.go). The
// interpreter runs a language operation in ℤ and a u64 primitive by the
// residue map (run.go), so the selected function must return what the
// unselected one returns on every input: a conversion that is not the identity
// on the values that occur, or an order or a division computed in a
// realization that does not hold both operands, gives a different answer.
// The programs cross 2⁶³ with sums, products, comparisons, division and
// remainder, digit loops over U, and results brought back into S.
func TestTheWordSelectionKeepsEveryAnswer(t *testing.T) {
	t.Parallel() // writes no switch and no package variable (differential-2026-11-13)
	dir := t.TempDir()
	r, cases := propertyCases(t, 17, 150)
	shapes := []func() string{
		func() string {
			return fmt.Sprintf(`{
x = 9223372036854775000 + n * %d
if x > 9223372036854775%03d { x %% %d } else { x / %d }
}`, 50+r.Intn(200), r.Intn(807), 2+r.Intn(1000), 2+r.Intn(50))
		},
		func() string {
			return fmt.Sprintf(`{
loop v = (2^64-1) - n * %d, s = 0 {
    v == 0 -> s
    else -> again(v / %d, s + v %% %d)
}
}`, 1+r.Intn(1000), 2+r.Intn(15), 2+r.Intn(15))
		},
		func() string {
			return fmt.Sprintf(`{
x = (2^64-1) - n * %d
y = (2^64-1) - %d
if x < y { 1 } else { 2 } + x / %d
}`, r.Intn(99999), r.Intn(999999), 1000000000+r.Intn(1000000000))
		},
		func() string {
			return fmt.Sprintf(`{
x = (n + %d) * 1000000000000000000
x %% %d + x / 1000000000000000000
}`, 9+r.Intn(8), 2+r.Intn(100000))
		},
		// a remainder that stays in U∖S: x mod d = x for x < d, near 2⁶⁴
		func() string {
			return fmt.Sprintf(`{
x = 18446744073709551614 - n * %d
x %% (2^64-1) / %d
}`, 1+r.Intn(1000), 3+r.Intn(5))
		},
	}
	selected := 0
	for c := 0; c < cases; c++ {
		// the result unclaimed, held as its yields are: a result `Int` is ℤ
		// since ADR 0147, and its yields past S would go exact, not to U
		src := fmt.Sprintf("export fn run(n ∈ 0..12) { %s }\n", shapes[c%len(shapes)]())
		path := filepath.Join(dir, fmt.Sprintf("w%d.oro", c))
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		tg, p, err := compilePath(t, path, "go", Options{Decided: true})
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		before := p.Funcs[0]
		Decide(tg, before, false)
		after := before.Clone()
		after.facts = before.facts
		changed, err := SelectWords(tg, after)
		if err != nil {
			continue // refused: an obligation no fact discharges, which is a sound answer
		}
		if changed {
			selected++
		}
		// The representations must also FLOW: the verifier's rule (W5), on the
		// step to IR_P, judges what the interpreter cannot, a u64 operation
		// given an int.
		if err := ToP(tg, after.Clone()); err != nil {
			t.Fatalf("the selected function does not verify: %v\n%s", err, src)
		}
		for x := int64(0); x <= 12; x++ {
			ra, err1 := runResult(before, []cval{intv(x)})
			rb, err2 := runResult(after, []cval{intv(x)})
			if err1 != nil || err2 != nil {
				t.Fatalf("run(%d): %v / %v\n%s", x, err1, err2, src)
			}
			if ra.i == nil || rb.i == nil || ra.i.Cmp(rb.i) != 0 {
				t.Fatalf("run(%d) changed under the selection: %v, then %v\n%s", x, ra.i, rb.i, src)
			}
		}
	}
	if selected < scaledNeed(75, cases, 150) {
		t.Fatalf("the selection fired on %d of %d programs: the test checks too little", selected, cases)
	}
	t.Logf("%d programs selected and checked", selected)
}

// NO REALIZATION HOLDS BOTH: the remainder of a value past 2⁶³ by one that may be
// negative is refused by name, not left to fail verification. An order between them is
// not (ADR 0254): it was, before, where the facts do not decide the comparison. The premise is computed: x ∈ [2⁶³ − 808, 2⁶³ + 392]
// and y ∈ [−6, 2⁶³ − 14] overlap, so x > y is true at some n and false at
// others. Where they do not overlap (y ∈ [−6, 6]), x > y is true whatever n is,
// the constant (llvm64-2026-11-06), and the program is accepted.
func TestWhatNoRealizationHoldsIsRefused(t *testing.T) {
	dir := t.TempDir()
	run := func(y, body string) error {
		t.Helper()
		src := "export fn run(n ∈ 0..12) (Int) {\n" +
			"    x = 9223372036854775000 + n * 100\n" +
			"    y = " + y + "\n" +
			"    " + body + "\n}\n"
		path := filepath.Join(dir, "r.oro")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		tg, p, err := compilePath(t, path, "go", Options{Decided: true})
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		Decide(tg, f, false)
		_, err = SelectWords(tg, f)
		return err
	}
	const order, across = "if x > y { 1 } else { 0 }", "n * 768614336404564650 - 6"
	if err := run(across, "if y != 0 { x % y } else { 0 }"); err == nil || !strings.Contains(err.Error(), "no realization holds both") {
		t.Errorf("a U value's remainder by a possibly negative one: %v", err)
	}
	if err := run(across, order); err != nil {
		t.Errorf("a U value against a possibly negative one is ordered by the sign and the residue: %v", err)
	}
	if err := run("n - 6", order); err != nil {
		t.Errorf("a U value against a possibly negative one the facts order is the constant: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantOrderOfTwoWords = true
	err := run(across, order)
	PlantOrderOfTwoWords = false
	if err == nil || !strings.Contains(err.Error(), "no realization holds both") {
		t.Errorf("a U value against a possibly negative one the facts do not order, as before ADR 0254: %v", err)
	}
}
