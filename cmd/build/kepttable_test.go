package build

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const flagHead = `use go
use go/flag
use go/flag/FlagSet
use go/fmt
fn parse(f, a) { ignore(FlagSet.Parse(f, a)) }
`

// A FUNCTION THE HOST KEEPS FILLS A TABLE (ADR 0199 on every target, kepttable-2027-01-01): a table of main's that it touches is N cells of static storage, read whole as a copy and by an entry where it stands.
func TestAKeptFunctionFillsATable(t *testing.T) {
	planted.Beside(t)
	// what nothing says a set of: numbers and truth values, an entry written by another's value, the whole replaced, and a copy held as it was
	const plain = flagHead + `export fn main() {
    var hits := array { 0 : _ ∈ 0..3 }
    var on := array { false, false, false }
    var n := 0
    f = flag.NewFlagSet("p", 0)
    FlagSet.Func(f, "a", "", fn(s) { if hits[1] < 100 { hits[1] := hits[1] + 1 }; on[2] := true; n := (n + 1) mod 4; hits[n] := 7 - n; 'none })
    FlagSet.Func(f, "r", "", fn(s) { hits := array { 9 - i : i ∈ 0..3 }; 'none })
    parse(f, array { "-a", "x", "-a", "y" })
    fmt.Println(hits[0], hits[1], hits[2], hits[3], on[1], on[2], len(hits))
    was = hits
    parse(f, array { "-r", "x", "-a", "z" })
    fmt.Println(was[1], was[3], hits[0], hits[1], hits[2], hits[3], n)
    hits[0] := 50
    parse(f, array { "-a", "z" })
    fmt.Println(hits[0])
}
`
	// of a set said where it is lent, a byte an entry, and an index a guard names again
	const lent = flagHead + `fn bump(s ∈ record { h ∈ Array(0..100), k ∈ 0..9 } inout, i ∈ Nat) () { if i < 4 && i < len(s.h) && s.h[i] < 100 { s.h[i] := s.h[i] + 1 } }
export fn main() {
    var s := record { h : array { 0 : _ ∈ 0..3 }, k : 0 }
    f = flag.NewFlagSet("p", 0)
    FlagSet.Func(f, "a", "", fn(x) { bump(s, len(x)); if s.h[0] == s.h[1] { s.h[0] := 9; if s.h[1] < 50 { s.h[1] := s.h[0] + s.h[1] } }; 'none })
    parse(f, array { "-a", "xy", "-a", "y" })
    fmt.Println(s.h[0], s.h[1], s.h[2])
}
`
	answersOn(t, plain, "0 7 5 0 false true 4 7 0 9 9 7 4 3 7", "go")
	answersOn(t, lent, "9 10 1", "go")
	// on a page, a list of words and how often each button was pressed
	const page = `use browser
use browser/document
use browser/Node
use browser/EventTarget
fn on(id ∈ String, k ∈ 0..1, hits ∈ Array(0..1000) inout, log ∈ Array(String) inout, n ∈ 0..3 inout) () where len(hits) == 2 && len(log) == 3 {
    case document.getElementById(id) {
        'none -> ()
        'some(b) -> EventTarget.addEventListener(b, "click", fn(e) {
            if hits[k] < 1000 { hits[k] := hits[k] + 1 }
            if n < 3 { log[n] := id; n := n + 1 }
            case document.getElementById("count") {
                'none -> ()
                'some(c) -> Node.set_textContent(c, decimal(hits[0]) ++ " " ++ decimal(hits[1]) ++ " " ++ log[0] ++ log[1] ++ log[2])
            }
        })
    }
}
export fn main() {
    var hits := array { 0, 0 }
    var log := array { "" : _ ∈ 0..2 }
    var n := 0
    on("up", 0, hits, log, n)
    on("down", 1, hits, log, n)
}
`
	if got, err := onPage(t, page, "up up down up up"); err != nil || got != "4 1 upupdown" {
		t.Errorf("a page's list: %q, %v", got, err)
	}
	// the set of a place is the one that the definition the function is written in is lent it at
	const around = flagHead + `fn on(f, s ∈ record { a ∈ 0..1000, b ∈ 0..9 } inout) () { FlagSet.Func(f, "a", "", fn(x) { if s.a < 1000 { s.a := s.a + 1 }; 'none }) }
export fn main() {
    var s := record { a : 7, b : 1 }
    f = flag.NewFlagSet("p", 0)
    on(f, s)
    parse(f, array { "-a", "xy" })
    fmt.Println(s.a)
}
`
	answersOn(t, around, "8", "go")
	if _, err := runOnMayFail(t, strings.Replace(around, "    fmt.Println(s.a)", "    s.a := 2000", 1), "go"); !says(err, "the claim a ∈ 0..1000 is false: its value is 2000") {
		t.Errorf("a write out of the set its place is lent at: %v", err)
	}
	refused := []struct{ what, src, why string }{
		{"another length", `FlagSet.Func(f, "r", "", fn(s) { hits := array { 9, 8 }; 'none })`, "keeps hits's table at its length, 4 (ADR 0199)"},
		{"past its end", `FlagSet.Func(f, "r", "", fn(s) { hits[4] := 1; 'none })`, "its index is outside it"},
		{"an index unknown", `FlagSet.Func(f, "r", "", fn(s) { hits[len(s)] := 1; 'none })`, "len(s) < 4 does not follow"},
		{"past the word", `FlagSet.Func(f, "r", "", fn(s) { hits[0] := hits[0] + 1; 'none })`, "is not proven"},
		{"rows", `var ps := array { record { x : i, y : i } : i ∈ 0..2 }; FlagSet.Func(f, "r", "", fn(s) { ps[1].x := 5; 'none })`, "ps, a `var`, which holds a table: what such a function reads and writes later is a number, a Bool, a table of these"},
	}
	kept := func(body string) string {
		return flagHead + "export fn main() {\n    var hits := array { 0 : _ ∈ 0..3 }\n    f = flag.NewFlagSet(\"p\", 0)\n    " + body + "\n    fmt.Println(hits[0])\n}\n"
	}
	for _, c := range refused {
		if _, err := runOnMayFail(t, kept(c.src), "go"); !says(err, c.why) {
			t.Errorf("%s: want it refused saying %q, got %v", c.what, c.why, err)
		}
	}
	// of a length that main reads from outside
	unknown := strings.Replace(kept(`FlagSet.Func(f, "r", "", fn(s) { hits[0] := 1; 'none })`), "0..3", "0..len(gos.Args())", 1)
	if _, err := runOnMayFail(t, "use go/os as gos\n"+unknown, "go"); !says(err, "keeps a table of a constant length (ADR 0199), and hits's is not known") {
		t.Errorf("a length of the run's: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantEnclosingLendUnread, around, "8", "go")
	// each read its own, what the guard said of an entry is not known of the entry read again
	withFault(t, &ir.PlantEntryReadAtEach, lent, "9 10 1", "go")
}

// AN ENTRY IS WRITTEN WHERE IT STANDS: by the whole, each entry made the table twice, a copy read and a copy written.
func TestAnEntryOfAStatesTableCopiesNone(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	const src = flagHead + `export fn main() {
    var hits := array { 0 : _ ∈ 0..99 }
    f = flag.NewFlagSet("p", 0)
    FlagSet.Func(f, "a", "", fn(s) { if len(s) < 100 { hits[len(s)] := 1 }; 'none })
    parse(f, array { "-a", "xy" })
    fmt.Println(hits[2])
}
`
	for _, target := range []string{"go"} {
		in := func(plants string) int { return strings.Count(emittedFor(t, src, target, plants), "copy(") }
		if here, whole := in(""), in("eval.PlantEntryByTheWhole"); here != 1 || whole <= here {
			t.Errorf("%s: %d copies where an entry is written where it stands, want the one it begins with; %d by the whole", target, here, whole)
		}
	}
}

// THE LINES THAT HOLD NONE OF THE WORDS (examples/os/without.oro), its flag given as often as one likes.
func TestWithoutLeavesLinesOut(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "without.exe")
	if err := run("../../targets", "../../examples/os/without.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	many := strings.Fields(strings.Repeat("-not zz ", 32))
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "one cat|two dog|three|four catdog|"}, {[]string{"-not", "cat"}, "two dog|three|"}, {[]string{"-not", "cat", "-not", "ee"}, "two dog|"},
		{append(many[:62:62], "-not", "o"), "three|"}, {append(many[:64:64], "-not", "o"), "!32 words are the most"},
	} {
		cmd := program(exe, c.args...)
		cmd.Stdin = strings.NewReader("one cat\ntwo dog\nthree\nfour catdog\n")
		b, err := cmd.CombinedOutput()
		got := strings.ReplaceAll(strings.ReplaceAll(string(b), "\r", ""), "\n", "|")
		if why, bad := strings.CutPrefix(c.want, "!"); bad && (err == nil || !strings.Contains(got, why)) || !bad && (err != nil || got != c.want) {
			t.Errorf("without %v: %q, %v; want %q", c.args, got, err, c.want)
		}
	}
}
