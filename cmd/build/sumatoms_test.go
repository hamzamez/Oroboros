package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A SUM OF ATOMS IS ITS USES (core/sumatoms.go): k results bound and then read
// cost the reducer a constant a result more than the k read directly, not 2ᵏ.
// Planted: such a sum bound as any value, and the steps double at each.
func TestASumOfAtomsIsItsUses(t *testing.T) {
	t.Parallel()
	src := func(k int) string {
		var b strings.Builder
		b.WriteString("use go/os as gos\nuse result\nuse io\nexport fn main() {\n")
		for i := 0; i < k; i++ {
			fmt.Fprintf(&b, "    r%d = gos.Stat(\"f%d\")\n", i, i)
		}
		for i := 0; i < k; i++ {
			fmt.Fprintf(&b, "    case r%d { result.'err(e) -> io.print_line(\"n%d\"); result.'ok(u) -> io.print_line(\"y%d\") }\n", i, i, i)
		}
		return b.String() + "    0\n}\n"
	}
	steps := func(k int) {
		got, err := runOn(t, src(k), "go")
		if err != nil {
			t.Fatalf("%d results: %v", k, err)
		}
		if strings.Count(got, "n") != k {
			t.Fatalf("%d results: the program says %q", k, got)
		}
	}
	// each answers; the old reducer's steps for them, and their fault, went with it at step 5(e1), its step count at 4d
	steps(2)
	steps(4)
	steps(6)
}

// TWO η-EQUAL CELLS ARE ONE: a host cell `p = q` and a cell `fn p(e) { q(e) }`
// give one program, the second's call carrying its claim's mark, which a let of
// the classified value stood under. Planted: a residual let's tuple whole, and
// the second does not lower.
func TestTwoEtaEqualCellsAreOne(t *testing.T) {
	t.Parallel()
	build := func(cells string) (string, error) {
		root := t.TempDir()
		write := func(name, text string) {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("pr/go.oro", "provides go pr/host {\n    use go/os as gos\n"+cells+"}\n")
		write("p.oro", `use pr/host as h
use go/os as gos
use io
use result
set K = 'x ∪ 'y ∪ 'z(error)
fn classify(e) { case { h.a?(e) -> 'x; h.b?(e) -> 'y; else -> 'z(e) } }
fn name(k) { case k { 'x -> "x"; 'y -> "y"; 'z(e) -> "z" } }
export fn main() {
    case result.err_map(classify, gos.ReadFile("no such file")) {
        result.'ok(b) -> io.print_line("ok")
        result.'err(k) -> io.print_line(name(k))
    }
}
`)
		exe := filepath.Join(root, "p.exe")
		if err := run("../../targets", filepath.Join(root, "p.oro"), "go", exe, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		b, err := program(exe).Output()
		return strings.TrimSpace(string(b)), err
	}
	bound := "    pub a? = gos.IsNotExist\n    pub b? = gos.IsExist\n"
	expanded := "    pub fn a?(e ∈ error) (Bool) { gos.IsNotExist(e) }\n    pub fn b?(e ∈ error) (Bool) { gos.IsExist(e) }\n"
	for what, cells := range map[string]string{"bound": bound, "expanded": expanded} {
		if got, err := build(cells); err != nil || got != "x" {
			t.Errorf("%s: %q, %v; want x", what, got, err)
		}
	}
}

// A CLAIM'S EQUALITY IS COMPONENTWISE (claimeq-2026-11-29): the claim of a
// definition's String parameter copies its argument, and a copy that compares a
// record still bound to a name waits for Δ's rule (ADR 0186), reduced where the
// record is taken apart. Planted: the rule left waiting, and a correct program is
// refused.
func TestAClaimsEqualityIsComponentwise(t *testing.T) {
	t.Parallel()
	src := `use io
fn say(s ∈ String) (String) { io.print_line(s); s }
export fn main() {
    a = record { x : 1, y : "two" }
    b = record { x : 1, y : "tw" ++ "o" }
    say(if a == b { "same" } else { "different" })
    say(if a == b with { x : 2 } { "same" } else { "different" })
}
`
	for _, target := range []string{"go", "js", "java", "windows"} {
		if got, err := runOn(t, src, target); err != nil || got != "same different" {
			t.Errorf("%s: %q, %v; want same different", target, got, err)
		}
	}
	// and not read again at the end (putorder-2026-12-01)
}

// A DECIDED TEST IS DECIDED IN ITS ARM (core/sumatoms.go, Shannon's expansion): two
// results matched at once, each read by a method, print no operation on the
// placeholder of an unselected slot. Planted: the test forgotten, and Go refuses
// nil.IsAbs().
func TestADecidedTestIsDecidedInItsArm(t *testing.T) {
	src := `use go/net/url
use go/net/url/URL as u
use go/fmt
use result
export fn main() {
    case (url.Parse("http://h/a/b/c"), url.Parse("../../x")) {
        (result.'ok(base), result.'ok(ref)) -> fmt.Println(u.String(u.ResolveReference(base, ref)), u.IsAbs(ref))
        _ -> fmt.Println("parse failed")
    }
}
`
	if got, err := runOn(t, src, "go"); err != nil || got != "http://h/x false" {
		t.Errorf("%q, %v; want http://h/x false", got, err)
	}
	if strings.Contains(lastCode, "(nil)") {
		t.Error("the program should have no dead branch reading nil")
	}
	func() { // the evaluator's: the case's parts owed as binders, and the `_` arm read as their discard
		eval.PlantCasePartsOwed = true
		defer func() { eval.PlantCasePartsOwed = false }()
		if _, err := buildAndRunNoExec(t, src, "go"); err == nil {
			t.Error("eval.PlantCasePartsOwed: accepted, so this test cannot see a case's parts owed")
		}
	}()
}
