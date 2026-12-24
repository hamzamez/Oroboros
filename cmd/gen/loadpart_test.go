package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A PART HAS WHAT IS BETWEEN TWO OF ITS SETS. A compile loads what its program mentions: here A ⊆ C is through B, a set of a module that neither the program nor the two others name, and the axiom A ⊆ B stands in B's file. A's being kept brings
// it. The program is accepted, and one that uses a module there is none of is refused in the words of the whole. Planted: PlantAboveElsewhereUnread refuses the first.
func TestAPartHasWhatIsBetween(t *testing.T) {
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
		emit.PlantAboveElsewhereUnread = true
		_, err = surfaceGen(t, "go", files)
		emit.PlantAboveElsewhereUnread = false
		if err == nil {
			t.Error("with the axiom unread it is accepted still, so this test cannot fail")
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
