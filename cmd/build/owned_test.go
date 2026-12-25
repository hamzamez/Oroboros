package build

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// ownedRun builds src on target, beside a host module of its own where held is one, and answers what it prints, or why it is refused.
func ownedRun(t *testing.T, target, src, held string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.MkdirAll(filepath.Join(dir, "held"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "held", target+".oro"), []byte(held), 0o644); held != "" && err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art, mk := artifact(dir, target)
	cmd, err := built(mk, func() error { return run("../../targets", path, target, art, "../../lib", false, false, "") })
	if err != nil {
		return "refused: " + err.Error()
	}
	out, err := cmd.Output()
	if err != nil {
		return "stopped: " + err.Error()
	}
	return strings.ReplaceAll(strings.TrimSpace(string(out)), "\r", "")
}

// WHAT A FUNCTION THE HOST KEEPS HOLDS IS ITS OWN: each round's function prints that round's number, whenever Go runs it. The numbers are past the word, so each is a *big.Int, and the next round was given
// the one before to write its own in.
func TestWhatAKeptFunctionHoldsIsItsOwn(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
use go/sync
use go/sync/WaitGroup
export fn main() () {
    w = sync.newWaitGroup()
    loop i = 1, x = 3 { i > 6 -> (); else -> {
        y = x * x + i
        ignore(WaitGroup.Go(w, fn() { ignore(io.print_line(int.decimal(i) ++ " " ++ int.decimal(y))) }))
        again(i + 1, y) } }
    ignore(WaitGroup.Wait(w))
}
`
	const want = "1 10\n2 102\n3 10407\n4 108305653\n5 11730114471756414\n6 137595585520509255456506150139402"
	said := func() string {
		ls := strings.Split(ownedRun(t, "go", src, ""), "\n")
		sort.Strings(ls) // in what order they run is Go's
		return strings.Join(ls, "\n")
	}
	if got := said(); got != want {
		t.Errorf("the numbers six kept functions hold are\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKeptCapturesLent = true
	defer func() { ir.PlantKeptCapturesLent = false }()
	if said() == want {
		t.Error("PlantKeptCapturesLent: what a kept function holds lent to the call that takes it, each number is right still")
	}
}

// A KEY READ OUT OF keys(m) IS m'S, though the table it is read out of owns none: m lives while it is used.
func TestAKeyOfKeysIsTheMaps(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
fn next(i ∈ 0..9) (String) {
    var m := map(4)
    m["key " ++ int.decimal(i)] := i
    ks = keys(m)
    if len(ks) > 0 { ks[0] } else { "none" }
}
export fn main() {
    loop i = 0, s = "" { i >= 5 -> ignore(io.print_line(s)); else -> {
        k = next(i)
        ignore(io.print_line("text number " ++ int.decimal(i)))
        again(i + 1, k ++ ", " ++ s) } }
}
`
	const want = "key 4, key 3, key 2, key 1, key 0,"
	if got := ownedRun(t, "windows", src, ""); !strings.HasSuffix(got, "\n"+want) {
		t.Errorf("the first key of five maps is\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLentIsNotLentOn = true
	defer func() { ir.PlantLentIsNotLentOn = false }()
	if got := ownedRun(t, "windows", src, ""); !strings.Contains(got, "is used after it is released") {
		t.Errorf("PlantLentIsNotLentOn: a key read after its map is given back is W11's to refuse, and it is\n%s", got)
	}
}

// WHAT A DEFINITION GIVES TO A HOST THAT KEEPS IT, THE DEFINITION KEEPS: ten tables of ten lengths are noted by one, and the host is asked each length after. The same program with every definition
// written out where it is called was right, so what is kept as a function changed the answer.
func TestADefinitionKeepsWhatItsHostDoes(t *testing.T) {
	const held = `provides windows held {
    // the host keeps the table's address, and says nothing of giving it back
    pub fn put(k ∈ 0..2^32-1, p ∈ Array(0..255)) (r ∈ -2^31..2^31-1) ensure p' == p { host expr call TlsSetValue stdcall lib "kernel32" }
    pub fn at(k ∈ 0..2^32-1) (r ∈ -2^63..2^63-1) { host expr call TlsGetValue stdcall lib "kernel32" }
    pub fn long(p ∈ -2^63..2^63-1) (r ∈ -2^31..2^31-1) { host expr call lstrlenA stdcall lib "kernel32" }
}
`
	// a definition that gives the host, for good, a table it was itself given; its table a buffer frozen
	const src = `use io
use int
use held
fn note(t ∈ Array(0..255), k ∈ 1..40) (0..1000) {
    n = loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, (s + t[i]) % 1001) }
    ignore(held.put(k, t))
    n
}
fn made(k ∈ 0..5, c ∈ 0..255) (Array(0..255)) {
    var b := array { c : _ ∈ 0..19999 }
    b[100 * k] := 0
    b
}
export fn main() () {
    loop k = 1, s = 0 { k > 5 -> ignore(io.print_line(int.decimal(s))); else -> {
        t = made(k, 97)
        x = note(t, k)
        u = made(6 - k, 98)
        y = note(u, k + 10)
        again(k + 1, (s + x + y + t[3] + u[5]) % 1000) } }
    loop k = 1 { k > 5 -> (); else -> { ignore(io.print_line(int.decimal(held.long(held.at(k))) ++ " " ++ int.decimal(held.long(held.at(k + 10))))); again(k + 1) } }
}
`
	const want = "530\n100 500\n200 400\n300 300\n400 200\n500 100"
	fell := eval.Factored.FellBack.Get()
	if got := ownedRun(t, "windows", src, held); got != want {
		t.Errorf("the lengths of ten tables the host holds are\n%s", got)
	}
	if n := eval.Factored.FellBack.Get(); n != fell {
		t.Error("a definition that gives its table to a host that keeps it is kept as a function, and is not")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantProgramKeepsNothing = true
	defer func() { ir.PlantProgramKeepsNothing = false }()
	ownedRun(t, "windows", src, held)
	if eval.Factored.FellBack.Get() == fell { // W11 refuses the program with its definitions kept, and they are written out instead
		t.Error("PlantProgramKeepsNothing: a table given back while the host has it, W11 says nothing")
	}
}

// A DEFINITION THAT SENDS IS CALLED TWICE: its table goes in a message to the process it runs in, whose scheduler is one function, so no copy of it is kept as another.
func TestADefinitionThatSendsIsCalledTwice(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
set M = 'job(Array(0..999)) ∪ 'stop
fn made(k ∈ 0..9, c ∈ 0..999) (Array(0..999)) {
    var b := array { c : _ ∈ 0..19999 }
    b[100 * k] := 1
    b
}
fn mail(t ∈ Array(0..999), k ∈ 0..9) (0..9) receive M {
    loop i = 0 { i >= len(t) -> (); else -> again(i + 1) }
    send(self, 'job(t))
    k
}
export fn main() () receive M {
    n = loop i = 0, s = 0 { i > 4 -> s; else -> { t = made(i, 3); x = mail(t, i); u = made(i, 5); y = mail(u, i); again(i + 1, (s + x + y + t[7] + u[7]) % 100) } }
    send(self, 'stop)
    loop s = 0 { receive { 'job(t) -> { x = if len(t) > 101 { t[101] } else { 0 }; again((s + x) % 100000) }; 'stop -> ignore(io.print_line(int.decimal(s) ++ " " ++ int.decimal(n))) } }
}
`
	if got := ownedRun(t, "windows", src, ""); got != "40 60" {
		t.Errorf("ten tables sent by one definition are read as\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantSendsKept = true
	defer func() { eval.PlantSendsKept = false }()
	if got := ownedRun(t, "windows", src, ""); !strings.HasPrefix(got, "refused: ") {
		t.Errorf("PlantSendsKept: a definition that sends is kept as a function, and the program prints\n%s", got)
	}
}
