package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A PROGRAM IS REFUSED BY THE WHOLE TARGET (ADR 0263). A compile loads what its program mentions, and a refusal on that part is asked again of the whole: here A ⊆ C is through B, a set of a module that neither the program nor the two others mention, whose axioms are left
// out with it. The program is accepted, and one that uses a module there is none of is refused in the words of the whole. Planted: PlantPartRefusalStands refuses the first.
func TestAProgramIsRefusedByTheWholeTarget(t *testing.T) {
	files := map[string]string{
		"go/a.oro": "module go/tst/a {\n    pub set A = host \"*tst.A\"\n    pub fn Make(n ∈ Int) (A) { host expr \"tst.Make(${n})\" import \"tst\" }\n}\n",
		"go/b.oro": "module go/tst/b {\n    pub set B = host \"tst.B\"\n}\naxiom `go/tst/a`.A ⊆ `go/tst/b`.B\naxiom `go/tst/b`.B ⊆ `go/tst/c`.C\n",
		"go/c.oro": "module go/tst/c {\n    pub set C = host \"tst.C\"\n    pub fn Take(c ∈ C) (Int) { host expr \"tst.Take(${c})\" import \"tst\" }\n}\n",
		"p.oro":    "use go/tst/a\nuse go/tst/c\nexport fn main(n ∈ 0..9) (Int) { c.Take(a.Make(n)) }\n",
	}
	code, err := surfaceGen(t, "go", files)
	if err != nil || !strings.Contains(code, "tst.Take") {
		t.Fatalf("a program that the whole target accepts: %v\n%s", err, code)
	}
	if planted.Due(t) {
		emit.PlantPartRefusalStands = true
		_, err = surfaceGen(t, "go", files)
		emit.PlantPartRefusalStands = false
		if err == nil {
			t.Error("with a part's refusal taken for the program's it is accepted still, so this test cannot fail")
		}
	}
	files["p.oro"] = "use go/tst/nowhere\nexport fn main(n ∈ 0..9) (Int) { nowhere.f(n) }\n"
	_, part := surfaceGen(t, "go", files)
	emit.PlantLoadsWhole = true
	_, whole := surfaceGen(t, "go", files)
	emit.PlantLoadsWhole = false
	cut := func(e error) string { // the folder is each compile's own
		if e == nil {
			return ""
		}
		_, s, _ := strings.Cut(e.Error(), "p.oro")
		return s
	}
	if cut(part) == "" || cut(part) != cut(whole) {
		t.Errorf("refused otherwise than by the whole:\n%v\n%v", part, whole)
	}
}
