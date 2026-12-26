package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PLAIN VALUE STANDS FOR 'some OF IT (ADR 0282): an argument that is of T and no Option(T), where a definition or a host takes Option(T), is 'some of itself; of every kind of
// payload, a pair chosen while running included, whose first part was once read as a tag.
func TestAPlainValueStandsForSomeOfIt(t *testing.T) {
	planted.Beside(t)
	const src = `use io
set Way = 'left ∪ 'by(0..9)
fn f(x ∈ Option(0..9)) (Int) { case x { 'some(k) -> k; 'none -> 10 } }
fn p(x ∈ Option((Int, Int))) (Int) { case x { 'some((a, b)) -> a - b; 'none -> 10 } }
fn t(x ∈ Option(Array(0..9))) (Int) { case x { 'some(a) -> len(a); 'none -> 10 } }
fn s(x ∈ Option(String)) (String) { case x { 'some(a) -> a; 'none -> "none" } }
fn w(x ∈ Option(Way)) (Int) { case x { 'some(d) -> case d { 'left -> 1; 'by(n) -> n }; 'none -> 10 } }
fn u(x ∈ Option(())) (Int) { case x { 'some(_) -> 1; 'none -> 2 } }
fn at(x ∈ Option(0..9), y ∈ 0..20) (Int) where f(x) <= y { y - f(x) }
fn both(g ∈ fn(x ∈ Option(0..9)) (Int)) (Int) { g(4) }
export fn main() {
    var c := 3
    c := 5
    q = if c > 90 { (c, 7) } else { (0, 5) }
    n = f(3) + 10 * f('some(3)) + 100 * f('none) + f(if c > 4 { c } else { 2 })
    io.print_int(n)
    io.print_int(p((7, 2)) + 10 * p(q))
    io.print_int(t(array { 1, 2, 3 }))
    io.print_line(s("abc") ++ s('none))
    io.print_int(w('left) + 10 * w('by(4)) + 100 * w('some('by(2))))
    io.print_int(u(()) + 10 * u('some(())) + 100 * u('none))
    io.print_int(at(3, 5) + both(f) + 10 * both(fn(x) { case x { 'some(k) -> k + 1; 'none -> 10 } }))
}
`
	want := "1038 -45 3 abcnone 241 211 56"
	for _, target := range []string{"go", "js", "windows"} {
		if got, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q %v, want %q", target, got, err, want)
		}
	}
	const nested = "use io\nfn f(x ∈ Option(Option(0..9))) (Int) { case x { 'some(o) -> case o { 'some(k) -> k; 'none -> 20 }; 'none -> 10 } }\nexport fn main() { io.print_int(f(3)) }\n"
	none := strings.Replace(nested, "f(3)", "f('none)", 1) // of both, and the outer one's
	if got, err := runOn(t, none, "go"); err != nil || strings.TrimSpace(got) != "10" {
		t.Errorf("'none at an Option of an Option: %q %v, want 10", got, err)
	}
	refused := func(src, want string) string {
		_, err := buildOnly(t, src, "go")
		if err == nil {
			return "accepted"
		}
		if !strings.Contains(err.Error(), want) {
			return err.Error()
		}
		return ""
	}
	bad := map[string]string{
		nested: "an integer literal is Int, but Option(Option(0..9)) is required here",
		"use io\nfn f(x ∈ Option(0..9)) (Int) { case x { 'some(k) -> k; 'none -> 10 } }\nexport fn main() { io.print_int(f(\"a\")) }\n": "a string literal is String, but Option(0..9) is required here",
		"use io\nfn f(x ∈ Option(0..9)) (Int) { case x { 'some(k) -> k; 'none -> 10 } }\nexport fn main() { io.print_int(f(12)) }\n":    "is declared in 0..9, and a call passes 12",
		"use io\nuse go/net/http\nexport fn main() { ignore(http.NewRequest(\"GET\", \"a\", 3)) }\n":                                    "in argument 3 of `go/net/http`.NewRequest",
	}
	for src, want := range bad {
		if why := refused(src, want); why != "" {
			t.Errorf("%s\n%s; want it refused, %s", src, why, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantPlainNoOption = true
	if _, err := buildOnly(t, src, "go"); err == nil {
		t.Errorf("planted, a plain value is taken still, so this test cannot see it put")
	}
	eval.PlantPlainNoOption = false
	eval.PlantPlainInAnyOption = true
	defer func() { eval.PlantPlainInAnyOption = false }()
	if got, err := runOn(t, none, "go"); err != nil || strings.TrimSpace(got) != "20" {
		t.Errorf("planted, 'none at an Option of an Option is read as %q %v, want 20, the inner one's", got, err)
	}
}

// A PAIR IS NO OPTION, whichever way it was come by: chosen by an `if`, or a host's two answers. Its first number was read as the tag, and the program printed the second.
func TestAPairIsNoOption(t *testing.T) {
	planted.Beside(t)
	const f = "fn f(x ∈ Option(Int)) (Int) { case x { 'some(k) -> k; 'none -> -10 } }\n"
	cases := []string{
		"use io\nuse go/os\n" + f + "export fn main() {\n    n = len(os.Args())\n    m = if n > 90 { (n, 7) } else { (n - 1, 5) }\n    io.print_int(f(m))\n}\n",
		"use io\nuse go/unicode/utf8\n" + f + "export fn main() { io.print_int(f(utf8.DecodeRuneInString(\"abc\"))) }\n",
	}
	for _, src := range cases {
		if _, err := buildOnly(t, src, "go"); err == nil || !strings.Contains(err.Error(), "f's x is (Int, Int), but Option(Int) is required here") {
			t.Errorf("%s\n%v; want the pair refused", src, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for k, plant := range []*bool{&eval.PlantJoinedPairOfNothing, &eval.PlantHostPairOfNothing} {
		*plant = true
		_, err := buildOnly(t, cases[k], "go")
		*plant = false
		if err != nil {
			t.Errorf("planted: %v, want the pair taken", err)
		}
	}
}

// A TEXT OF OURS AND THE HOST'S ARE COMPARED (ADR 0283), over the set both lie in: a String and a Go string, in an Option and in a pair (a page's: cmd/gen).
func TestATextOfOursAndTheHostsAreCompared(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use go
use go/strings
fn has(o ∈ Option(go.bytestring), t ∈ String) (Bool) { case o { 'some(s) -> s == t; 'none -> false } }
fn say(b ∈ Bool) () { ignore(io.print_line(if b { "yes" } else { "no" })) }
export fn main() {
    a = strings.Fields("one two")
    if len(a) < 2 { abandon("no") } else { () }
    say(a[0] == "one")
    say("two" == a[0])
    say(has(a[1], "two"))
    say((a[0], 3) == ("one", 3))
    say(a[1] != strings.ToLower("TWO"))
    k = a[0]
    say(k == k)
}
`
	if got, err := runOn(t, src, "go"); err != nil || strings.Join(strings.Fields(got), " ") != "yes no yes yes no yes" {
		t.Errorf("%q %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantSelfCompared, ir.PlantDiagonalFactByName = true, true // the fact it leaves is dropped by the value since
	defer func() { eval.PlantSelfCompared, ir.PlantDiagonalFactByName = false, false }()
	if _, err := buildOnly(t, src, "go"); err == nil {
		t.Errorf("planted, a text beside itself is no fault of the verifier's")
	}
}
