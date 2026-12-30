package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

const recordPart = "use io\nset R = record { b ∈ Array(0..255), k ∈ Int }\nfn at(r ∈ R, i ∈ 0..2) (0..255) where len(r.b) == 3 { r.b[i] }\n"

// A TABLE THAT IS A PART OF A VALUE IS IN ITS PART'S SET, as one that is the value is: a record's part ∈ Array(0..255) given 305 compiled, and a definition
// said to answer 0..255 answered 305 (recordpart-2026-12-23). A table written, one known only when it runs, a map's values, a record in an Option, and a
// claim on a binding. PlantPartUnowed.
func TestARecordsTableIsInItsSet(t *testing.T) {
	planted.Beside(t)
	good := recordPart + "export fn main() { io.print_int(at(record { b : array { 72, 105, 33 }, k : 1 }, 1)) }\n"
	if out, err := runOn(t, good, "go"); err != nil || out != "105" {
		t.Errorf("a record whose table is in its set: want 105, got %q, %v", out, err)
	}
	bad := []struct{ name, src, want string }{
		{"written", recordPart + "export fn main() { io.print_int(at(record { b : array { 72, 305, 33 }, k : 1 }, 1)) }\n",
			"at's parameter r.b is in Array(0..255), and is given a value outside it: the entry at index 1 is 305"},
		{"a map's values", "use io\nset R = record { m ∈ Map(Int, 0..9), k ∈ Int }\nfn at(r ∈ R) (0..9) { case r.m[1] { 'some(v) -> v; 'none -> 0 } }\n" +
			"export fn main() { var m := map(4); m[1] := 77; io.print_int(at(record { m : m, k : 1 })) }\n", "r.m is in Map(Int, 0..9)"},
		{"a record in an Option", "use io\nset R = record { b ∈ Array(0..255), k ∈ Int }\nfn at(r ∈ Option(R)) (0..255) { case r { 'some(q) -> if len(q.b) == 3 { q.b[1] } else { 0 }; 'none -> 0 } }\n" +
			"export fn main() { io.print_int(at('some(record { b : array { 72, 305, 33 }, k : 1 }))) }\n", "the entry at index 1 is 305"},
		{"a binding's claim", "use io\nset R = record { b ∈ Array(0..255), k ∈ Int }\nexport fn main() { r ∈ R = record { b : array { 72, 305, 33 }, k : 1 }; io.print_int(r.b[1]) }\n",
			"is false: the entry at index 1 is 305"},
	}
	for _, c := range bad {
		if _, err := runOn(t, c.src, "go"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.name, c.want, err)
		}
	}
	run := recordPart + "export fn f(n ∈ 0..400) (Int) { at(record { b : array { 7, n, 33 }, k : 1 }, 1) }\n"
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(run), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: p, Target: "go", Name: "p", Package: "gauntlet", Out: p + ".go"}); err == nil || !strings.Contains(err.Error(), "at's parameter r.b is in Array(0..255), which is not proven here") {
		t.Errorf("an entry of the run is owed: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantPartUnowed = true
	defer func() { eval.PlantPartUnowed = false }()
	if out, err := runOn(t, bad[0].src, "go"); err != nil || out != "305" {
		t.Errorf("with the fault planted it answers 305, as before: %q, %v", out, err)
	}
}

// WHAT IS REFUSED IN AN ARM IS REFUSED AT ITS LINE (the book's finding 352): a pattern's names are renamed in the arm, and the arm lost its lines, so the
// function's own was said. PlantArmLinesLost.
func TestARefusalInAnArmSaysItsLine(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nset S = 'c(Int) ∪ 'p\n\nfn area(s) {\n    case s {\n        'c(r) -> r[0]\n        'p -> 0\n    }\n}\n\nexport fn main() {\n    io.print_int(area('c(3)))\n}\n"
	if _, err := runOn(t, src, "go"); err == nil || !strings.Contains(err.Error(), "line 6: ") {
		t.Errorf("the read is on line 6, and it says %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantArmLinesLost = true
	defer func() { core.PlantArmLinesLost = false }()
	if _, err := runOn(t, src, "go"); err == nil || strings.Contains(err.Error(), "line 6: ") {
		t.Errorf("with the fault planted it says %v, so this test cannot see the rule", err)
	}
}
