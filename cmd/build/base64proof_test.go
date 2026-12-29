package build

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION'S NAME IS ITS DEFINITION'S (eval/define.go, arrows; base64-2026-12-19). A definition that takes a function is proven of a symbol of the
// function's parameter's name, and one met inside another's proof took the other's symbol where its own function has none: `zinner`, of a function
// that is not pure, was proven to find a(1) == a(1) by the purity of `outer`'s a, and the program, promising 4, printed 1004. The same name bound by both
// was unbound for the outer by the inner's end.
func TestAFunctionsNameIsItsDefinitions(t *testing.T) {
	planted.Beside(t)
	const captured = "use io\n\nfn zinner(a ∈ fn(d ∈ Int) (Bool)) (r ∈ Bool) ensure r { a(1) == a(1) }\n" +
		"fn outer(a ∈ fn(d ∈ Int) (Int) pure, n ∈ 0..9) (r ∈ Int) ensure r == a(n) {\n    var c := 0\n" +
		"    x = zinner(fn(d) { c := c + 1; c % 2 == 0 })\n    if x { a(n) } else { a(n) + 1000 }\n}\n" +
		"export fn main() { io.print_int(outer(fn(d) { d + 1 }, 3)) }\n"
	if got, err := runOn(t, captured, "go"); err == nil || !strings.Contains(err.Error(), "zinner: the body does not establish its `ensure`") {
		t.Errorf("a claim that rests on another function's purity: want it refused, got %q, %v", got, err)
	}
	// one name in both, and the outer's is bound after the inner's proof: the claim is of the outer's
	const both = "use io\n\nfn zinner(a ∈ fn(d ∈ 0..9) (Int) pure, n ∈ 0..9) (r ∈ Int) where a(0) == 0 ensure r == a(n) { a(n) }\n" +
		"fn outer(a ∈ fn(d ∈ 0..9) (Int) pure, n ∈ 0..9) (r ∈ Int) where a(0) == 0 ensure r == a(n) + a(n) { x = zinner(a, n); x + a(n) }\n" +
		"export fn main() { io.print_int(outer(fn(d) { d * 3 }, 3)) }\n"
	if got, err := runOn(t, both, "go"); err != nil || got != "18" {
		t.Errorf("one name in a definition and in the one it calls: want 18, got %q, %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantArrowUnscoped = true
	defer func() { eval.PlantArrowUnscoped = false }()
	if got, err := runOn(t, captured, "go"); err != nil || got != "1004" {
		t.Errorf("with the symbols in no scope: want the false claim believed and 1004 printed, got %q, %v", got, err)
	}
}

// roundsAndEndings writes a table k at a round and ends it in e + 1 ways, each writing its own of the last e places: r[k·g + j] == x[g] + j of every round, whichever ending. It takes this many for a rule of where a claim is asked to be needed and not only quicker (reversal-2026-12-22).
func roundsAndEndings(k, e int) string {
	var inv, ens, round, ends strings.Builder
	for j := range k {
		fmt.Fprintf(&inv, " && (∀ g ∈ 0..h - 1 : b[%d * g + %d] == x[g] + %d)", k, j, j)
		fmt.Fprintf(&ens, " && (∀ g ∈ 0..len(x) - 1 : r[%d * g + %d] == x[g] + %d)", k, j, j)
		fmt.Fprintf(&round, "            b[%d * h + %d] := x[h] + %d;\n", k, j, j)
	}
	for i := range e + 1 {
		at := fmt.Sprint(i)
		if i == e {
			at = "_"
		}
		fmt.Fprintf(&ends, "            %s -> { ", at)
		for j := range i {
			fmt.Fprintf(&ends, "b[%d * n + %d] := %d; ", k, j, i+j)
		}
		ends.WriteString("b }\n")
	}
	return fmt.Sprintf("fn spaced(x ∈ Array(0..99)) (r ∈ Array(Int)) where len(x) <= 1000 ensure len(r) == %d * len(x) + %d%s {\n    n = len(x)\n    var b := array { 0 : _ ∈ 0..%d * n + %d - 1 }\n"+
		"    loop h = 0 invariant 0 <= h && h <= n && len(b) == %d * n + %d%s {\n        h >= n -> case len(x) %% %d {\n%s        }\n        else -> {\n%s            again(h + 1)\n        }\n    }\n}\n"+
		"export fn main() { r = spaced(alloc(array { 7 * i : i ∈ 0..4 })); ignore(r); 0 }\n", k, e, ens.String(), k, e, k, e, inv.String(), e+1, ends.String(), round.String())
}

// A CLAIM ABOUT WHAT A CHOICE OR A LOOP ENDED WITH IS OWED AT EACH EXIT (ir/prove.go, atExits; base64-2026-12-19). Each arm writes its own places of a
// table and says nothing of the rest, and what it says of every element was lost where the arms meet: an encoder that writes its whole groups in a loop
// and the last one in an arm of its length could not promise its groups.
func TestAClaimIsOwedAtEachExit(t *testing.T) {
	planted.Beside(t)
	of := func(last string) string {
		return "use io\n\nfn doubled(x ∈ Array(0..99)) (r ∈ Array(Int)) where 2 <= len(x) && len(x) <= 1000\n" +
			"    ensure len(r) == len(x) && (∀ i ∈ 0..len(x) - 3 : r[i] == 2 * x[i])\n{\n    n = len(x)\n    var b := array { 0 : _ ∈ 0..n - 1 }\n" +
			"    loop h = 0\n        invariant 0 <= h && h <= n - 2 && len(b) == n && (∀ i ∈ 0..h - 1 : b[i] == 2 * x[i])\n    {\n" +
			"        h >= n - 2 -> case n % 3 {\n            0 -> b\n            1 -> { b[n - 1] := 7; b }\n            _ -> { b[n - 1] := 8; b[" + last + "] := 9; b }\n        }\n" +
			"        else -> { b[h] := 2 * x[h]; again(h + 1) }\n    }\n}\n\n" +
			"export fn main() {\n    r = doubled(alloc(array { i : i ∈ 0..4 }))\n    io.print_int(r[0] + r[1] * 10 + r[2] * 100 + r[3] * 1000 + r[4] * 10000)\n}\n"
	}
	for _, tg := range []string{"go", "js", "windows"} {
		if got, err := runOn(t, of("n - 2"), tg); err != nil || got != "89420" {
			t.Errorf("%s: want 89420, got %q, %v", tg, got, err)
		}
	}
	if got, err := runOn(t, groupsAndALast, "go"); err != nil || got != "8 66" {
		t.Errorf("an encoder's groups and its last: want 8 66, got %q, %v", got, err)
	}
	refused := func(why string) {
		t.Helper()
		if got, err := runOn(t, of("0"), "go"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
			t.Errorf("%s: want the ensure refused, got %q, %v", why, got, err)
		}
	}
	refused("an arm that writes over a promised place")
	if _, err := runOnMayFail(t, roundsAndEndings(16, 8), "go"); err != nil {
		t.Errorf("sixteen a round and nine endings: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantExitsUnasked = true
	if _, err := runOnMayFail(t, roundsAndEndings(16, 8), "go"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
		t.Errorf("with the exits unasked: want the true claim refused, got %v", err)
	}
	ir.PlantExitsUnasked = false
	ir.PlantOneExitAsked = true
	defer func() { ir.PlantOneExitAsked = false }()
	if _, err := runOn(t, of("0"), "go"); err != nil {
		t.Errorf("with one exit asked: want the false claim accepted, so the witness can fail, got %v", err)
	}
}

// groupsAndALast is base64's encoder (lib/base64.oro) as first written: its whole groups promised, its last one written in an arm.
const groupsAndALast = `use io
set Byte = 0..255
set Digit = 0..63

fn encoded(x ∈ Array(Byte), a ∈ fn(d ∈ Digit) (Byte) pure) (r ∈ Array(Byte))
    where len(x) <= 2^40
    ensure len(r) == (len(x) + 2) / 3 * 4 &&
        (∀ g ∈ 0..len(x) / 3 - 1 : r[4 * g] == a(x[3 * g] / 4) && r[4 * g + 1] == a(x[3 * g] % 4 * 16 + x[3 * g + 1] / 16) &&
            r[4 * g + 2] == a(x[3 * g + 1] % 16 * 4 + x[3 * g + 2] / 64) && r[4 * g + 3] == a(x[3 * g + 2] % 64))
{
    n = len(x) / 3
    var b := array { 61 : _ ∈ 0..(len(x) + 2) / 3 * 4 - 1 }
    loop h = 0
        invariant 0 <= h && h <= n && len(b) == (len(x) + 2) / 3 * 4 &&
            (∀ g ∈ 0..h - 1 : b[4 * g] == a(x[3 * g] / 4) && b[4 * g + 1] == a(x[3 * g] % 4 * 16 + x[3 * g + 1] / 16) &&
                b[4 * g + 2] == a(x[3 * g + 1] % 16 * 4 + x[3 * g + 2] / 64) && b[4 * g + 3] == a(x[3 * g + 2] % 64))
    {
        h >= n -> {
            case len(x) - 3 * n {
                0 -> b
                1 -> {
                    c1 ∈ Byte = a(x[3 * n] / 4)
                    c2 ∈ Byte = a(x[3 * n] % 4 * 16)
                    b[4 * n] := c1
                    b[4 * n + 1] := c2
                    b
                }
                _ -> {
                    c1 ∈ Byte = a(x[3 * n] / 4)
                    c2 ∈ Byte = a(x[3 * n] % 4 * 16 + x[3 * n + 1] / 16)
                    c3 ∈ Byte = a(x[3 * n + 1] % 16 * 4)
                    b[4 * n] := c1
                    b[4 * n + 1] := c2
                    b[4 * n + 2] := c3
                    b
                }
            }
        }
        else -> {
            p = x[3 * h]
            q = x[3 * h + 1]
            s = x[3 * h + 2]
            c1 ∈ Byte = a(p / 4)
            c2 ∈ Byte = a(p % 4 * 16 + q / 16)
            c3 ∈ Byte = a(q % 16 * 4 + s / 64)
            c4 ∈ Byte = a(s % 64)
            b[4 * h] := c1
            b[4 * h + 1] := c2
            b[4 * h + 2] := c3
            b[4 * h + 3] := c4
            again(h + 1)
        }
    }
}

export fn main() {
    r = encoded(alloc(array { i * 5 + 4 : i ∈ 0..3 }), fn(d) { d + 65 })
    io.print_int(len(r))
    io.print_int(r[0])
}
`

// b64 (examples/codec/b64.oro) IS THE TOOL'S, both ways: Go's encoding/base64 streamed, on lengths about a group and on 300,000 bytes; and what is no
// encoding has status 1 and is said.
func TestB64AgreesWithGo(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "b64.exe")
	if err := run("../../targets", "../../examples/codec/b64.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	draw := rand.New(rand.NewSource(planted.Seed(t)))
	for _, n := range []int{0, 1, 2, 3, 4, 300001} {
		x := make([]byte, n)
		draw.Read(x)
		there := program(exe)
		there.Stdin = bytes.NewReader(x)
		y, err := there.Output()
		if want := base64.StdEncoding.EncodeToString(x) + "\n"; err != nil || string(y) != want {
			t.Errorf("%d bytes: %d letters and %v, want %d letters", n, len(y), err, len(want))
		}
		back := program(exe, "-d")
		back.Stdin = bytes.NewReader(y)
		if z, err := back.Output(); err != nil || !bytes.Equal(z, x) {
			t.Errorf("%d bytes there and back: %d and %v", n, len(z), err)
		}
	}
	bad := program(exe, "-d")
	bad.Stdin = strings.NewReader("Zm9v!!!!")
	var said strings.Builder
	bad.Stderr = &said
	if out, err := bad.Output(); err == nil || string(out) != "foo" || !strings.Contains(said.String(), "b64: illegal base64 data") {
		t.Errorf("no encoding: printed %q, said %q, %v; want foo, Go's reason and status 1", out, said.String(), err)
	}
}

// lib/base64's two maps are the RFC's, by Go's package: of random bytes of every length about a group, on both alphabets, there and back. That the
// second undoes the first is proven (examples/codec/base64law.oro); that the first is the RFC's is asked here.
func TestTheLibrarysBase64IsTheRFCs(t *testing.T) {
	t.Parallel()
	const src = "use go\nuse go/os as gos\nuse go/os/File\nuse go/io\nuse base64\nuse result\n\n" +
		"fn out(b) { (n, r) = File.Write(gos.Stdout(), b); ignore(r); () }\n\n" +
		"export fn main() {\n    (t, e) = io.ReadAll(gos.Stdin())\n    ignore(e)\n    if len(t) <= 2^30 {\n" +
		"        y = base64.encode(t)\n        out(y)\n        out(base64.encode_url(t))\n        case base64.decode(y) { 'some(z) -> { out(z); () }; 'none -> () }\n    } else { () }\n}\n"
	dir := t.TempDir()
	path, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	draw := rand.New(rand.NewSource(planted.Seed(t)))
	for _, n := range []int{0, 1, 2, 3, 4, 5, 100, 10001} {
		x := make([]byte, n)
		draw.Read(x)
		c := program(exe)
		c.Stdin = bytes.NewReader(x)
		got, err := c.Output()
		if want := base64.StdEncoding.EncodeToString(x) + base64.URLEncoding.EncodeToString(x) + string(x); err != nil || string(got) != want {
			t.Errorf("%d bytes: the library's %d bytes are not Go's %d, %v", n, len(got), len(want), err)
		}
	}
}

// A PROGRAM'S `out` IS ITS OWN (core/outcell.go; base64-2026-12-19). `out T` as an argument is the language's, a cell for one host call; `out(b)` is a call, of
// what the program named so, a definition or a function in a block. Both were read as the first, and the program's was passed by: its effects were not
// done, and nothing was said. A cell for one call stands beside them.
func TestAProgramsOutIsItsOwn(t *testing.T) {
	planted.Beside(t)
	const src = "use io\n\nfn out(b) { io.print_int(b); 0 }\n\n" +
		"export fn main() {\n    ignore(out(7))\n    { out = fn(x) { x * 2 }; io.print_int(out(21)) }\n}\n"
	for _, tg := range []string{"go", "js", "windows"} {
		if got, err := runOn(t, src, tg); err != nil || got != "7 42" {
			t.Errorf("%s: want 7 42, got %q, %v", tg, got, err)
		}
	}
	const cell = "use go\nuse go/fmt\n\nexport fn main() {\n    (n, k, e) = fmt.Sscan(\"42\", out Int)\n    ignore(k)\n    ignore(e)\n    ignore(fmt.Println(n))\n}\n"
	if got, err := runOn(t, cell, "go"); err != nil || got != "42" {
		t.Errorf("a cell for one call: want 42, got %q, %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantOutIsAWord = true
	defer func() { core.PlantOutIsAWord = false }()
	if got, err := runOn(t, src, "go"); err == nil && got == "7 42" {
		t.Errorf("with `out T` read as a name's application the program's `out` is still its own: the witness cannot fail")
	}
}

// A PROOF ASKS WHAT IT HAS NOT ASKED, AND WHERE IT IS KNOWN (ir/prove.go; proofcost-2026-12-19). The last attempt at a claim gathers facts for twelve rounds where the one
// before did for two, and where they are the same facts it is the same question; and a claim of a table that arms wrote is asked at the arms before all there is at
// the join is searched. Neither changes a verdict, so what is counted is the attempts.
func TestAProofAsksWhereItIsKnown(t *testing.T) {
	n := 0
	tries := func() (hard, same int) {
		t.Helper()
		ir.HardTries.Zero()
		ir.SameAsked.Zero()
		n++ // another name each time: a theorem proven is not proven again, in this process or on this machine
		src := strings.ReplaceAll(roundsAndEndings(16, 8), "spaced(", fmt.Sprintf("spaced%d%d(", time.Now().UnixNano()%1_000_000, n))
		if _, err := runOnMayFail(t, src, "go"); err != nil {
			t.Fatal(err)
		}
		if ir.HardTries.Get() == 0 {
			t.Fatal("nothing was asked, so nothing is seen: the proof was had from before")
		}
		return ir.HardTries.Get(), ir.SameAsked.Get()
	}
	hard, _ := tries()
	ir.PlantExitsAskedLast = planted.Due(t)
	last, same := tries()
	if planted.Due(t) && (last <= hard || same == 0) {
		t.Errorf("the exits asked first %d times, and last %d, %d of them of the same facts: want fewer, and some", hard, last, same)
	}
	ir.PlantAskedTwice = true
	_, twice := tries()
	ir.PlantExitsAskedLast, ir.PlantAskedTwice = false, false
	if twice != 0 {
		t.Errorf("asked whatever the attempt before was of, %d are known for the same", twice)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLongChainFirst = true // the exits of a chain of many arms, each asked before the join that has it whole
	chain, _ := tries()
	ir.PlantLongChainFirst = false
	if chain <= hard {
		t.Errorf("a long chain's exits asked first %d times, and after the join %d: want fewer", chain, hard)
	}
	t.Logf("%d attempts, %d with the exits last, %d the same, %d with a long chain's first", hard, last, same, chain)
}
