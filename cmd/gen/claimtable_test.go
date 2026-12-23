package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE A CLAIM NAMES IS THE CALL'S (ir/claimtable.go): f(x) is f(x), whether a program made it or a claim says it, its length and each element. And it is made for the proof alone: no code of it is printed.
func TestATableAClaimNamesIsTheCalls(t *testing.T) {
	planted.Beside(t)
	f := func(body string) string {
		return "export fn f(s ∈ String, t ∈ String, k ∈ 0..100) (Int) { a = utf8_encode(s); " + body + " }\n"
	}
	for _, target := range []string{"go", "windows", "browser"} {
		for _, ok := range []string{
			"assert len(a) == len(utf8_encode(s)); 0",
			"if k < len(a) { assert a[k] == utf8_encode(s)[k]; 0 } else { 0 }",
			"assert ∀ i ∈ 0..len(a) - 1 : a[i] == utf8_encode(s)[i]; 0",
			"assert len(utf8_encode(t)) == len(utf8_encode(t)); 0",
		} {
			out, err := surfaceGen(t, target, map[string]string{"p.oro": f(ok)})
			if err != nil {
				t.Errorf("%s: %s: %v", target, ok, err)
			}
			if target == "go" && strings.Count(out, "[]byte(") > 1 {
				t.Errorf("a claim's table is computed by the program: %s\n%s", ok, out)
			}
		}
		for _, no := range []string{
			"assert len(a) == len(utf8_encode(t)); 0",
			"if len(a) > 3 { assert a[2] == utf8_encode(s)[1]; 0 } else { 0 }",
			"assert ∀ i ∈ 0..len(a) - 1 : a[i] == utf8_encode(t)[i]; 0",
		} {
			if _, err := surfaceGen(t, target, map[string]string{"p.oro": f(no)}); err == nil || !strings.Contains(err.Error(), "assert") {
				t.Errorf("%s: a claim of another string's bytes is to be refused: %s: %v", target, no, err)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantClaimsTableNamed = true
	defer func() { ir.PlantClaimsTableNamed = false }()
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": f("assert len(a) == len(utf8_encode(s)); 0")}); err == nil {
		t.Error("with a claim's table a name it is to be refused, so the fault is seen")
	}
}

// A PROOF IS NOT PRUNED. A claim that calls a function with a loop is proven in a region of its own, a λ no call is given, and pruning took every such λ for one whose call was gone: the claims in it went
// undecided, and a false one was accepted. Heard twice now: the region is kept, and pruning says where it loses a claim.
func TestAProofIsNotPruned(t *testing.T) {
	planted.Beside(t)
	ask := func(body string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": "use order\nexport fn f(a ∈ Array(Int), b ∈ Array(Int), c ∈ Bool) (Int) { " + body + " }\n"})
		return err
	}
	const no, inArm = "assert order.compare(a, b) == 0; 0", "if c { assert order.compare(a, b) == 0; 0 } else { 0 }"
	for _, src := range []string{no, inArm} {
		if err := ask(src); err == nil || !strings.Contains(err.Error(), "does not follow") {
			t.Errorf("not every two tables are equal, and %q is to be refused: %v", src, err)
		}
	}
	if err := ask("assert order.compare(a, b) == 0 - order.compare(b, a); 0"); err != nil {
		t.Errorf("turned round, the answer is turned round: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantProofPruned = true
	defer func() { ir.PlantProofPruned = false }()
	if err := ask(no); err == nil || !strings.Contains(err.Error(), "are left once what nothing reads is gone") {
		t.Errorf("with a proof pruned its claim is to be missed, got %v", err)
	}
	ir.PlantPrunedClaimUnheard = true
	defer func() { ir.PlantPrunedClaimUnheard = false }()
	if err := ask(no); err != nil {
		t.Errorf("and unheard, the false claim is to pass, got %v", err)
	}
}
