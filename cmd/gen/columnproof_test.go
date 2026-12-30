package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PROOF RESTS ON THE SET OF EACH COLUMN, AND SO DOES WHAT IT IS STORED UNDER (print.go's rows): a table of products has one type for all its columns, `(array int)` whether its field is in Nat or in ℤ, so a function
// proven of the one was found again for the other, and a false claim was accepted by a machine that had compiled the true one. Of each kind of set a table or a value may be of, one is widened after its proof was stored.
func TestAProofRestsOnItsColumnsSets(t *testing.T) {
	const call = "\n\nexport fn g(n ∈ 0..9) (Int) { %s }\n"
	of := map[string][3]string{ // the program, with @ the set widened; what it is and what it becomes
		"a record's field":          {"set P = record { a ∈ Nat, b ∈ @ }\n\nfn f(t ∈ Array(P), i ∈ Nat) (r ∈ Nat) { if i < len(t) { t[i].b } else { 0 } }" + strings.Replace(call, "%s", "f(alloc(array { record { a : k, b : k } : k ∈ 0..n }), n)", 1), "Nat", "Int"},
		"a tuple's part":            {"set P = Nat × @\n\nfn f(t ∈ Array(P), i ∈ Nat) (r ∈ Nat) { if i < len(t) { (a, b) = t[i]; b } else { 0 } }" + strings.Replace(call, "%s", "f(alloc(array { (1, k) : k ∈ 0..n }), n)", 1), "Nat", "Int"},
		"a field of a field":        {"set Q = record { x ∈ Nat, y ∈ @ }\nset P = record { a ∈ Nat, q ∈ Q }\n\nfn f(t ∈ Array(P), i ∈ Nat) (r ∈ Nat) { if i < len(t) { t[i].q.y } else { 0 } }" + strings.Replace(call, "%s", "f(alloc(array { record { a : k, q : record { x : k, y : k } } : k ∈ 0..n }), n)", 1), "Nat", "Int"},
		"a field beside a text":     {"set P = record { a ∈ String, b ∈ @ }\n\nfn f(t ∈ Array(P), i ∈ Nat) (r ∈ Nat) { if i < len(t) { t[i].b } else { 0 } }" + strings.Replace(call, "%s", "f(alloc(array { record { a : \"x\", b : k } : k ∈ 0..n }), n)", 1), "Nat", "Int"},
		"a set with a condition":    {"set P = set { x ∈ Int : x >= @ }\n\nfn f(t ∈ Array(P), i ∈ Nat) (r ∈ Nat) { if i < len(t) { t[i] } else { 0 } }" + strings.Replace(call, "%s", "f(alloc(array { k : k ∈ 0..n }), n)", 1), "0", "0 - 5"},
		"a map's value":             {"fn f(m ∈ Map(Int, @), i ∈ Nat) (r ∈ Nat) { case m[i] { 'some(v) -> v; 'none -> 0 } }" + strings.Replace(call, "%s", "f(map { 1 : n }, n)", 1), "Nat", "Int"},
		"a constructor's":           {"set V = 'no ∪ 'num(@)\n\nfn f(v ∈ V) (r ∈ Nat) { case v { 'no -> 0; 'num(x) -> x } }" + strings.Replace(call, "%s", "f('num(n))", 1), "Nat", "Int"},
		"a function of the logic's": {"fn tot(k ∈ Nat) (@) { if k <= 0 { 0 } else { tot(k - 1) + 1 } }\n\nfn f(n ∈ 0..9) (r ∈ Nat) { assert tot(n) >= 0; n }" + strings.Replace(call, "%s", "f(n)", 1), "Nat", "Int"},
	}
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	accepted := func(src string, stored bool) bool {
		ir.NoCache = !stored
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err != nil && !strings.Contains(err.Error(), "does not establish") && !strings.Contains(err.Error(), "does not follow at its point") {
			t.Fatalf("refused for another reason: %v", err)
		}
		return err == nil
	}
	wrong := func() (out []string) {
		for what, p := range of {
			narrow, wide := strings.ReplaceAll(p[0], "@", p[1]), strings.ReplaceAll(p[0], "@", p[2])
			t.Setenv("ORO_CACHE_DIR", t.TempDir())
			if !accepted(narrow, true) {
				t.Errorf("%s: the program as it was is refused, and nothing is asked", what)
			}
			if accepted(wide, true) {
				out = append(out, what)
			}
		}
		return out
	}
	for what, p := range of {
		if accepted(strings.ReplaceAll(p[0], "@", p[2]), false) {
			t.Errorf("%s: the widened program is to be refused, asked alone", what)
		}
	}
	if w := wrong(); len(w) > 0 {
		t.Errorf("accepted by the proof of a narrower set: %s", strings.Join(w, "; "))
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantRowsUnprinted = true
	defer func() { ir.PlantRowsUnprinted = false }()
	if w := strings.Join(wrong(), "; "); !strings.Contains(w, "a record's field") || !strings.Contains(w, "a tuple's part") {
		t.Errorf("with the columns' sets left out of the text, the store is to answer for the wider sets: %q", w)
	}
}
