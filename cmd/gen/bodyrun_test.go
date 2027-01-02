package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// how many digits begin a text, and the last of them; the relation of the first to what it is given is found, and is what the index rests on
const digitsBegin = `use io
use time
fn digits(b ∈ Array(0..255)) (Nat) { loop i = 0 { i < len(b) && b[i] > 47 && b[i] < 58 -> again(i + 1); else -> i } }
fn after(b ∈ Array(0..255)) (Int) { n = digits(b); if n > 0 { b[n - 1] } else { 0 } }
export fn main() () {
    late = time.unix() < 0
    io.print_int(after(utf8_encode(if late { "1" } else { "12b" })) + after(utf8_encode(if late { "" } else { "7" })))
}
`

// a letter of a text the program writes, at a place that text alone makes one
const letterOf = `use io
use time
fn letter(s ∈ String, d ∈ 0..15) (Int) where d < len(utf8_encode(s)) { t = utf8_encode(s); loop i = 0, n = 0 { i >= d -> n + t[d]; else -> again(i + 1, n + t[i]) } }
export fn main() () {
    late = time.unix() < 0
    io.print_int(letter("0123456789abcdef", if late { 3 } else { 11 }) + letter("0123456789abcdef", if late { 1 } else { 15 }))
}
`

// what a declaration's own symbol says of a thing is the same after any call
const blockKept = `use go/io
use go/os as gos
use go/crypto/cipher
use go/crypto/cipher/BlockMode
export fn chained(b ∈ cipher.Block, iv ∈ Array(0..255)) (Int) where len(iv) == cipher.blocks(b) {
    (c, r) = io.ReadAll(gos.Stdin())
    m = cipher.NewCBCDecrypter(b, iv)
    ignore(r)
    BlockMode.BlockSize(m) + len(c)
}
`

// what a host ensures, said within a function whose promise is proven once for all its calls
const readKept = `use io
use os
use result
fn odd(f ∈ String) (Int) where nulfree(f) { case os.ReadFile(f) { result.'ok(b) -> len(b) % 2; result.'err(e) -> 3 } }
export fn main() () { io.print_int(odd("a") + odd("b")) }
`

// A RUN GOES INTO THE BODY IT CALLS (ir/hostrun.go, enter), and what it finds ends the compile. It had made up what a function of the program answers, and what was known of that answer was then false; and a body where a run had found
// something was opened at its calls and nothing said, so the check compiled 62 programs otherwise than for who uses them (judgeopens-2026-12-28). A relation that is false is found by the run that goes in.
func TestARunGoesIntoABody(t *testing.T) {
	defer func(states, hosts bool, from int) { ir.StatesOn, ir.HostsOn, eval.CloseFrom = states, hosts, from }(ir.StatesOn, ir.HostsOn, eval.CloseFrom)
	ir.StatesOn, ir.HostsOn, eval.CloseFrom = true, true, 1
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	ir.NoCache = true
	var text string // what the last compile emitted
	compile := func(target, src string) (int, error) {
		t.Helper()
		was := eval.Bodies.Opened.Get() + eval.Bodies.Fell.Get()
		out, err := surfaceGen(t, target, map[string]string{"p.oro": src})
		text = out
		return int(eval.Bodies.Opened.Get() + eval.Bodies.Fell.Get() - was), err
	}
	words, err := os.ReadFile("../../examples/win/words.oro") // a table's number is of the unsigned word, and is given to a body
	if err != nil {
		t.Fatal(err)
	}
	typed, err := os.ReadFile("../../examples/win/typed.oro") // a line is asked for no zero, and given to Windows with the line's end after it
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := os.ReadFile("../../examples/io/cmp.oro") // how far a file was read is Go's word, of a call that may fail
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		what, target, src string
		plant             *bool
	}{
		{"a relation that is false", "go", digitsBegin, &ir.PlantRelationsUnasked},
		{"a text the program writes", "go", letterOf, &ir.PlantTextsAlike},
		{"a text of two joined", "windows", string(typed), &ir.PlantJoinedTextUnread},
		{"the unsigned word", "windows", string(words), &ir.PlantAnyWordIsSigned},
		{"a declaration's symbol", "go", blockKept, &ir.PlantSymbolChanges},
		{"a host's word", "windows", readKept, &ir.PlantHostsWordProven},
		{"the word of a call that may fail", "go", string(cmp), &ir.PlantRawCallsWordProven},
	}
	for _, c := range cases {
		if n, err := compile(c.target, c.src); err != nil || n != 0 {
			t.Errorf("%s: a right program is stopped, or a body of it opened: %d, %v", c.what, n, err)
		}
		judged := text
		ir.StatesOn, ir.HostsOn = false, false // as who uses the compiler has it
		if _, err := compile(c.target, c.src); err != nil || text != judged {
			t.Errorf("%s: the check compiles it otherwise than for who uses it (%v)", c.what, err)
		}
		ir.StatesOn, ir.HostsOn = true, true
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases {
		*c.plant = true
		if eval.CloseFrom = 1; c.src == readKept { // compiled once, `readinto` is where the host says it, and is believed: it is said within a function proven whole where that is written out
			eval.CloseFrom = 0
		}
		if n, err := compile(c.target, c.src); err == nil || !strings.Contains(err.Error(), "a run against a host") {
			t.Errorf("%s: the fault is not found: %d opened, %v", c.what, n, err)
		}
		*c.plant = false
	}
	eval.CloseFrom = 1
	// the false relation, where a run makes up the answer, where it asks nothing of what is known of it, and where what it finds opens the body and is told to nobody, as it was
	ir.PlantRelationsUnasked = true
	defer func() { ir.PlantRelationsUnasked = false }()
	for _, c := range []struct {
		what   string
		plant  *bool
		opened bool
	}{{"PlantBodyAnswerMade", &ir.PlantBodyAnswerMade, false}, {"PlantKnownOfAnswerUnasked", &ir.PlantKnownOfAnswerUnasked, false}, {"PlantJudgeOpens", &eval.PlantJudgeOpens, true}} {
		*c.plant = true
		if n, err := compile("go", digitsBegin); err != nil || n > 0 != c.opened {
			t.Errorf("%s: %d opened, %v, so this test cannot see it", c.what, n, err)
		}
		*c.plant = false
	}
}
