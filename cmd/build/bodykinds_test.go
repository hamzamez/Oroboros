package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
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

// A TABLE STILL WRITTEN IS READ BY A CALL as it is then, before the next store into it; one whose answer may be that table stays where it is written, for the store after would change what it answered.
func TestATableStillWrittenIsRead(t *testing.T) {
	closing(t)
	was := eval.Bodies.Calls.Get()
	answersOn(t, writtenBetween, "3 42 9", "go", "browser")
	if eval.Bodies.Calls.Get() == was {
		t.Error("no call is given the table")
	}
	answersOn(t, writtenAfter, "!a buffer is kept here as it was before a later store into it", "go")
	if !planted.Due(t) {
		return
	}
	eval.PlantOpenTableAnswered = true
	defer func() { eval.PlantOpenTableAnswered = false }()
	if got, ok := answeredOn(t, writtenAfter, "7 7", "go"); !ok {
		t.Errorf("PlantOpenTableAnswered: %s", got)
	}
}

// A NUMBER OF NO GRID IS GIVEN TO NO BODY, for a caller and a body would hold it as numerators over two denominators; and what one body is given that it cannot be is that one's to answer for, and no other's.
func TestABodyIsGivenNoNumberOfNoGrid(t *testing.T) {
	closing(t)
	if n := apart(t, decimals, "0.75 1.250", nil); n != 0 {
		t.Errorf("%d bodies went back to their calls", n)
	}
	if n := apart(t, pastWords, "1011 66", nil); n != 1 {
		t.Errorf("%d bodies went back to their calls, and one is given what is past a word", n)
	}
	if !planted.Due(t) {
		return
	}
	if n := apart(t, decimals, "0.75 1.250", &eval.PlantNumberGiven); n == 0 {
		t.Error("PlantNumberGiven: the body stands")
	}
	if n := apart(t, pastWords, "1011 66", &eval.PlantAllBlamedForOne); n < 2 {
		t.Error("PlantAllBlamedForOne: one body went back")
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

const writtenBetween = `use io
use int
use time
fn sum(t ∈ Array(0..90), n ∈ Nat) (r ∈ Nat) where n <= len(t) ensure r <= 90 * n { loop i = 0, s = 0 invariant 0 <= i && i <= n && 0 <= s && s <= 90 * i { i >= n -> s; else -> again(i + 1, s + t[i]) } }
fn longer(t ∈ Array(0..90), u ∈ Array(0..90)) (r ∈ Array(0..90)) { a = sum(t, len(t)); b = sum(u, len(u)); if a >= b { t } else { u } }
export fn main() () {
    k = if time.unix() < 0 { 1 } else { 2 }
    var b := array { 1 : _ ∈ 0..k+3 }
    var c := array { 2 : _ ∈ 0..k+1 }
    x = sum(b, 3)
    b[1] := 40
    y = sum(b, 3)
    b[1] := 7
    z = sum(b, 3)
    io.print_line(int.decimal(x) ++ " " ++ int.decimal(y) ++ " " ++ int.decimal(z))
}
`

const writtenAfter = `use io
use int
use time
fn pick(t ∈ Array(0..90), u ∈ Array(0..90), n ∈ Nat) where n <= len(t) { s = loop i = 0, s = 0 invariant 0 <= i && 0 <= s && s <= 90 { i >= n -> s; else -> again(i + 1, if t[i] > s { t[i] } else { s }) }; if s > 5 { t } else { u } }
export fn main() () {
    k = if time.unix() < 0 { 1 } else { 2 }
    var b := array { 1 : _ ∈ 0..k+3 }
    var c := array { 2 : _ ∈ 0..k+1 }
    b[1] := 40
    d = pick(b, c, 3)
    b[1] := 7
    io.print_line(int.decimal(if len(d) > 1 { d[1] } else { 0 }) ++ " " ++ int.decimal(b[1]))
}
`

const decimals = `use io
use time
use num
export fn main() {
    n = if time.unix() < 0 { 4 } else { 3 }
    io.print_line(num.decimal(n ÷ 4, 2) ++ " " ++ num.decimal((n + 7) ÷ 8, 3))
}
`

const pastWords = `use io
use time
fn runs(t ∈ Array(0..255)) (Int) { loop i = 0, c = 0 { i >= len(t) -> c; t[i] > 52 -> again(i + 1, c + 1); else -> again(i + 1, c) } }
fn halved(n ∈ Nat) (k ∈ Int) { loop m = n, k = 0 invariant 0 <= m && 0 <= k { m == 0 || k >= 99 -> k; else -> again(m / 2, k + 1) } }
export fn main() {
    n = if time.unix() < 0 { 4 } else { 2^62 + 3 }
    s = utf8_encode(decimal(n))
    t = utf8_encode(decimal(n / 7))
    io.print_line(decimal(runs(s) * 100 + runs(t)) ++ " " ++ decimal(halved(n * 9)))
}
`

// A BODY HOLDS NO INTEGER PAST THE WORDS FOR BEING GIVEN WHAT ALL ITS CALLS GIVE: each call's product is a word's, and of the three taken together none is.
func TestABodyIsNoCauseOfABigInteger(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn mul(x ∈ 0..2^70, y ∈ 0..2^70, z ∈ 0..2^70, b ∈ Array(0..255)) (r ∈ 0..2^210) {
    n = loop i = 0, n = 0 { i >= len(b) -> n; b[i] == 32 -> again(i + 1, n); b[i] == 10 -> n; else -> again(i + 1, i) }
    if n == 7 { 0 } else { if x * y * z > 2^40 + n { 5 } else { 6 } }
}
export fn main() {
    late = time.unix() < 0
    a = if late { 1 } else { 3 }
    b = if late { 2^58 } else { 2^57 }
    t = utf8_encode(if late { "x" } else { "ab" })
    io.print_int(mul(a, b, a, t))
    io.print_int(mul(b, a, a, t))
    io.print_int(mul(a, a, b, t))
}
`
	answersOn(t, src, "5 5 5", "go")
	if s := emittedFor(t, src, "go", ""); strings.Contains(s, "math/big") {
		t.Errorf("an integer of any size is held:\n%s", s)
	}
	if !planted.Due(t) {
		return
	}
	if s := emittedFor(t, src, "go", "eval.PlantClosedExact"); !strings.Contains(s, "math/big") {
		t.Error("PlantClosedExact: no integer of any size is held")
	}
}

// WHAT IS NOT PROVEN NAMES THE CALLS IT IS MADE OF, a table's size as a claim does, and their bodies are opened and no other's.
func TestWhatOverflowsNamesItsCalls(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn low(b ∈ Array(0..255)) (Int) { loop i = 0, n = 0 { i >= len(b) -> n; b[i] == 32 -> again(i + 1, n); n > 900 -> n; else -> again(i + 1, n + b[i]) } }
fn room(b ∈ Array(0..255), k ∈ 0..2^30) (Int) { n = loop i = 0, n = 0 { i >= len(b) -> n; b[i] == 32 -> again(i + 1, n); n > 9 -> 9; else -> again(i + 1, n + 1) }; if n > 7 { k * k } else { k * k - k } }
export fn main() {
    late = time.unix() < 0
    a = utf8_encode(if late { "x" } else { "ab" })
    b = utf8_encode(if late { "yz" } else { "c" })
    n = room(a, if late { 2^20 } else { 9 })
    var t := array { 0 : _ ∈ 0..n - 1 }
    t[1] := low(a)
    io.print_int(low(a) + low(b))
    io.print_int(t[1] + t[0] + room(b, if late { 2^30 } else { 2 }))
}
`
	opened := func(plant string) int {
		in := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		c := exec.Command(oroExe(t), "gen", "-root=../..", "-target=windows", "-o", in+".ll", in)
		c.Env = append(os.Environ(), "ORO_FACTOR_TRACE=1", "ORO_PLANTS="+plant, planted.ReadsBy(t))
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, b)
		}
		return strings.Count(string(b), " is opened: ")
	}
	answersOn(t, src, "294 197", "windows")
	n := opened("")
	if n == 0 {
		t.Error("no body is opened, and one hides how long the table is")
	}
	if !planted.Due(t) {
		return
	}
	if m := opened("ir.PlantOverflowOfAllCalls"); m <= n {
		t.Errorf("PlantOverflowOfAllCalls: %d bodies are opened, and %d without it", m, n)
	}
}

const twoEntries = `fn letters2(b ∈ Array(0..255), z ∈ 0..255) (r ∈ Nat) { loop i = 0, n = 0 { i >= len(b) -> n; b[i] == z -> again(i + 1, n); b[i] == 9 -> n; else -> again(i + 1, n + 1) } }
export fn letters(b ∈ Array(0..255)) (Nat) { loop i = 0, n = 0 { i >= len(b) -> n; b[i] == 32 -> again(i + 1, n); b[i] == 10 -> n; else -> again(i + 1, n + 1) } }
export fn both(b ∈ Array(0..255), c ∈ Array(0..255)) (Int) { letters(b) + letters(c) + letters2(b, 7) + letters2(c, 8) }
d0 = array { 32, 65, 66, 32, 67 }
d1 = array { 65, 66, 32, 67, 68, 69 }
export fn known(k ∈ 0..3) (Int) { if k == 1 { tokens(d0) } else { 40 + tokens(d1) } }
fn tokens(b ∈ Array(0..255)) (Int) where len(b) < 2^20 { var s := array { 0 : _ ∈ 0..31 }; loop i = 0, n = 0 { i >= len(b) || n >= 32 -> n + s[0] * 0; b[i] == 32 -> again(i + 1, n); else -> { s[n] := b[i]; again(i + 1, n + 1) } } }
`

// entriesOf is the Go text of twoEntries, every program closed, under a planted fault.
func entriesOf(t *testing.T, plant string) string {
	t.Helper()
	in := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(in, []byte(twoEntries), 0o644); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(oroExe(t), "gen", "-root=../..", "-name=x", "-o", in+".go", in)
	c.Env = append(os.Environ(), "ORO_PLANTS="+plant, planted.ReadsBy(t))
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	b, err := os.ReadFile(in + ".go")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A BODY'S NAME IS NO ENTRY POINT'S, nor another body's as the target spells it: the second body of letters is Letters2, and so is letters2.
func TestABodyHasANameOfItsOwn(t *testing.T) {
	closing(t)
	names := func(plant string) (int, int) {
		all, one := 0, map[string]bool{}
		for _, l := range strings.Split(entriesOf(t, plant), "\n") {
			if l, ok := strings.CutPrefix(l, "func "); ok {
				all++
				one[l[:strings.Index(l, "(")]] = true
			}
		}
		return all, len(one)
	}
	if all, one := names(""); all != one || all < 5 {
		t.Errorf("%d functions have %d names", all, one)
	}
	if !planted.Due(t) {
		return
	}
	if all, _ := names("eval.PlantBodyNamedAsAnEntry"); all >= 5 {
		t.Errorf("PlantBodyNamedAsAnEntry: %d functions, none lost to another of its name", all)
	}
}

// A CALL OF CONSTANTS IS A VALUE, of a body that does nothing but answer, as it is where no body stands apart.
func TestACallOfConstantsIsAValue(t *testing.T) {
	closing(t)
	if s := entriesOf(t, ""); !strings.Contains(s, "return 45\n") {
		t.Errorf("known is not its value:\n%s", s)
	}
	if !planted.Due(t) {
		return
	}
	if s := entriesOf(t, "eval.PlantConstantCallClosed"); strings.Contains(s, "return 45\n") {
		t.Error("PlantConstantCallClosed: known is its value all the same")
	}
}

// A NUMBER IS ONE HOWEVER IT IS HELD: past the words Windows holds it in a table of digits, and a body asked for a number was said to be given a table, so the whole program went back to being compiled the other way.
func TestANumberOfDigitsIsANumber(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn vary(n ∈ 0..2^23, sum ∈ 0..2^40, squares ∈ 0..2^60) (Nat) where n > 0 && sum * sum <= n * squares { n * squares - sum * sum }
fn half(n ∈ Nat) (r ∈ Nat) { loop r = n, k = 0 { r < 100 || k > 90 -> r; else -> again(r / 2, k + 1) } }
fn said(n ∈ 0..2^23, q ∈ 0..2^60) () where n > 0 && n <= q { io.print_int(half(vary(n, n, q))) }
export fn main() {
    k = if time.unix() < 0 { 2 } else { 8 }
    said(k, 2^50 + k)
    said(k * 1000000, 2^60 - k)
}
`
	fell := func() int {
		was := eval.Bodies.Fell.Get()
		answersOn(t, src, "64 61", "windows")
		return eval.Bodies.Fell.Get() - was
	}
	if n := fell(); n != 0 {
		t.Error("the program does not stand with its bodies apart")
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantDigitsAreATable = true
	defer func() { eval.PlantDigitsAreATable = false }()
	if fell() == 0 {
		t.Error("PlantDigitsAreATable: the program stands")
	}
}

// eight reads a number of 16 bytes out of a text, and its last eight are a table in C's struct, whose length the struct says.
const eight = `use io
use time
use windows/rpcdce
use windows/guiddef
fn odd(g ∈ guiddef.GUID) (Int) {
    (_, r) = rpcdce.UuidIsNil(g)
    loop i = 0, n = 0 { i >= len(g.Data4) || r != 0 -> n; g.Data4[i] % 2 == 1 -> again(i + 1, n + 1); else -> again(i + 1, n) }
}
fn dots(n ∈ Int) (String) { loop i = 0, s = "" { i >= n || i > 9 -> s; else -> again(i + 1, s ++ ".") } }
fn said(a ∈ String) () where nulfree(a) { (g, bad) = rpcdce.UuidFromStringA(a); io.print_line(if bad == 0 { dots(odd(g)) ++ " of " ++ a } else { "no " ++ a }) }
export fn main() () {
    late = time.unix() < 0
    if late { said("6b29fc40") } else { said("6b29fc40-ca47-1067-b31d-00dd010662da") }
    if late { said("6b29") } else { said("6b29fc40-ca47-1067-8000-000000000001") }
}
`
const eightSays = ".... of 6b29fc40-ca47-1067-b31d-00dd010662da . of 6b29fc40-ca47-1067-8000-000000000001"

// A PART OF WHAT THE HOST WROTE IS AS LONG AS THE STRUCT SAYS where a body is given it, too: staging knew it and folded it, and the program was not told.
func TestABodyIsGivenAPartOfAKnownLength(t *testing.T) {
	closing(t)
	fell := func() int {
		was := eval.Bodies.Fell.Get()
		answersOn(t, eight, eightSays, "windows")
		return eval.Bodies.Fell.Get() - was
	}
	if fell() != 0 {
		t.Error("the program does not stand with its bodies apart")
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantPartsLengthUnsaid = true
	defer func() { eval.PlantPartsLengthUnsaid = false }()
	if fell() == 0 { // and compiled the other way it says the same
		t.Error("PlantPartsLengthUnsaid: the program stands")
	}
	// WHAT IS MADE ONCE FOR A TARGET STAYS where an attempt is given up: the next one was refused, `term.lang.release is not a primitive`
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(eight), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, faults := range []string{"eval.PlantPartsLengthUnsaid", "eval.PlantPartsLengthUnsaid,eval.PlantFallForgetsHelpers"} {
		c := exec.Command(oroExe(t), "gen", "-root=../..", "-target=windows", "-name=x", "-o", path+".ll", path) // a compiler that has made nothing yet
		c.Env = append(os.Environ(), "ORO_PLANTS="+faults, planted.ReadsBy(t))
		if out, err := c.CombinedOutput(); (err == nil) == strings.Contains(faults, "Helpers") {
			t.Errorf("with %s: %v\n%s", faults, err, out)
		}
	}
}

// A TEXT WRITTEN OUT IS ITS BYTES where a body opened is given it, as it is where the body is staged there.
func TestAConstantTextsBytesAreKnown(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn shown(x ∈ Array(0..255), s ∈ String) (String) where len(x) <= 1000 {
    t = utf8_encode(s)
    var y := array { 65 : _ ∈ 0..len(x) - 1 }
    loop i = 0 invariant 0 <= i && len(y) == len(x) { i >= len(x) -> (); else -> { if len(t) == 64 { y[i] := t[x[i] % 64] } else { () }; again(i + 1) } }
    ascii(y, 0, len(y))
}
fn bytes(s) (r ∈ Array(0..255)) ensure len(r) <= 1000 { b = utf8_encode(s); if len(b) <= 1000 { b } else { array { 0 : _ ∈ 0..0 } } }
export fn main() {
    a = if time.unix() < 0 { "1" } else { "a1b22" }
    b = if time.unix() < 0 { "2" } else { "2026-12-27" }
    io.print_line(shown(bytes(a), "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"))
    io.print_line(shown(bytes(b), "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"))
}
`
	fell := func() int {
		was := eval.Bodies.Fell.Get()
		answersOn(t, src, "hxiyy ywy2txyty3", "go")
		return eval.Bodies.Fell.Get() - was
	}
	if fell() != 0 {
		t.Error("the program does not stand with its bodies apart")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantConstantTextsBytesAny = true
	defer func() { ir.PlantConstantTextsBytesAny = false }()
	if fell() == 0 {
		t.Error("PlantConstantTextsBytesAny: the program stands")
	}
}
