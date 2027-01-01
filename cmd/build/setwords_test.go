package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// THE WORDS A SET IS HELD IN ARE THE READER'S, (int 0 255) for `0..255` and (option S) for `Option(S)`, and a module's function of one of those names is another
// thing: a set of that module, named by another, was held in the function (the class-file printer, whose module has `fn int(…)`).
func TestASetsWordsAreTheLanguages(t *testing.T) {
	planted.Beside(t)
	with := func(name string) string {
		lib := t.TempDir()
		if err := os.WriteFile(filepath.Join(lib, "m3.oro"), []byte(`pub set B = 0..255
pub set T = Array(0..9)
pub set M = Map(Int, 0..9)
pub set P = 0..9 × 0..9
pub set O = Option(0..9)
pub set R = record { a ∈ String, b ∈ Bool, c ∈ F64 }
pub set V(S) = Option(S)
pub fn `+name+`(x ∈ 0..9) (0..9) { x }
`), 0o644); err != nil {
			t.Fatal(err)
		}
		p, exe := filepath.Join(lib, "p.oro"), filepath.Join(lib, "p.exe")
		if err := os.WriteFile(p, []byte(`use m3
use io
fn f(x ∈ m3.B, t ∈ m3.T, m ∈ m3.M, p ∈ m3.P, o ∈ m3.O, r ∈ m3.R, v ∈ m3.V(0..9)) (m3.B) { x }
export fn main() () { io.print_int(f(m3.`+name+`(3), array { 1 }, map { 1 : 2 }, (1, 2), 'none, record { a : "a", b : true, c : 1.5 }, 'none)) }
`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", p, "go", exe, lib+string(filepath.ListSeparator)+"../../lib", false, false, ""); err != nil {
			return "refused: " + err.Error()
		}
		out, err := exec.Command(exe).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	for _, name := range []string{"int", "option", "string", "bool", "any", "f64", "other"} {
		if got := with(name); got != "3" {
			t.Errorf("a function %s beside the sets: %s", name, got)
		}
	}
	// and a law that calls such a function calls its module's, whatever the importer's own is
	lib := t.TempDir()
	if err := os.WriteFile(filepath.Join(lib, "m5.oro"), []byte("pub fn int(x ∈ 0..9) (Bool) { x < 5 }\npub set Q = set { x ∈ 0..9 : int(x) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for x, want := range map[string]string{"3": "", "7": "f requires m5.int(x), which is false, with x = 7"} {
		p := filepath.Join(lib, "p.oro")
		if err := os.WriteFile(p, []byte("use m5\nuse io\nfn f(x ∈ m5.Q) (0..4) { x }\nfn int(x ∈ 0..9) (Bool) { x > 100 }\nexport fn main() () { io.print_int(f("+x+")); io.print_line(if int(3) { \"y\" } else { \"n\" }) }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := run("../../targets", p, "go", filepath.Join(lib, "p.exe"), lib+string(filepath.ListSeparator)+"../../lib", false, false, "")
		if (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("f(%s), its law the module's int: %v; want %q", x, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantMadeWordIsAName = true
	got := with("int")
	core.PlantMadeWordIsAName = false
	if !strings.Contains(got, "m3.int") {
		t.Errorf("PlantMadeWordIsAName: %s, so the test cannot see the rule", got)
	}
}
