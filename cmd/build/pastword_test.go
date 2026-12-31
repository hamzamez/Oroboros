package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A DOUBLE OF AN INTEGER ON JAVASCRIPT (emit/pastword.go). js.fint was declared
// over −2⁵³..2⁵³, a point past JavaScript's word at each end, so its argument was
// the rung above, a BigInt, and the rounding divided it: 1 ÷ 1 == 1 was false, and
// an integer added to a double threw. Every form of a conversion answers as Go
// does, printed through `io`, whose ℤ is what made the rung the program's: the
// differential prints through console.log, and its case on doubles passed. THE
// RULE: a declaration's integer set past every word of its target is refused; a
// set inside the word is taken. THE FAULT declares one again.
func TestADoubleOfAnIntegerOnJavaScript(t *testing.T) {
	prog := func(x, y string) string {
		return "use io\nexport fn main() {\n    loop k = 0, s = 0 {\n        k < 5 -> {\n            a = k + 1\n            x = " + x +
			"\n            y = " + y + "\n            again(k + 1, if y == 1 { s + 1 } else { s })\n        }\n        else -> io.print_int(s)\n    }\n}\n"
	}
	for _, c := range []struct{ name, x, y, want string }{
		{"a quotient of an integer", "round(F64, a)", "round(F64, a ÷ x)", "5"},
		{"a quotient by one", "round(F64, a)", "round(F64, x ÷ a)", "5"},
		{"a sum", "round(F64, 1 - a)", "round(F64, x + a)", "5"},
		{"a product", "round(F64, a)", "round(F64, round(F64, a * x) ÷ round(F64, x * x))", "5"},
		{"an integer beside a fraction", "round(F64, a * 0.5)", "round(F64, round(F64, a ÷ x) ÷ 2)", "5"},
		{"one that is not 1", "round(F64, a)", "round(F64, a ÷ round(F64, x + 1))", "0"},
	} {
		for _, target := range []string{"js", "go", "java", "windows", "windows32"} {
			if out, err := runOn(t, prog(c.x, c.y), target); err != nil || out != c.want {
				t.Errorf("%s: %s: %q, %v; want %s", target, c.name, out, err, c.want)
			}
		}
	}

	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "js"), 0o755); err != nil {
		t.Fatal(err)
	}
	decl := func(set string) string {
		return "module js/odd {\n    pub fn half(n ∈ " + set + ") (Word) pure { host expr \"Math.floor(${n} / 2)\" }\n}\n"
	}
	const src = "use io\nuse js/odd\nexport fn main() {\n    loop k = 0, s = 0 {\n" +
		"        k < 4 -> again(k + 1, s + odd.half(k) % 10)\n        else -> io.print_int(s)\n    }\n}\n"
	out := t.TempDir()
	p, art := filepath.Join(out, "p.oro"), filepath.Join(out, "p.mjs")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	layers := dir + string(os.PathListSeparator) + "../../targets"
	build := func(set string) (string, error) {
		if err := os.WriteFile(filepath.Join(dir, "js", "odd.oro"), []byte(decl(set)), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run(layers, p, "js", art, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		b, err := program("node", art).CombinedOutput()
		return strings.TrimSpace(string(b)), err
	}
	if got, err := build("-(2^53-1)..2^53-1"); err != nil || got != "2" {
		t.Errorf("a declaration over the word: %q, %v; want 2", got, err)
	}
	for _, set := range []string{"-2^53..2^53", "-1..2^53", "0..2^70"} {
		if _, err := build(set); err == nil || !strings.Contains(err.Error(), "past every word of target js") {
			t.Errorf("a declaration over %s: want it refused, got %v", set, err)
		}
	}
	emit.PlantPastWordAccepted = true
	if got, err := build("-2^53..2^53"); err == nil && got == "2" {
		t.Errorf("with the set accepted the host should be handed a BigInt, the fault seen: %q, %v", got, err)
	}
	emit.PlantPastWordAccepted = false
}

// A HOST'S INTEGER HAS TWO ENDS (emit/pastword.go): a function of Go's said to answer a `Nat` was taken for a big integer, and Go's compiler was who refused what was made.
func TestAHostsIntegerHasTwoEnds(t *testing.T) {
	planted.Beside(t)
	build := func(header string) (string, error) {
		return besideAs(t, "main.oro", map[string]string{
			"main.oro":   "use io\nuse reg\nexport fn main() { io.print_int(reg.more(3) + 1) }\n",
			"reg/go.oro": "provides go reg {\n    pub fn more" + header + " pure { host expr \"${x} + 1\" }\n}\n",
		})
	}
	if got, err := build("(x ∈ 0..9) (r ∈ 0..2^63-1)"); err != nil || strings.TrimSpace(got) != "5" {
		t.Errorf("a count of Go's: %q, %v; want 5", got, err)
	}
	for _, header := range []string{"(x ∈ 0..9) (r ∈ Nat)", "(x ∈ Nat) (r ∈ 0..2^63-1)", "(x ∈ 0..9) (r ∈ ..9)"} {
		if _, err := build(header); err == nil || !strings.Contains(err.Error(), "which has no end on one side, and a host's integer is held in a word of target go") {
			t.Errorf("more%s: want it refused, got %v", header, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantOpenEndAccepted = true
	if got, err := build("(x ∈ 0..9) (r ∈ Nat)"); err == nil {
		t.Errorf("PlantOpenEndAccepted: Go refuses an int where a big integer is taken, and here it prints %q", got)
	}
	emit.PlantOpenEndAccepted = false
}
