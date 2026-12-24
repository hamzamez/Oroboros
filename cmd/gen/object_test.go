package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const countingWriter = `use io
use go/fmt
use result
fn newlines(p ∈ Array(0..255)) (0..) { loop i = 0, k = 0 { i < len(p) -> again(i + 1, if p[i] == 10 { k + 1 } else { k }); else -> k } }
export fn main() {
    var lines := 0
    ignore(fmt.Fprintf(record { Write : fn(p) { lines := newlines(p); (len(p), result.'ok(())) } }, "%d\n%d\n", 1, 2))
    io.print_int(lines)
}
`

const turningReader = `use go/io
use go/io/Reader
use go/os
use go/strings
use result

fn turned(b ∈ 0..255) (0..255) {
    case { b >= 97 && b <= 122 -> (b - 97 + 13) % 26 + 97; b >= 65 && b <= 90 -> (b - 65 + 13) % 26 + 65; else -> b }
}

export fn main() {
    source = strings.NewReader("Lbh penpxrq gur pbqr!\n")
    ignore(io.Copy(os.Stdout(), record { Read : fn(p) {
        (n, r) = Reader.Read(source, p)
        loop i = 0 { i < n -> { p[i] := turned(p[i]); again(i + 1) }; else -> () }
        (n, r)
    } }))
}
`

// AN OBJECT OWES ITS METHODS' HEADERS (ADR 0284): what a caller of Write is promised, who writes one promises.
func TestAnObjectOwesItsHeaders(t *testing.T) {
	planted.Beside(t)
	with := func(src, was, is string) string {
		if !strings.Contains(src, was) {
			t.Fatalf("the program has no %q", was)
		}
		return strings.Replace(src, was, is, 1)
	}
	short := with(countingWriter, "(len(p), result", "(len(p) / 2, result")
	logicAsk(t, []logicCase{
		{"as it should be", countingWriter, ""},
		{"half is written and no error", short, "the function given as Writer's Write does not establish Write's `ensure`, n <= len(p) && (r == result.'ok(()) ⇒ n == len(p))"},
		{"more than it was given", with(countingWriter, "(len(p), result", "(len(p) + 1, result"), "the function given as Writer's Write does not establish"},
		{"one answer for two", with(countingWriter, "(len(p), result.'ok(()))", "len(p)"), "Write's header says it answers 0..2^63-1 × result.Result((), error), and its body answers Int"},
		{"a method it has not", with(countingWriter, "Write :", "Writes :"), "Writer has no such method: a program's own is a record of its methods, Write"},
		{"none of the one it has", with(countingWriter, "record { Write : fn(p) { lines := newlines(p); (len(p), result.'ok(())) } }", "record { }"), "record"},
		{"no function", with(countingWriter, "fn(p) { lines := newlines(p); (len(p), result.'ok(())) }", "3"), "a record whose Write is Int, and Write of `go/io`.Writer is a function"},
		{"another number of arguments", with(countingWriter, "fn(p)", "fn(p, q)"), "a function of 2 argument(s) is given 1"},
		{"what it is given is not its to write", with(countingWriter, "lines := newlines(p)", "if len(p) > 0 { p[0] := 1 }"), "`:=` writes a `var`"},
		{"a reader", turningReader, ""},
		{"a byte that is none", with(turningReader, "p[i] := turned(p[i])", "p[i] := turned(p[i]) + 1"), "the function given as Reader's Read does not establish that what it leaves in the buffer it is lent is in Array(0..255)"},
		{"past what it is lent", with(turningReader, "p[i] := turned(p[i])", "p[i + 1] := turned(p[i])"), "i + 1 < len("},
		{"what the host may run twice at once", "use io\nuse go/bufio\nuse result\nexport fn main() {\n    var n := 0\n    r = bufio.NewReader(record { Read : fn(p) { n := (n + 1) % 9; (0, result.'ok(())) } })\n    ignore(io.print_int(n))\n}",
			"a function given to a host that may run two calls of it at once"},
	})
	logicPlanted(t, &emit.PlantObjectOwesNothing, "a short write is taken", short, "")
	logicPlanted(t, &eval.PlantOneForSeveral, "one for several is found where it is taken apart", "export fn f(k ∈ 0..9) (0..9) { (a, b) = g(k); a }\nfn g(k ∈ 0..9) (0..9, 0..9) { k }", "a pattern of 2 names takes apart a product")
}

// A CLAIM ON A RESULT THAT MAY FAIL is on the value: `r == result.'ok(()) ⇒ n == len(p)`, io.Writer's own rule, is stated of a host's operation and relied on, and of a definition and owed.
func TestAClaimOnAResultThatMayFail(t *testing.T) {
	planted.Beside(t)
	const (
		own = `use io
use result
use go/errors
fn w(k ∈ 0..9) (n ∈ 0..9, r ∈ result.Result((), error)) ensure n <= k && (r == result.'ok(()) ⇒ n == k) { if k < 5 { (k, result.'ok(())) } else { (2, result.'err(errors.New("short"))) } }
export fn main() { (n, r) = w(3); ignore(r); io.print_int(n) }
`
		hosts = `use io
use go/os
use go/io as gio
use go/io/Writer
use result
fn put(w ∈ gio.Writer, p ∈ Array(0..255)) (0..2^63-1) where len(p) == 3 {
    (n, r) = Writer.Write(w, p)
    case r { result.'ok(_) -> { assert n == len(p); n }; result.'err(_) -> { assert n <= 3; 0 } }
}
export fn main() { io.print_int(put(os.Stdout(), array { 65, 66, 10 })) }
`
		some = `use io
fn g(k ∈ 0..9) (r ∈ Option(0..9)) ensure k > 3 ⇒ r == 'some(k) { if k > 3 { 'some(k) } else { 'none } }
fn h(k ∈ 0..9) (n ∈ 0..9, r ∈ Option(0..9)) ensure (∀ j ∈ 0..9 : r == 'some(j) ⇒ j <= n) { (k, if k > 3 { 'some(k) } else { 'none }) }
export fn main() { (n, r) = h(3); io.print_int(n) }
`
	)
	logicAsk(t, []logicCase{
		{"a definition's own", own, ""},
		{"one more where it is 'ok", strings.Replace(own, "(k, result", "(0, result", 1), "the body does not establish its `ensure`, n <= k && (r == result.'ok(()) ⇒ n == k)"},
		{"of an Option, under a ∀ too", some, ""},
		{"of an Option, false", strings.Replace(some, "k > 3 ⇒ r", "k > 2 ⇒ r", 1), "does not establish"},
		{"the host's, relied on", hosts, ""},
		{"what the host does not say", strings.Replace(hosts, "assert n <= 3", "assert n == 3", 1), "does not follow at its point: n == 3"},
	})
	logicPlanted(t, &core.PlantVariantResultFlat, "of its tag alone", own, "is")
	logicPlanted(t, &core.PlantTagIsALabel, "a tag is no field", own, "reads a record's field")
	logicPlanted(t, &emit.PlantPromiseOfTheRawError, "of the host's error, which says nothing", hosts, "does not follow at its point: n == len(p)")
	logicPlanted(t, &emit.PlantPromiseTakesItsResultsLibrary, "its result's library is gone", hosts, "has no `use` for result")
}

// THE FUNCTIONS OF ONE CALL ARE ONE LOOP (ir/interval.go, fn): what one stores the others read, so each is judged by all their stores.
func TestTheFunctionsOfAnObjectAreOneLoop(t *testing.T) {
	planted.Beside(t)
	const (
		table = `use io
use go/sort
export fn main() {
    var age := array { 3, 1, 2, 0 }
    small = array { 5, 6, 7, 8 }
    ignore(sort.Sort(record {
        Len : fn() { len(age) },
        Less : fn(i, j) { small[age[i]] < small[age[j]] },
        Swap : fn(i, j) { age[i] := 9; age[j] := 200 }
    }))
    ignore(io.print_int(age[0])); ignore(io.print_int(age[3]))
}
`
		cell = `use io
use go/sort
export fn main() {
    var at := 0
    t = array { 5, 6, 7, 8 }
    var seen := 0
    ignore(sort.Sort(record {
        Len : fn() { 4 },
        Less : fn(i, j) { seen := t[at]; i < j },
        Swap : fn(i, j) { at := 100 }
    }))
    ignore(io.print_int(seen))
}
`
	)
	logicAsk(t, []logicCase{
		{"what Swap stores in the table Less reads", table, "age[i] < 4 does not follow"},
		{"within it", strings.NewReplacer("age[i] := 9; age[j] := 200", "age[i] := 1; age[j] := 2").Replace(table), ""},
		{"what Swap leaves in a cell", cell, "at < 4 does not follow"},
		{"within it", strings.Replace(cell, "at := 100", "at := 3", 1), ""},
	})
	logicPlanted(t, &ir.PlantFunctionsJudgedApart, "Less by its own stores", table, "")
}

// AN OBJECT'S LENGTH IS KEPT by the methods whose headers say so, on which what the others are given rests: `i < Len()` at a Less that a Swap has gone before.
func TestAnObjectsLengthIsKept(t *testing.T) {
	planted.Beside(t)
	const (
		shrinks = `use io
use go/sort
export fn main() {
    var n := 4
    var seen := 0
    t = array { 5, 6, 7, 8 }
    ignore(sort.Sort(record {
        Len : fn() { n },
        Less : fn(i, j) { if n == 1 { seen := t[i + 3] }; i < j },
        Swap : fn(i, j) { n := 1 }
    }))
    ignore(io.print_int(seen))
}
`
		counts = `use io
use go/sort
export fn main() {
    var n := 4
    ignore(sort.Sort(record { Len : fn() { n := n - 1; n }, Less : fn(i, j) { i < j }, Swap : fn(i, j) { } }))
    ignore(io.print_int(n))
}
`
	)
	logicAsk(t, []logicCase{
		{"a Swap that shortens it", shrinks, "the function given as Interface's Swap changes what its Len answers, which Swap's header says it leaves as it was"},
		{"one that does not", strings.Replace(shrinks, "n := 1", "seen := 1", 1), ""},
		{"a Len that writes", counts, "a record whose Len writes n, and Len of `go/sort`.Interface is `pure`"},
	})
	logicPlanted(t, &emit.PlantFrameUnowed, "a Swap that shortens it is taken", shrinks, "")
	logicPlanted(t, &eval.PlantMethodPurityUnowed, "a Len that writes is taken", counts, "changes what its Len answers")
}
