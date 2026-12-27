package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// implicitProbe is a kind of the test's own with both maps (ADR 0292): an object is a count and a number, and the module writes down each thing that is done, a digit each, in the order it is done: an object's number where its last owner ends it, 8 where it is had twice, 9 where it is used after its
// end or ended again, and what the program notes. `live` is how many owners there are.
const implicitProbe = `module windows/probe {
    pub set Obj = host "PROBE_OBJ__*"
    pub set Lone = host "PROBE_LONE__*"
    fn globals() () { host stmt "store i64 0, ptr @probe.live" import "@probe.live = internal global i64 0\n@probe.log = internal global i64 0\n@probe.at = internal global i64 0\n@probe.objs = internal global [4096 x [2 x i64]] zeroinitializer" }
    pub fn new(n ∈ 0..7) (o ∈ Obj) ensure o ↦ _ { host expr "%i${#} = atomicrmw add ptr @probe.at, i64 1 monotonic\n%l${#} = atomicrmw add ptr @probe.live, i64 1 monotonic\n%p${#} = getelementptr [2 x i64], ptr @probe.objs, i64 %i${#}\nstore i64 1, ptr %p${#}\n%q${#} = getelementptr i8, ptr %p${#}, i64 8\nstore i64 ${n:v}, ptr %q${#}\n${o} = getelementptr i8, ptr %p${#}, i64 0" }
    pub fn may(n ∈ 0..7, yes ∈ Bool) (o ∈ Option(Obj)) ensure o ↦ _ { host expr "%i${#} = atomicrmw add ptr @probe.at, i64 1 monotonic\n%y${#} = zext ${yes} to i64\n%l${#} = atomicrmw add ptr @probe.live, i64 %y${#} monotonic\n%p${#} = getelementptr [2 x i64], ptr @probe.objs, i64 %i${#}\nstore i64 1, ptr %p${#}\n%q${#} = getelementptr i8, ptr %p${#}, i64 8\nstore i64 ${n:v}, ptr %q${#}\n${o} = select ${yes}, ptr %p${#}, ptr null" niche NULL }
    pub fn lone(n ∈ 0..7) (o ∈ Lone) ensure o ↦ _ { host expr "%i${#} = atomicrmw add ptr @probe.at, i64 1 monotonic\n%l${#} = atomicrmw add ptr @probe.live, i64 1 monotonic\n%p${#} = getelementptr [2 x i64], ptr @probe.objs, i64 %i${#}\nstore i64 1, ptr %p${#}\n%q${#} = getelementptr i8, ptr %p${#}, i64 8\nstore i64 ${n:v}, ptr %q${#}\n${o} = getelementptr i8, ptr %p${#}, i64 0" }
    // an object's number, written down as it is read
    pub fn use(o ∈ Obj) (r ∈ 0..9) ensure o' ↦ _ { host expr "USE" }
    pub fn look(o ∈ Lone) (r ∈ 0..9) ensure o' ↦ _ { host expr "USE" }
    pub fn note(d ∈ 0..9) () { host stmt "%g${#} = load i64, ptr @probe.log\n%h${#} = mul i64 %g${#}, 10\n%j${#} = add i64 %h${#}, ${d:v}\nstore i64 %j${#}, ptr @probe.log" }
    pub fn log() (r ∈ 0..2^63-1) { host expr "%g${#} = load i64, ptr @probe.log\nstore i64 0, ptr @probe.log\n${r} = add i64 %g${#}, 0" }
    pub fn live() (-4096..4096) { host expr "load i64, ptr @probe.live" }
    // a call that takes one and ends it
    pub fn give(o ∈ Obj) () where o ↦ _ { host stmt "END" }
    pub fn drop(o ∈ Obj) () implicit where o ↦ _ { host stmt "END" }
    pub fn end(o ∈ Lone) () implicit where o ↦ _ { host stmt "END" }
    pub fn twice(o ∈ Obj) (q ∈ Obj) implicit ensure q == o && q ↦ _ {
        host expr "%a${#} = load i64, ${o}\n%b${#} = add i64 %a${#}, 1\nstore i64 %b${#}, ${o}\n%l${#} = atomicrmw add ptr @probe.live, i64 1 monotonic\n%g${#} = load i64, ptr @probe.log\n%h${#} = mul i64 %g${#}, 10\n%j${#} = add i64 %h${#}, 8\nstore i64 %j${#}, ptr @probe.log\n${q} = getelementptr i8, ${o}, i64 0"
    }
    pub fn begin() () { globals() }
}
`

// what an object says of itself: its number, or 9 where nobody has it
const probeUse = `%a${#} = load i64, ${o}\n%c${#} = icmp sgt i64 %a${#}, 0\n%q${#} = getelementptr i8, ${o}, i64 8\n%n${#} = load i64, ptr %q${#}\n${r} = select i1 %c${#}, i64 %n${#}, i64 9`

// an owner gone: the number written down where it was the last, 9 where there was none
const probeEnd = `%a${#} = load i64, ${o}\n%b${#} = sub i64 %a${#}, 1\nstore i64 %b${#}, ${o}\n%l${#} = atomicrmw sub ptr @probe.live, i64 1 monotonic\n%c${#} = icmp sgt i64 %a${#}, 0\n%q${#} = getelementptr i8, ${o}, i64 8\n%n${#} = load i64, ptr %q${#}\n%d${#} = select i1 %c${#}, i64 %n${#}, i64 9\n` +
	`%m${#} = icmp eq i64 %a${#}, 1\n%x${#} = icmp slt i64 %a${#}, 1\n%w${#} = or i1 %m${#}, %x${#}\n%g${#} = load i64, ptr @probe.log\n%h${#} = mul i64 %g${#}, 10\n%j${#} = add i64 %h${#}, %d${#}\n%k${#} = select i1 %w${#}, i64 %j${#}, i64 %g${#}\nstore i64 %k${#}, ptr @probe.log`

// implicitCases are bodies over a number n, 5 as the program runs, and what each writes down.
var implicitCases = []struct{ what, body, log string }{
	{"after its last use", "o = P.new(1); a = P.use(o); P.note(a); P.note(5)", "115"},
	{"never used", "ignore(P.new(1)); P.note(5)", "15"},
	{"two, the last made first", "o = P.new(1); p = P.new(2); P.note(P.use(p)); P.note(P.use(o)); P.note(5)", "22115"},
	{"as an arm that does not use it is entered", "o = P.new(1); P.note(6); if n > 7 { P.note(P.use(o)) } else { P.note(5) }; P.note(4)", "6154"},
	{"in the arm that does", "o = P.new(1); P.note(6); if n < 7 { P.note(P.use(o)); P.note(5) } else { P.note(7) }; P.note(4)", "61154"},
	{"used after the choice", "o = P.new(1); if n > 7 { P.note(3) } else { P.note(5) }; P.note(P.use(o)); P.note(4)", "5114"},
	{"in every round", "o = P.new(1); loop i = 0 { i >= n - 2 -> P.note(6); else -> { P.note(P.use(o)); again(i + 1) } }; P.note(4)", "111164"},
	{"made in each round", "loop i = 0 { i >= n - 2 -> P.note(6); else -> { o = P.new(i + 1); P.note(5); again(i + 1) } }", "1525356"},
	{"one at each round, kept to the next", "r = loop i = 0, o = P.new(1) { i >= n - 2 -> P.use(o); else -> { p = P.new(i + 2); P.note(P.use(o)); again(i + 1, p) } }; P.note(r)", "11223344"},
	{"the program's own ending", "o = P.new(1); P.drop(o); P.note(5)", "15"},
	{"the program's own ending in one arm", "o = P.new(1); if n > 7 { P.drop(o) } else { P.note(5) }; P.note(4)", "154"},
	{"held longer", "o = P.new(1); P.note(P.use(o)); P.note(5); P.drop(o); P.note(4)", "1514"},
	{"given to a call", "o = P.new(1); P.give(o); P.note(5)", "15"},
	{"given to a call and used after", "o = P.new(1); P.give(o); P.note(P.use(o)); P.note(5)", "8115"},
	{"one of two", "o = P.new(1); p = P.new(2); q = if n > 7 { o } else { p }; P.note(6); P.note(P.use(q)); P.note(4)", "16224"},
	{"one of two, and both after", "o = P.new(1); p = P.new(2); q = if n > 7 { o } else { p }; P.note(P.use(q)); P.note(6); P.note(P.use(o)); P.note(P.use(p))", "8261122"},
	{"none", "case P.may(1, n > 7) { 'some(o) -> P.note(P.use(o)); 'none -> P.note(5) }; P.note(4)", "54"},
	{"some", "case P.may(1, n < 7) { 'some(o) -> P.note(P.use(o)); 'none -> P.note(5) }; P.note(4)", "114"},
	{"some, not looked at", "ignore(P.may(1, n < 7)); P.note(4)", "14"},
	{"one that may be none, or another", "o = if n < 7 { P.may(1, n > 7) } else { P.may(2, true) }; P.note(5); case o { 'some(p) -> P.note(P.use(p)); 'none -> P.note(6) }; P.note(4)", "564"},
	{"read by a table's entries", "o = P.new(1); f = alloc(array { P.use(o) : k ∈ 0..n - 3 }); P.note(5); P.note(f[1])", "151"},
	{"by a definition", "o = P.new(1); P.note(seen(o)); P.note(4)", "144"},
	{"made by a definition", "o = made(3); P.note(P.use(o)); P.note(4)", "334"},
}

// A KIND THAT SAYS HOW ITS VALUES END IS ENDED BY THE COMPILER (ADR 0292, ir/implicit.go), at the last use on every path and no later, seen by running: each case writes down what is done in the order it is done, and at its end nothing is left.
func TestAKindEndsItself(t *testing.T) {
	planted.Beside(t)
	decl := strings.ReplaceAll(strings.ReplaceAll(implicitProbe, `"USE"`, `"`+probeUse+`"`), `"END"`, `"`+probeEnd+`"`)
	var src, want strings.Builder
	src.WriteString("use io\nuse os\nuse int\nuse windows/probe as P\nfn seen(o ∈ P.Obj) (0..9) { if P.use(o) > 4 { 5 } else { 4 } }\nfn made(n ∈ 1..3) (o ∈ P.Obj) ensure o ↦ _ { o = P.new(n); o }\n")
	for i, c := range implicitCases {
		fmt.Fprintf(&src, "fn case%d(n ∈ 5..6) () { %s }\n", i, c.body)
	}
	src.WriteString("export fn main() () {\n    P.begin()\n    n = 5 + (len(os.Args()) - 1) mod 2\n")
	for i, c := range implicitCases {
		fmt.Fprintf(&src, "    case%d(n)\n    io.print_line(int.decimal(P.log()) ++ \" \" ++ int.decimal(P.live()))\n", i)
		want.WriteString(c.log + " 0\n")
	}
	src.WriteString("}\n")
	run := func(target string) string {
		dir, layer := t.TempDir(), t.TempDir()
		path := filepath.Join(dir, "p.oro")
		if err := os.Mkdir(filepath.Join(layer, "windows"), 0o755); err != nil {
			t.Fatal(err)
		}
		for at, text := range map[string]string{path: src.String(), filepath.Join(layer, "windows", "probe.oro"): decl} {
			if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		art, mk := artifact(dir, target)
		cmd, err := built(mk, func() error {
			return run(layer+string(os.PathListSeparator)+"../../targets", path, target, art, "../../lib", false, false, "")
		})
		if err != nil {
			return "refused: " + err.Error()
		}
		out, err := cmd.Output()
		if err != nil {
			return "stopped: " + err.Error()
		}
		return strings.ReplaceAll(string(out), "\r", "")
	}
	got := run("windows")
	if strings.HasPrefix(got, "refused") || strings.HasPrefix(got, "stopped") {
		t.Fatal(got)
	}
	gs, ws := strings.Split(got, "\n"), strings.Split(want.String(), "\n")
	for i, c := range implicitCases {
		if i >= len(gs) || gs[i] != ws[i] {
			t.Errorf("%s: want %q, got %q", c.what, ws[i], gs[min(i, len(gs)-1)])
		}
	}
	if t.Failed() {
		return
	}
	if !planted.Due(t) {
		return
	}
	// W19 finds each of the faults where the program is compiled, so it is let say nothing, and what is seen is the program's own count
	for _, c := range []struct {
		name string
		p    *bool
		at   int    // the first case that says otherwise
		log  string // and what it writes down
	}{
		{"PlantNothingEnded", &ir.PlantNothingEnded, 0, "15 1"},
		{"PlantEndedInOneArm", &ir.PlantEndedInOneArm, 3, "654 1"},
		{"PlantEndedLate", &ir.PlantEndedLate, 0, "15 1"}, // where main ends, every small case being in its one body (closedwin-2026-12-27)
		{"PlantNoSecondOwner", &ir.PlantNoSecondOwner, 13, "1995 -1"},
	} {
		*c.p = true
		if c.p != &ir.PlantEndedLate {
			ir.PlantTakenIsKept, ir.PlantTakenIsRead, ir.PlantTakenIsAnyones = true, true, true
		}
		bad := run("windows")
		*c.p, ir.PlantTakenIsKept, ir.PlantTakenIsRead, ir.PlantTakenIsAnyones = false, false, false, false
		first := 0
		bs := strings.Split(bad, "\n")
		for first < len(implicitCases) && first < len(bs) && bs[first] == ws[first] {
			first++
		}
		if first != c.at || bs[min(first, len(bs)-1)] != c.log {
			t.Errorf("%s: want case %d to write %q, got case %d and %q", c.name, c.at, c.log, first, bs[min(first, len(bs)-1)])
		}
	}
	ir.PlantTableOfNumbersIsAPart = true
	if bad := run("windows"); !strings.Contains(bad, "is read after") {
		t.Errorf("a table of numbers taken for a part of what they were read from: want it refused, got %.300s", bad)
	}
	ir.PlantTableOfNumbersIsAPart = false
}

// A TEXT OF COM'S IS ENDED BY THE COMPILER (targets/win32/bstr.oro, ADR 0292), Windows' own, on both members of the family: a thousand texts are made, each asked its size, or left unread in an arm, or freed by the program, and the process's heap holds no more after them than before.
func TestABstrEndsItself(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
use windows/heapapi
use windows/bstr
fn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }
fn once(i ∈ 0..999) (0..255) {
    n = 2000 + i
    case bstr.of(array { (i + k) mod 251 : k ∈ 0..2 * n - 1 }) {
        'some(b) -> {
            m = bstr.size(b)
            if i mod 3 == 0 { m mod 256 } else { if i mod 3 == 1 { bstr.free(b); 7 } else { 9 } }
        }
        'none -> 0
    }
}
fn last(n ∈ 1..9) (0..255) {
    case bstr.of(array { 65 + k : k ∈ 0..2 * n - 1 }) {
        'some(b) -> { m = bstr.size(b); if m == 2 * n { var d := array { 0 : k ∈ 0..2 * n - 1 }; bstr.copy(b, d, 2 * n); d[2 * n - 1] } else { 0 } }
        'none -> 0
    }
}
export fn main() () {
    ignore(once(1))
    a = live()
    s = loop i = 0, s = 0 { i >= 1000 -> s; else -> again(i + 1, (s * 31 + once(i)) mod 1000003) }
    b = live()
    io.print_line(int.decimal(s) ++ " " ++ int.decimal(last(5)) ++ (if b - a > 100000 { ", lost" } else { ", kept none" }))
}
`
	run := func(target string) string {
		dir := t.TempDir()
		path := filepath.Join(dir, "p.oro")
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
		return strings.TrimSpace(string(out))
	}
	sum := 0
	for i := range 1000 {
		n := 2 * (2000 + i)
		sum = (sum*31 + [3]int{n % 256, 7, 9}[i%3]) % 1000003
	}
	for _, target := range []string{"windows", "windows32"} {
		if got, want := run(target), strconv.Itoa(sum)+" 74, kept none"; got != want {
			t.Errorf("%s: want %q, got %q", target, want, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNothingEnded, ir.PlantTakenIsKept = true, true
	got := run("windows")
	ir.PlantNothingEnded, ir.PlantTakenIsKept = false, false
	if got != strconv.Itoa(sum)+" 74, lost" {
		t.Errorf("never ended: want them lost, got %q", got)
	}
}
