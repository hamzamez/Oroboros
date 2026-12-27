package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// apart compiles src for Go with its bodies apart, asks its answer, and is how many bodies went back to their calls.
func apart(t *testing.T, src, want string, plant *bool) int64 {
	t.Helper()
	if plant != nil {
		*plant = true
		defer func() { *plant = false }()
	}
	was := eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get()
	answersOn(t, src, want, "go")
	return int64(eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get() - was)
}

// WHAT A BODY IS OF IS WHAT ITS HEADER SAYS AND ITS CALLS GIVE, and each fault below sends one back to its calls, where the program compiles as before.
func TestABodyIsOfTheKindsItSays(t *testing.T) {
	closing(t)
	cases := []struct {
		plant     *bool
		src, want string
	}{
		{&eval.PlantTablesSetUnsaid, tablesSet, "70809"},                                                            // a table's set, given back and given again, is widened, and yet inside what the header says
		{&eval.PlantAnswerHeldAsItsKind, bytesTaken, "none"}, {&eval.PlantAnswerHeldAsItsKind, bytesCopied, "none"}, // a file's bytes, handed to one that takes bytes
		{&eval.PlantAnswersHostSetUnsaid, readerOf, "no line"}, // a file or what unpacks it, both of them readers and closers
	}
	for _, c := range cases {
		if n := apart(t, c.src, c.want, nil); n != 0 {
			t.Errorf("%d bodies went back to their calls:\n%s", n, c.src)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRunNotFinal, eval.PlantAnswersHostSetUnsaid = true, true
	if got, ok := answeredOn(t, readerOf, "no line", "go"); ok || !strings.Contains(got, "does not verify") {
		t.Errorf("PlantRunNotFinal: %s", got)
	}
	eval.PlantRunNotFinal, eval.PlantAnswersHostSetUnsaid = false, false
	for _, c := range cases {
		if apart(t, c.src, c.want, c.plant) == 0 {
			t.Errorf("the fault opens nothing:\n%s", c.src)
		}
	}
}

// A BODY NOBODY CALLS once the kinds are known is left out: one of weblog's was given a kind too early, and a copy of the right kinds was called in its place.
func TestABodyNobodyCallsIsLeftOut(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	c := exec.Command(oroExe(t), "gen", "-root=../..", "-target=go", "-o", filepath.Join(t.TempDir(), "p.go"), "../../examples/lines/weblog.oro")
	c.Env = append(os.Environ(), "ORO_CLOSED=1", "ORO_FACTOR_TRACE=1", "ORO_PLANTS=eval.PlantUncalledStays", planted.ReadsBy(t))
	if b, err := c.CombinedOutput(); err != nil || !strings.Contains(string(b), "falls back") {
		t.Errorf("weblog stands with a body nobody calls: %v\n%.2000s", err, b)
	}
}

// THE LOOP THAT COSTS IS THE ONE LEFT AS CODE, and not the one in it, in which its budget ended: its run is a value wherever else it is asked.
func TestTheLoopThatCostsIsLeft(t *testing.T) {
	if s := emittedFor(t, loopInLoop, "go", ""); !strings.Contains(s, "998") || !strings.Contains(s, "537") || strings.Contains(s, "for ;") {
		t.Errorf("a loop is left:\n%s", s)
	}
	if !planted.Due(t) {
		return
	}
	if s := emittedFor(t, loopInLoop, "go", "eval.PlantInnerLoopBlamed"); !strings.Contains(s, "for ;") {
		t.Error("PlantInnerLoopBlamed: no loop is left")
	}
}

const tablesSet = `use io
use int
use time
fn up(t ∈ Array(0..90)) (r ∈ Array(0..90)) ensure len(r) == len(t) {
    var c := array { 0 : _ ∈ 0..len(t) - 1 }
    loop i = 0 invariant 0 <= i && len(c) == len(t) { i >= len(t) -> alloc(c); else -> { c[i] := if t[i] < 90 { t[i] + 1 } else { 0 }; again(i + 1) } }
}
export fn main() () {
    k = if time.unix() < 0 { 0 } else { 1 }
    n = k + 3
    var b := array { 0 : _ ∈ 0..n-1 }
    loop i = 0 { i >= n -> (); else -> { b[i] := k * i; again(i + 1) } }
    a = up(up(up(up(up(up(up(alloc(b))))))))
    io.print_line(int.decimal(if len(a) >= 3 { a[0] * 10000 + a[1] * 100 + a[2] } else { 0 }))
}
`

const bytesTaken = `use io
use os
use int
use result
fn sum(t ∈ Array(0..255)) (Int) where len(t) <= 2^40 { loop i = 0, s = 0 invariant 0 <= i && i <= len(t) && 0 <= s && s <= 255 * i { i >= len(t) -> s; else -> again(i + 1, s + t[i]) } }
export fn main() () {
    case os.ReadFile("no such file") {
        result.'ok(b) -> io.print_line(if len(b) <= 2^40 { int.decimal(sum(b)) } else { "long" })
        result.'err(_) -> io.print_line("none")
    }
}
`

const readerOf = `use go/bufio
use go/bufio/Scanner
use go/compress/gzip
use go/io
use go/os
use go/os/File
use go/strings
use result
use io as out
use time
fn contents(name, f) (result.Result(io.Reader, error)) {
    if strings.HasSuffix(name, ".gz") { case gzip.NewReader(f) { result.'ok(z) -> result.'ok(z); result.'err(e) -> result.'err(e) } } else { result.'ok(f) }
}
export fn main() () {
    name = if time.unix() < 0 { "a.gz" } else { "a" }
    case contents(name, os.Stdin()) {
        result.'ok(r) -> { in = bufio.NewScanner(r); out.print_line(if Scanner.Scan(in) { "a line" } else { "no line" }) }
        result.'err(_) -> out.print_line("not one")
    }
}
`

const loopInLoop = `use io
use int
fn low(n) { loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, (s * 31 + i) mod 1009) } }
export fn main() () {
    x = loop k = 0, s = 0 { k >= 900 -> s; else -> again(k + 1, (s + low(700)) mod 1009) }
    io.print_line(int.decimal(x) ++ " " ++ int.decimal(low(700)))
}
`

const bytesCopied = `use io
use os
use result
fn upper(src ∈ Array(0..255)) {
    var out := array { 0 : _ ∈ 0..len(src)-1 }
    loop i = 0 { i >= len(out) || i >= len(src) -> out; else -> { out[i] := src[i]; again(i + 1) } }
}
export fn main() () {
    case os.ReadFile("no such file") {
        result.'ok(b) -> io.print_line(os.text_of(upper(b)))
        result.'err(_) -> io.print_line("none")
    }
}
`
