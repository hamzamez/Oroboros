package eval_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A LOOP OF LARGE NUMBERS ENDS (bigends-2026-12-19): whether it does is a question of ℤ, answered before its numbers are held as a target holds them and kept; a shift is a quotient, and x & (x − 1) is below x. The refused
// go on for ever, at 0 or round and round.
func TestALoopOfLargeNumbersEnds(t *testing.T) {
	ends := func(of, body string) bool {
		t.Helper()
		src := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(src, []byte("export fn f(n ∈ "+of+") (Int) {\n    "+body+"\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		us, err := compile("go", src, "", "a", false)
		if err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		leg := us[0].Leg              // the last decision's, its numbers held as the target holds them
		return leg.Halts == leg.Loops // a loop nothing reads goes where it is proven to end (ir/prune.go), and one not proven stays
	}
	compiled := func(body string) ([]eval.Unit, error) {
		src := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(src, []byte("export fn f(n ∈ 0..2^200) (Int) {\n    "+body+"\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return compile("go", src, "", "a", false)
	}
	const (
		big     = "0..2^200"
		halves  = "loop x = n { x == 0 -> 0; else -> again(x / 2) }"
		lowest  = "loop x = n { x == 0 -> 0; else -> again(x & (x - 1)) }"
		shifts  = "loop x = n { x == 0 -> 0; else -> again(x >> 1) }"
		odd     = "loop y = n { y & 1 == 0 -> again(y >> 1); else -> y }"   // 0 is even for ever
		around  = "loop x = n { x > 20 -> x; else -> again((x - 1) & 15) }" // 0, 15, 14 … 0
		staying = "loop x = n { x == 0 -> 0; else -> again(x >> 0) }"
	)
	for _, c := range []struct {
		of, body string
		want     bool
	}{
		{big, halves, true}, {big, lowest, true}, {big, shifts, true}, {"0..2^30", lowest, true}, {"0..2^30", shifts, true},
		{big, "loop x = n { x <= 0 -> 0; else -> again(x - 3) }", true},
		{big, odd, false}, {"0..9", around, false}, {big, staying, false},
		{big, "loop x = n { x == 0 -> 0; else -> again(x & (x + 1)) }", false},
		{big, "loop x = n { x == 0 -> 0; else -> again(x - 3) }", false}, // 1, −2, −5 …
	} {
		if got := ends(c.of, c.body); got != c.want {
			t.Errorf("n ∈ %s, %s: proven to end %v, want %v", c.of, c.body, got, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant          *bool
		name, of, body string
		want           bool
	}{
		{&ir.PlantEndForgotten, "PlantEndForgotten", big, halves, false},
		{&ir.PlantBitStepUnread, "PlantBitStepUnread", big, lowest, false},
		{&ir.PlantAndOfNegatives, "PlantAndOfNegatives", "0..9", around, true},
	} {
		*c.plant = true
		if got := ends(c.of, c.body); got != c.want {
			t.Errorf("under %s, %s: proven to end %v, want %v", c.name, c.body, got, c.want)
		}
		*c.plant = false
	}
	ir.PlantAnswerHeldByItsSet = true
	defer func() { ir.PlantAnswerHeldByItsSet = false }()
	if _, err := compiled("loop x = n { x == 0 -> 0; else -> again(x - 3) }"); err == nil {
		t.Error("PlantAnswerHeldByItsSet: a bit length past every word, and the program is not refused")
	}
}
