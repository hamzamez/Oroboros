package gen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const slotSetHead = "use io\nuse go/io as gio\nuse go/bufio\nuse go/bufio/Scanner\nuse go/bufio/Writer as buffered\nuse result\nexport fn main() {\n"

// THE SET OF A CELL A KEPT FUNCTION SHARES IS WHAT IS STORED IN IT, AND TWO READS WITH NO WRITE BETWEEN ARE ONE (slotset-2026-12-24): a count down behind its test for 0 was refused, and a sum modulo 1000
// was computed in two words.
func TestAKeptCellsSetIsItsStores(t *testing.T) {
	planted.Beside(t)
	down := func(guard string) string {
		return "var left := 3\ns = bufio.NewScanner(record { Read : fn(p) {\nif " + guard + " { (0, result.'err(gio.EOF())) } else {\nleft := left - 1\np[0] := 120\np[1] := 10\n(2, result.'ok(()))\n}\n} })\n" +
			"ignore(Scanner.Scan(s))\nignore(io.print_int(left))"
	}
	sum := "var n := 0\nw = bufio.NewWriter(record { Write : fn(p) { n := (n + len(p)) mod 1000; (len(p), result.'ok(())) } })\nignore(buffered.WriteString(w, \"seven b\"))\n" +
		"a = n\nignore(buffered.Flush(w))\nignore(io.print_int(a))\nignore(io.print_int(n))"
	twice := "var n := 0\nw = bufio.NewWriter(record { Write : fn(p) { n := (n + len(p)) mod 1000; (len(p), result.'ok(())) } })\nignore(buffered.Flush(w))\nignore(io.print_int(n + n))\n" +
		"loop i = 0 { i < 3 -> { n := (n + i) mod 1000; ignore(buffered.Flush(w)); again(i + 1) } else -> () }\nignore(io.print_int(n))"
	gen := func(body string) (string, error) {
		return surfaceGen(t, "go", map[string]string{"p.oro": slotSetHead + body + "\n}\n"})
	}
	for _, c := range []struct {
		what, body, refused string
		reads               int // of the cell, in main and its function
		without             string
	}{
		{"a count down behind its test", down("left == 0 || len(p) < 2"), "", 2, "Div64"},
		{"a count down behind none", down("len(p) < 2"), "is not proven", 0, ""},
		{"a sum modulo 1000", sum, "", 3, "Div64"},
		{"read twice, then in a loop whose calls may write it", twice, "", 4, "Div64"},
	} {
		s, err := gen(c.body)
		switch {
		case c.refused != "":
			if err == nil || !strings.Contains(err.Error(), c.refused) {
				t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.refused, err)
			}
		case err != nil:
			t.Errorf("%s: refused, %v", c.what, err)
		case strings.Contains(s, c.without):
			t.Errorf("%s: computed in two words\n%s", c.what, s)
		case strings.Count(s, "int(oroGengenMain_slot1_0)") != c.reads:
			t.Errorf("%s: the cell is read %d times in the text, and %d is right\n%s", c.what, strings.Count(s, "int(oroGengenMain_slot1_0)"), c.reads, s)
		}
	}
	// A GENERATOR'S STATE IS THE UNSIGNED WORD'S, and nothing says so: it begins at 0, and what is stored in it is past the signed word. A count that no test ends fits neither, and is refused by the `var`'s own name.
	source := func(next string) (string, error) {
		return surfaceGen(t, "go", map[string]string{"p.oro": "use go/fmt\nuse go/math/rand/v2 as rand\nuse go/math/rand/v2/Rand as R\nexport fn main() {\n    var state := 0\n" +
			"    r = rand.New(record { Uint64 : fn() { state := " + next + "; state mod 2^64 } })\n    ignore(fmt.Println(R.Uint64(r)))\n}\n"})
	}
	const weyl = "(state + 11400714819323198485) mod 2^64"
	if s, err := source(weyl); err != nil || !strings.Contains(s, "_slot1_0 uint64") {
		t.Errorf("a generator's state: %v\n%s", err, s)
	}
	if _, err := source("state + 1"); err == nil || !strings.Contains(err.Error(), "the value given `state` is not proven to be in a word of target go") {
		t.Errorf("a count that nothing ends: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantSlotSigned = true
	_, err := source(weyl)
	ir.PlantSlotSigned = false
	if err == nil {
		t.Error("planted, the signed word alone: the generator's state is still proven")
	}
	ir.PlantSlotOfTheWord = true
	_, err = gen(down("left == 0 || len(p) < 2"))
	ir.PlantSlotOfTheWord = false
	if err == nil {
		t.Error("planted, the whole word: the count down is still proven")
	}
	ir.PlantSlotOfItsFirstValue = true
	_, err = gen(down("len(p) < 2"))
	ir.PlantSlotOfItsFirstValue = false
	if err != nil {
		t.Errorf("planted, the first value taken for the invariant: the count down behind no test is refused all the same, %v", err)
	}
	ir.PlantRereadBlind = true
	s, err := gen(sum)
	ir.PlantRereadBlind = false
	if err != nil || strings.Count(s, "int(oroGengenMain_slot1_0)") == 3 {
		t.Errorf("planted, a read kept across a call: the text reads the cell as often, %v", err)
	}
	// AN ASCENT IS NOT GIVEN UP FOR THE NUMBERS THE REST OF THE FUNCTION WRITES: past sixteen steps it goes by those a value is compared with, which alone stop it
	many := "use io\nuse go/bufio\nuse go/bufio/Writer as buffered\nuse result\nfn up(k ∈ 0..100000) (Int) { k }\nexport fn main() {\nvar n := 0\n" +
		"w = bufio.NewWriter(record { Write : fn(p) { n := if n < 100000 { n + 1 } else { 0 }; (len(p), result.'ok(())) } })\n"
	for i := 1; i < 30; i++ {
		many += fmt.Sprintf("ignore(io.print_int(n + %d))\n", 5*i)
	}
	many += "ignore(buffered.Flush(w))\nignore(io.print_int(up(n)))\n}\n"
	if err := logicGen(t, many); err != nil {
		t.Errorf("a count with its end, beside thirty numbers: %v", err)
	}
	ir.PlantSlotClimbShort = true
	err = logicGen(t, many)
	ir.PlantSlotClimbShort = false
	if err == nil {
		t.Error("planted, sixteen steps alone: the count beside thirty numbers is still proven")
	}
}

// THE ROUNDS THAT FIND A CELL'S SET EVALUATE WHAT READS IT. Each round analysed the whole of a function's body again, 21% of the compile of examples/lines/weblog.oro when nothing is left to prove (edits-2026-12-26); a loop that reads no cell which changed is the one it was.
func TestTheCellsRoundsEvaluateWhatChanged(t *testing.T) {
	src := slotSetHead + "var n := 1\nw = bufio.NewWriter(record { Write : fn(p) { loop i = 0 { i < 3 -> { n := if n > 500 { 1 } else { n * 2 }; again(i + 1) } else -> () }\n(len(p), result.'ok(())) } })\n" +
		"ignore(io.print_int(loop i = 0, s = 0 { i < 9 -> again(i + 1, s + i); else -> s }))\nignore(buffered.Flush(w))\nignore(io.print_int(n))\n}\n"
	made := func() (text string, evaluated int) {
		ir.CarriedAsked = func(hit bool) {
			if !hit {
				evaluated++
			}
		}
		defer func() { ir.CarriedAsked = nil }()
		s, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		return fmt.Sprint(s, err), evaluated
	}
	text, few := made()
	if !strings.Contains(text, "* 2)") {
		t.Fatalf("the cell is not doubled:\n%s", text)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantCellReadOfOldSet = true
	stale, _ := made()
	ir.PlantCellReadOfOldSet = false
	ir.PlantCellRoundsWhole = true
	whole, _ := made()
	ir.PlantCellRoundsWhole = false
	if whole != text {
		t.Errorf("evaluated whole each round:\n%s\nand what changed alone:\n%s", whole, text)
	}
	if stale == text {
		t.Errorf("a read of the set it had gives the same text: the test sees nothing (%d bodies evaluated)\n%s", few, text)
	}
}
