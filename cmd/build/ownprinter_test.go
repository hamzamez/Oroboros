package build

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// ownTarget is a target nobody's compiler knows: its numbers, two operations of its own, and the program that writes its code.
const ownTarget = `printer "../paper.oro"
artifact "code.txt"
set Int = host "number"
set Bool = host "truth"
repr -2^31..2^31-1 word
fn plus(a ∈ Int, b ∈ Int) (Int) pure { host expr "${a} + ${b}" }
fn less(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} < ${b}" }
fn atleast(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} >= ${b}" }
fn atmost(a ∈ Int, b ∈ Int) (Bool) pure { host expr "${a} <= ${b}" }
realize ` + "`<=`" + ` = atmost
realize ` + "`+`" + ` = plus
realize ` + "`<`" + ` = less
realize ` + "`>=`" + ` = atleast
module paper/pen { pub fn turned(a ∈ -1000..1000, by ∈ -1000..1000) (r ∈ -1000..1000) pure { host expr "turn(${by}, ${a}%)" }
    pub set Ink = host "struct ink"
    pub fn ink() (Ink) pure { host expr "ink" }
    pub fn shade(i ∈ Ink) (0..9) pure { host expr "${i}.shade" } }
`

const ownPrinter = `use result
// marks counts the text's lines in a table of its own
fn marks(s ∈ String) (Int) {
    b = utf8_encode(s)
    var n := array { 0 : _ ∈ 0..0 }
    loop i = 0 invariant 0 <= i { i >= len(b) -> (); else -> { if b[i] == 10 { n[0] := i } else { () }; again(i + 1) } }
    n[0]
}
pub fn print(ir ∈ String) (result.Result(String, String)) {
    if marks(ir) < 10 { result.'err("it is too short") } else { result.'ok("on paper\n" ++ ir) }
}
`

const ownProgram = `use paper/pen
fn twice(x ∈ 0..100) (0..300) { loop i = 0, s = x invariant 0 <= s && s <= x + i && i <= 200 { i >= 200 -> s; else -> again(i + 1, s + 1) } }
export fn dot(x ∈ 0..100, y ∈ 0..100) (Int) { pen.turned(twice(x), y) + twice(y) }
`

// A TARGET NAMES ITS OWN PRINTER (ADR 0315): a program in the language, which is given the IR's text and the spelling of each operation called, answers the code or why there is none, and is a function.
func TestATargetsOwnPrinter(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	t.Setenv("ORO_NOCACHE", "")
	put := func(name, src string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("paper/paper.oro", ownTarget)
	put("paper.oro", ownPrinter)
	put("p.oro", ownProgram)
	asked := filepath.Join(dir, "p.ir")
	written := func(target string) (string, error) {
		out := filepath.Join(dir, "p.out")
		err := gen.Run(gen.Options{Printed: Printed, Targets: "../../targets", Path: "../../lib", Src: filepath.Join(dir, "p.oro"), Target: target, Out: out, Name: "p", Package: "p", IR: asked})
		if err != nil {
			return "", err
		}
		b, err := os.ReadFile(out)
		return string(b), err
	}
	refused := func(what, target, why string) {
		t.Helper()
		if _, err := written(target); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: %v, and it should say %q", what, err, why)
		}
	}

	was := eval.CloseFrom
	eval.CloseFrom = 1 // the program's bodies apart, each a function of the text
	code, err := written("paper")
	eval.CloseFrom = was
	if err != nil {
		t.Fatal(err)
	}
	given, err := os.ReadFile(asked)
	if err != nil || code != "on paper\n"+string(given) {
		t.Errorf("the code is not what the printer made of the text -ir writes: %v\n%s", err, code)
	}
	for _, want := range []string{"(func p-dot", "(func p-twice", "(hosts\n  (paper/pen.turned \"turn(%1, %0%)\")", "(add "} {
		if !strings.Contains(code, want) {
			t.Errorf("the printer was not given %q:\n%s", want, code)
		}
	}

	// one changed is compiled again, and one given back is the one kept
	put("paper.oro", strings.Replace(ownPrinter, "on paper", "on better paper", 1))
	if code, err = written("paper"); err != nil || !strings.HasPrefix(code, "on better paper\n") {
		t.Errorf("a printer that was changed: %v, %.40q", err, code)
	}

	// WHAT LIES BESIDE IT AND IS NONE OF ITS OWN leaves it as it is, and a module it uses, one that this uses, and one that hides the library's do not
	key := func() string {
		t.Helper()
		k, ok := printerKey(filepath.Join(dir, "paper.oro"), "../../targets", "../../lib")
		if !ok {
			t.Fatal("a printer has no key")
		}
		return k
	}
	moved := func(what, file, src string, want bool) {
		t.Helper()
		k := key()
		put(file, src)
		if got := key() != k; got != want {
			t.Errorf("%s: its key changed is %v, want %v", what, got, want)
		}
	}
	moved("a program beside it", "beside.oro", "export fn f() (Int) { 1 }\n", false)
	moved("the module sort, which the library has", "sort.oro", "pub fn f() (Int) { 1 }\n", true)
	moved("what gives a target something", "given/go.oro", "provides go given { }\n", true)
	moved("it uses a module", "paper.oro", "use inks/dark\n"+ownPrinter, true)
	moved("that module", "inks/dark.oro", "use pens\npub fn f() (Int) { 1 }\n", true)
	moved("what that uses", "pens.oro", "pub fn f() (Int) { 1 }\n", true)
	for _, f := range []string{"sort.oro", "given/go.oro", "inks/dark.oro", "pens.oro"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	put("paper.oro", strings.Replace(ownPrinter, "on paper", "on better paper", 1))

	// a set of the target's own is spelled behind its operations, and in a program that has none there is nothing
	if strings.Contains(string(given), "(types") {
		t.Errorf("a program of numbers is given types:\n%s", given)
	}
	put("p.oro", "use paper/pen\nexport fn f() (0..9) { pen.shade(pen.ink()) }\n")
	if code, err = written("paper"); err != nil || !strings.Contains(code, "\n(types\n  (paper/pen.Ink \"struct ink\"))\n") {
		t.Errorf("a set of the target's own is not spelled: %v\n%s", err, code)
	}
	put("p.oro", ownProgram)

	// a target over this one has its printer, and one over a target of the compiler's own has its own
	put("card/card.oro", "glue paper\n")
	if code, err = written("card"); err != nil || !strings.HasPrefix(code, "on better paper\n") {
		t.Errorf("a target over it: %v, %.40q", err, code)
	}
	put("web/web.oro", "glue js\nprinter \"../paper.oro\"\n")
	put("q.oro", "export fn sum(x ∈ 0..100, y ∈ 0..100) (Int) { x + y }\n")
	out := filepath.Join(dir, "q.out")
	if err := gen.Run(gen.Options{Printed: Printed, Targets: "../../targets", Path: "../../lib", Src: filepath.Join(dir, "q.oro"), Target: "web", Out: out, Package: "p"}); err != nil {
		t.Errorf("a printer over the JavaScript target: %v", err)
	} else if b, _ := os.ReadFile(out); !strings.HasPrefix(string(b), "on better paper\n") {
		t.Errorf("a printer over the JavaScript target is not asked: %.60q", b)
	}

	// its artifact is what it wrote, and nothing here runs it
	put("m.oro", "export fn main() () { () }\n")
	made := filepath.Join(dir, "m.txt")
	o := Options{Targets: "../../targets", Path: "../../lib", Src: filepath.Join(dir, "m.oro"), Target: "paper", Out: made, Notes: io.Discard}
	if err := Run(o); err != nil {
		t.Errorf("a build: %v", err)
	} else if b, _ := os.ReadFile(made); !strings.HasPrefix(string(b), "on better paper\n") {
		t.Errorf("the artifact is not what the printer wrote: %.60q", b)
	}
	o.ToRun = true
	if err := Run(o); err == nil || !strings.Contains(err.Error(), "nothing here runs what it writes") {
		t.Errorf("a run: %v", err)
	}

	// what it refuses, and what is refused of it
	put("paper.oro", strings.Replace(ownPrinter, "< 10", "> 10", 1))
	refused("a program the printer has no code for", "paper", `target "paper" has no code for this program: it is too short`)
	const wrong = "    if marks(ir) < 10 { abandon(\"no such \" ++ \"ink\") }\n"
	stops := strings.Replace(strings.Replace(ownPrinter, "    if marks", strings.Replace(wrong, "< 10", "> 10", 1)+"    if marks", 1), "{\n\n", "{\n", 1)
	put("paper.oro", stops)
	if _, err := written("paper"); err == nil || !strings.HasSuffix(err.Error(), "it stopped: no such ink") {
		t.Errorf("a printer that stops says %v", err)
	}
	put("paper.oro", strings.Replace(ownPrinter, "use result\n", "use result\nuse io\n", 1)+"\n")
	put("paper.oro", strings.Replace(strings.Replace(ownPrinter, "use result\n", "use result\nuse io\n", 1), "    b = utf8_encode(s)\n", "    b = utf8_encode(s)\n    io.print_line(\"x\")\n", 1))
	refused("a printer that is no function", "paper", "at its pure arrow f, runs an effect")
	put("both/both.oro", "backend js\nprinter \"../paper.oro\"\n")
	refused("two that write the code", "both", "backend is declared as js and as printer")
	put("none/none.oro", "printer \"../nobody.oro\"\n")
	refused("a printer that is not there", "none", "there is no program of the language at")
	put("in/in.oro", "printer \"paper.oro\"\n")
	put("in/paper.oro", ownPrinter)
	refused("a printer among the declarations", "in", "stands beside the folder")

	if !planted.Due(t) {
		return
	}
	put("paper.oro", stops)
	PlantPrintersStackShown = true
	_, err = written("paper")
	PlantPrintersStackShown = false
	if err == nil || !strings.Contains(err.Error(), "goroutine") {
		t.Errorf("with the host's words shown, a printer that stops says %v, so this test cannot see them", err)
	}
	PlantPrinterReadsAlone = true
	put("paper.oro", "use inks/dark\n"+ownPrinter)
	moved("with no other file read, a module it uses", "inks/dark.oro", "pub fn f() (Int) { 1 }\n", false)
	PlantPrinterReadsAlone = false
	PlantPrinterKeptByName = true
	defer func() { PlantPrinterKeptByName = false }()
	put("paper.oro", ownPrinter)
	if _, err := written("paper"); err != nil {
		t.Fatal(err)
	}
	put("paper.oro", strings.Replace(ownPrinter, "on paper", "on better paper", 1))
	if code, err := written("paper"); err != nil || strings.HasPrefix(code, "on better paper\n") {
		t.Errorf("a printer kept by its name alone: %v, %.40q, so this test cannot see it", err, code)
	}
}
