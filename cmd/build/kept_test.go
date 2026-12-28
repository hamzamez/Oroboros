package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/planted"
)

// pageHost is a page's host for Node: a document of five elements, Node's own
// EventTarget and Event, the module loaded, then the events.
const pageHost = `class El extends EventTarget { textContent = "?"; click() { this.dispatchEvent(new Event("click")); } }
const els = {};
for (const n of ["count", "up", "down", "a", "b"]) els[n] = new El();
globalThis.document = { getElementById: (n) => els[n] ?? null };
await import("./page.mjs");
for (const n of process.argv[2].split(" ")) if (n) els[n].click();
console.log(els.count.textContent);
`

// onPage builds a program for the browser and is what #count shows after the clicks.
func onPage(t *testing.T, src, clicks string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "page.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", p, "browser", filepath.Join(dir, "page.mjs"), "../../lib", false, false, ""); err != nil {
		return "", err
	}
	h := filepath.Join(dir, "host.mjs")
	if err := os.WriteFile(h, []byte(pageHost), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := program("node", h, clicks).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("node: %v\n%s", err, b)
	}
	return strings.TrimSpace(string(b)), nil
}

const keptHead = `use browser
use browser/document
use browser/Node
use browser/EventTarget

fn up(n ∈ 0..1000 inout) () { x = n; if x < 1000 { n := x + 1 } else { () } }
fn down(n ∈ 0..1000 inout) () { x = n; if x > 0 { n := x - 1 } else { () } }
fn show(n ∈ 0..1000) () {
    case document.getElementById("count") {
        'none -> ()
        'some(e) -> Node.set_textContent(e, decimal(n))
    }
}
`

// A FUNCTION THE HOST KEEPS (ADR 0193; core/kept.go): it runs at the events, after the
// call that took it and after main, and its state is a cell of main's block, one for the
// run, shared by every kept λ that names it. A cell of a scope that runs more than once,
// a cell lent, and a buffer are refused; what else it captures is its value at the call,
// a loop's variable included; and a definition that hands its λ on hands it to the host.
//
// The faults: a kept λ read as one called during the call; any scope's cell, a lent one
// or a buffer captured; a definition's block taken for main's; the handing on unread; the
// loop's variable captured and not its value.
func TestAKeptFunctionsStateIsTheEntryPoints(t *testing.T) {
	counter := keptHead + `
export fn main() {
    var n := 0
    case document.getElementById("up") {
        'none -> ()
        'some(b) -> EventTarget.addEventListener(b, "click", fn(e) { up(n); show(n) })
    }
    case document.getElementById("down") {
        'none -> ()
        'some(b) -> EventTarget.addEventListener(b, "click", fn(e) { down(n); show(n) })
    }
    show(n)
}
`
	handed := keptHead + `
fn on(id ∈ String, f ∈ fn(e ∈ browser.Event) ()) () {
    case document.getElementById(id) {
        'none -> ()
        'some(b) -> EventTarget.addEventListener(b, "click", f)
    }
}
export fn main() {
    var n := 5
    on("up", fn(e) { up(n); show(n) })
    on("down", fn(e) { down(n); show(n) })
}
`
	loop := keptHead + `
export fn main() {
    loop i = 1 {
        i <= 2 -> {
            case document.getElementById(if i == 1 { "a" } else { "b" }) {
                'none -> ()
                'some(b) -> EventTarget.addEventListener(b, "click", fn(e) { show(i) })
            }
            again(i + 1)
        }
        else -> ()
    }
}
`
	inner := keptHead + `
export fn main() {
    case document.getElementById("up") {
        'none -> ()
        'some(b) -> {
            var n := 7
            EventTarget.addEventListener(b, "click", fn(e) { up(n); show(n) })
        }
    }
}
`
	// what is stored in it is 4 and 5, so it is in 0..1000 though nothing states a set of it
	kept := keptHead + `
export fn main() {
    var n := 4
    case document.getElementById("up") {
        'none -> ()
        'some(b) -> EventTarget.addEventListener(b, "click", fn(e) { n := 5; show(n) })
    }
}
`
	for what, c := range map[string][3]string{
		"two over one":             {counter, "up up up down", "2"},
		"none clicked":             {counter, "", "0"},
		"handed on":                {handed, "up up down", "6"},
		"a loop's variable, first": {loop, "a", "1"},
		"a loop's variable, last":  {loop, "b", "2"},
		"in an arm":                {inner, "up up", "9"},
		"its set is its stores'":   {kept, "up", "5"},
	} {
		if got, err := onPage(t, c[0], c[1]); err != nil || got != c[2] {
			t.Errorf("%s: %q, %v; want %s", what, got, err, c[2])
		}
	}
	on := func(body string) string {
		return `    case document.getElementById("up") {
        'none -> ()
        'some(b) -> EventTarget.addEventListener(b, "click", fn(e) { ` + body + ` })
    }
`
	}
	refused := map[string][2]string{
		"a loop's cell": {keptHead + "export fn main() {\n  loop i = 0 {\n    i < 2 -> again(i + 1)\n    else -> {\n      var n := 0\n" + on("up(n); show(n)") +
			"    }\n  }\n}\n", "of a scope that runs more than once"},
		"a buffer": {keptHead + "export fn main() {\n  var t := array { 1, 2 }\n" + on("show(t[0])") + "  t[0] := 5\n}\n",
			"a `var`, which holds a table: what such a function reads and writes later is a number"},
		"a lent buffer": {keptHead + "fn make(t ∈ Array(0..9) inout) () where len(t) > 0 {\n" + on("show(t[0])") +
			"  t[0] := 5\n}\nexport fn main() {\n  var t := array { 1, 2 }\n  make(t)\n}\n",
			"a `var`, which holds a table: what such a function reads and writes later is a number"},
		"another kept function's": {keptHead + "export fn main() {\n" + on("\nvar n := 0\n"+on("up(n); show(n)")) + "}\n", "of a scope that runs more than once"},
		"no stated set":           {keptHead + "export fn main() {\n  var n := 4\n" + on("n := n + 1; show(n)") + "}\n", "the value given `n` is not proven to be in|the claim `main~slot1`"},
	}
	for what, c := range refused {
		if _, err := onPage(t, c[0], ""); !says(err, c[1]) {
			t.Errorf("%s: want it refused (%s), got %v", what, c[1], err)
		}
	}
	// THE EVALUATOR'S GAINS (ADR 0205): a definition's cell is staged at each call, each its own slot; a cell the entry point
	// lends a definition is main's own, one for the whole run
	for what, src := range map[string]string{
		"a definition's cell": keptHead + "fn make() () {\n  var n := 0\n" + on("up(n); show(n)") + "}\nexport fn main() { make(); make() }\n",
		"a lent cell":         keptHead + "fn make(n ∈ 0..1000 inout) () {\n" + on("up(n); show(n)") + "}\nexport fn main() {\n var n := 0\n make(n)\n}\n",
	} {
		if _, err := onPage(t, src, ""); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for what, c := range map[string]struct {
		plant     *bool
		src, want string
		clicks    string
	}{
		"the variable captured": {&js.PlantKeptCapturesVariable, loop, "1", "a"},
	} {
		*c.plant = true
		got, err := onPage(t, c.src, c.clicks)
		*c.plant = false
		t.Logf("%s: %q, %v", what, got, err)
		if err == nil && got == c.want {
			t.Errorf("%s: want another answer, the fault seen", what)
		}
	}
}

// THE COUNTER IN A BROWSER (examples/page/counter.oro): built, its page's module put
// inline, since Chrome loads no module from a file, its buttons clicked in the page, and
// the document Chrome then has. Where Chrome is not installed, Node's page is the test
// (TestAKeptFunctionsStateIsTheEntryPoints).
func TestTheCounterInABrowser(t *testing.T) {
	t.Parallel()
	chrome := filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(chrome); err != nil {
		t.Skip("Chrome is not installed")
	}
	dir := t.TempDir()
	mod := filepath.Join(dir, "counter.mjs")
	if err := run("../../targets", "../../examples/page/counter.oro", "browser", mod, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	code, err := os.ReadFile(mod)
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("../../examples/page/counter.html")
	if err != nil {
		t.Fatal(err)
	}
	const src = `<script type="module" src="counter.mjs"></script>`
	if !strings.Contains(string(page), src) {
		t.Fatal("the page does not load counter.mjs")
	}
	for clicks, want := range map[string]string{"": "0", `"up", "up", "up", "down"`: "2", `"down", "up"`: "1"} {
		p := filepath.Join(dir, fmt.Sprintf("p%d.html", len(clicks)))
		inline := "<script type=module>\n" + string(code) + "\nfor (const b of [" + clicks + "]) document.getElementById(b).click();\n</script>"
		if err := os.WriteFile(p, []byte(strings.Replace(string(page), src, inline, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		b := chromeOf(t, chrome, dir, "file:///"+filepath.ToSlash(p))
		m := regexp.MustCompile(`<span id="count">([^<]*)</span>`).FindStringSubmatch(b)
		if m == nil || m[1] != want {
			t.Errorf("clicked %s: %s; want %s", clicks, m, want)
		}
	}
	time.Sleep(500 * time.Millisecond) // Chrome's children let the profile go
}

// A HOST STATEMENT DECLARED `()` HAS THE UNIT AS ITS VALUE: the host's function returns
// nothing, and the convention that a statement's value is its first argument is for one
// that returns it. In an arm's tail it is the arm's value. The fault: the value the
// argument, and an Element flows where nothing does.
func TestAHostStatementsUnit(t *testing.T) {
	t.Parallel()
	src := keptHead + `
export fn main() {
    case document.getElementById("count") {
        'none -> ()
        'some(e) -> Node.set_textContent(e, "x")
    }
}
`
	if got, err := onPage(t, src, ""); err != nil || got != "x" {
		t.Errorf("%q, %v; want x", got, err)
	}
}

// AN AXIOM'S NAMES ARE ITS MODULE'S, and `kept` is a callback parameter's, on a host
// whose closure lives as long as something holds it. The fault: an axiom's bare names
// left as written, an edge to a set nothing has, and the subset is refused where the set
// is wanted.
func TestAnAxiomsNamesAreItsModules(t *testing.T) {
	load := func(target, decl string) error {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, target, "q.oro"), []byte(decl), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := emit.LoadTargetLayers(target, []string{dir, "../../targets"})
		return err
	}
	tg := func() *emit.Target {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "js"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "js", "q.oro"), []byte("module q {\n    set A = host \"A\"\n    set B = host \"B\"\n    axiom B ⊆ A\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		tg, err := emit.LoadTargetLayers("js", []string{dir, "../../targets"})
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	if !tg().Subsumes("q.B", "q.A") || tg().Subsumes("q.A", "q.B") {
		t.Error("axiom B ⊆ A in module q: want q.B ⊆ q.A, and not the other way")
	}
	emit.PlantEdgesBare = true
	if tg().Subsumes("q.B", "q.A") {
		t.Error("the names left bare: q.B is in q.A still")
	}
	emit.PlantEdgesBare = false
	const q = "module q {\n    set A = host \"A\"\n    set F = fn(x ∈ 0..9) ()\n"
	for what, c := range map[string][3]string{
		"a set declared nowhere": {"js", "module q {\n    set B = host \"B\"\n    axiom B ⊆ C\n}\n", "no set C is declared"},
		"kept on the plain JVM":  {"java", q + "    fn f(g ∈ F) () { host stmt \"f(${g})\" }\n}\n", "which is not built on target java"},
	} {
		if err := load(c[0], c[1]); err == nil || !strings.Contains(err.Error(), c[2]) {
			t.Errorf("%s: want it refused (%s), got %v", what, c[2], err)
		}
	}
	wide := strings.Replace(keptHead, "0..1000", "0..2^60", -1)
	src := wide + "export fn main() {\n    var n := 0\n    case document.getElementById(\"up\") {\n        'none -> ()\n" +
		"        'some(e) -> EventTarget.addEventListener(e, \"click\", fn(v) { up(n) })\n    }\n}\n"
	if _, err := onPage(t, src, ""); err == nil || !strings.Contains(err.Error(), "a kept function's state is") {
		t.Errorf("a state past the word: want it refused, got %v", err)
	}
}
