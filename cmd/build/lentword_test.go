package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A WORD THAT IS ONE TABLE'S OR ANOTHER'S IS BOTH'S: a class of borrows kept one owner, the last met, so the other table was given back and the word read after, as another text's bytes.
func TestAWordOfOneOfTwoTablesIsBoths(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
use time
fn fill(n ∈ 0..100) (Int) {
    var m := map(200)
    loop i = 0, s = 0 {
        i < 100 -> { m["other words " ++ int.decimal(i * 7 + n)] := i; again(i + 1, s + 1) }
        else -> s + len(m)
    }
}
fn pick(c ∈ Bool, n ∈ 0..100) (Int) {
    var a := array { "a word of the first " ++ int.decimal(n + i) : i ∈ 0..3 }
    var b := array { "a word of the second " ++ int.decimal(n + i) : i ∈ 0..3 }
    w = if c { a[1] } else { b[2] }
    x = fill(n)
    io.print_line(w)
    x
}
export fn main() {
    early = time.unix() < 5
    loop i = 0 { i < 3 -> { ignore(pick(early, i)); ignore(pick(!early, i)); again(i + 1) }; else -> io.print_int(0) }
}
`
	const want = "a word of the second 2\na word of the first 1\na word of the second 3\na word of the first 2\na word of the second 4\na word of the first 3\n0"
	for _, target := range []string{"windows", "windows32", "go"} {
		if got := ownedRun(t, target, src, ""); got != want {
			t.Errorf("%s: a word of either of two tables is\n%s", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantOneOwnerOfAChoice = true
	if got := ownedRun(t, "windows", src, ""); !strings.Contains(got, "is used after it is released") {
		t.Errorf("PlantOneOwnerOfAChoice: a word read after its table is given back is W11's to refuse, and it is\n%s", got)
	}
	ir.PlantOneOwnerOfAChoice = false
}

// A PROCESS'S ONE MESSAGE MAY BE (), which says that something was sent and no more (the book's finding 369).
func TestAMessageMayBeNothing(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn waiter(to ∈ Address(String)) () receive () { receive { () -> send(to, "up") } }
export fn main() () receive String {
    w = start(waiter(self))
    send(w, ())
    receive { s -> io.print_line(s) }
}
`
	for _, target := range []string{"go", "browser", "windows", "windows32"} {
		if got := ownedRun(t, target, src, ""); got != "up" {
			t.Errorf("%s: a message that is () gives\n%s", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantUnitUnknownOpaque = true
	if got := ownedRun(t, "go", src, ""); !strings.Contains(got, "a value is applied to a function") {
		t.Errorf("PlantUnitUnknownOpaque: () received is one opaque value, and here\n%s", got)
	}
	eval.PlantUnitUnknownOpaque = false
}

// A DEFINITION IS NO FORM'S WORD: a call of it would read as the form (the book's finding 373).
func TestADefinitionIsNoFormsWord(t *testing.T) {
	planted.Beside(t)
	word := func(w string) string {
		return ownedRun(t, "go", "use io\nfn "+w+"(n ∈ 0..9) (0..9) { n }\nexport fn main() { io.print_line(\"ran\") }\n", "")
	}
	for _, w := range []string{"case", "var", "fn", "try", "expect", "again"} {
		if got := word(w); !strings.Contains(got, "a definition named `"+w+"`: the word begins a form of the language") {
			t.Errorf("fn %s: %s", w, got)
		}
	}
	if got := word("receive"); got != "ran" { // a word only before a brace
		t.Errorf("fn receive: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantFormWordDefined = true
	if got := word("case"); got != "ran" {
		t.Errorf("PlantFormWordDefined: fn case is defined and called by nothing, and here %s", got)
	}
	core.PlantFormWordDefined = false
}

// FOUR REFUSALS SAY WHAT IS WRONG (the book's findings 370 to 372).
func TestWhatIsKeptAndWhatIsLentIsSaid(t *testing.T) {
	t.Parallel()
	const messages = "use go/time\nset Msg = 'rang ∪ 'rows(Array(Int))\nexport fn main() () receive Msg {\n    me = self\n    var b := array { 1, 2, 3 }\n    %s\n    receive { _ -> () }\n}\n"
	const maps = "set Club = record { members ∈ Map(Int, Int) }\nfn sub(n ∈ 0..9) (0..9) { n }\nexport fn main() {\n    var room := map(8)\n    room[1] := 1\n    %s\n}\n"
	for _, c := range []struct{ in, line, why string }{
		{messages, "ignore(time.AfterFunc(20000000, fn() { send(me, 'rang, 50) }))", "`send(a, m, ms)` in a function the host calls later"},
		{messages, "ignore(time.AfterFunc(20000000, fn() { send(me, 'rows(b)) }))", "b is read here, and a function given to a host that may run two calls of it at once touches it too"},
		{maps, "f = remove; f(room, 1); ()", "this map is given by none"},
		{maps, "ignore(sub(room)); ()", "sub's n is a map, but 0..9 is required here"},
	} {
		if got := ownedRun(t, "go", strings.Replace(c.in, "%s", c.line, 1), ""); !strings.Contains(got, c.why) {
			t.Errorf("%s\n  is refused\n%s\n  and not for %q", c.line, got, c.why)
		}
	}
}
