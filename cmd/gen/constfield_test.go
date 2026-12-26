package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTANT'S FIELD IS ITS PROJECTION, `R.m`, wherever R is bound: by a block, as it was, and by the module, its own or another's, in a body, in a `where` and among a set's arguments. The binder decides what a.b is (ADR 0128 item 3),
// and a module binds its constants; read as an import's member, `R.m` was refused as "R is not imported".
func TestAConstantsFieldIsRead(t *testing.T) {
	planted.Beside(t)
	asked := func(files map[string]string) (string, string) {
		got, err := surfaceGen(t, "go", files)
		if err != nil {
			return "", err.Error()
		}
		return got, ""
	}
	of := func(where, use string) map[string]string {
		return map[string]string{"p.oro": "R = record { m : 7, in : record { a : 3 } }\nset Below(r) = set { x ∈ Nat : x < r }\nfn f(x ∈ " + where + " { x }\nexport fn g() (Int) { " + use + " }\n"}
	}
	for _, c := range [][3]string{
		{"Nat) (Int)", "f(5) + R.m", "return 12"},
		{"Nat) (Int)", "f(5) + R.in.a", "return 8"},
		{"Nat) (Int) where x < R.m", "f(5)", "return 5"},
		{"Nat) (Int) where x < R.in.a", "f(5)", "!`where` is false"},
		{"Below(R.m)) (Int)", "f(6)", "return 6"},
		{"Below(R.m)) (Int)", "f(7)", "!false"},
		{"Nat) (Int)", "f(5) + R.n", "!n"},
		{"Nat) (Int)", "f(5) + Q.m", "!Q is not imported"},
	} {
		got, bad := asked(of(c[0], c[1]))
		if want, no := strings.CutPrefix(c[2], "!"); no && !strings.Contains(bad, want) || !no && !strings.Contains(got, want) {
			t.Errorf("f(x ∈ %s … %s: want %s, got %s%s", c[0], c[1], c[2], got, bad)
		}
	}
	// another module's constant, where it is `pub` and where it is not
	other := func(pub string) map[string]string {
		return map[string]string{"q.oro": pub + "R = record { m : 7 }\npub fn one() (Int) { R.m }\n", "p.oro": "use q\nexport fn g() (Int) { q.R.m + q.one() }\n"}
	}
	if got, bad := asked(other("pub ")); !strings.Contains(got, "return 14") {
		t.Errorf("another module's constant is not read: %s%s", got, bad)
	}
	if _, bad := asked(other("")); !strings.Contains(bad, "does not make it `pub`") {
		t.Errorf("a private constant's field is read from another module, or refused for another reason: %s", bad)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantConstantNotProjected = true
	defer func() { core.PlantConstantNotProjected = false }()
	for _, w := range []string{"Nat) (Int)", "Nat) (Int) where x < R.m"} {
		use := "f(5)"
		if !strings.Contains(w, "where") {
			use += " + R.m"
		}
		if _, bad := asked(of(w, use)); bad == "" {
			t.Errorf("with no constant's field read, %s %s is taken all the same, so this test cannot see the rule", w, use)
		}
	}
}

// A CLAIM MAY NAME A CONSTANT THAT A NOTATION GIVES: its value is one, computed while compiling, and a header that says it is decided by that value. A block written in the claim itself is refused.
func TestAClaimNamesAUnitWrittenAsABlock(t *testing.T) {
	planted.Beside(t)
	asked := func(where, arg string) (string, string) {
		got, err := surfaceGen(t, "go", map[string]string{"p.oro": "pub notation size(w ∈ String) { record { n : len(utf8_encode(w)) } }\nFIVE = size {abcde}\nfn f(x ∈ Nat) (Int) where " + where + " { x }\nexport fn g() (Int) { f(" + arg + ") }\n"})
		if err != nil {
			return "", err.Error()
		}
		return got, ""
	}
	if got, bad := asked("x < FIVE.n", "4"); !strings.Contains(got, "return 4") {
		t.Errorf("4 < 5 by a block's constant is not taken: %s%s", got, bad)
	}
	if _, bad := asked("x < FIVE.n", "5"); !strings.Contains(bad, "`where` is false") {
		t.Errorf("5 < 5 by a block's constant is taken, or refused for another reason: %s", bad)
	}
	if _, bad := asked("x < (size {abcde}).n", "4"); !strings.Contains(bad, "a notation's block stands where the program computes a value, not in a claim") {
		t.Errorf("a block written in a claim is taken, or refused for another reason: %s", bad)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantNoBlockInAClaim = true
	defer func() { eval.PlantNoBlockInAClaim = false }()
	if _, bad := asked("x < FIVE.n", "4"); bad == "" {
		t.Errorf("with a constant's block refused in a claim it is taken all the same, so this test cannot see the rule")
	}
}
