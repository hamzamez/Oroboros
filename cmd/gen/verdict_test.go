package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PROOF IS STORED UNDER THE TEXT IT IS OF (ir/verdict.go): the same program again proves nothing and prints the same, one whose claim, body or host differs is asked anew, and a refusal is not stored.
func TestAStoredProofIsItsTexts(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	src := func(claim, body string) map[string]string {
		return map[string]string{"p.oro": "export fn f(a ∈ 0..1000, b ∈ 0..1000) (Int) {\n    r = " + body + "\n    assert " + claim + "\n    r\n}\n"}
	}
	gen := func(s map[string]string) (string, int, error) { // and how many proofs were found stored
		h := ir.CacheStats.Hits.Get()
		out, err := surfaceGen(t, "go", s)
		return out, ir.CacheStats.Hits.Get() - h, err
	}
	good := src("r <= 2000", "a + b")
	one, n, err := gen(good)
	if err != nil || n != 0 {
		t.Fatalf("the first compile: %d stored, %v", n, err)
	}
	if two, n, err := gen(good); err != nil || n == 0 || two != one {
		t.Errorf("the second compile proves it again (%d stored, %v), or prints otherwise", n, err)
	}
	for what, s := range map[string]map[string]string{"its claim edited": src("r <= 1999", "a + b"), "its body edited": src("r <= 2000", "a + b + 1")} {
		for range 2 { // refused again too
			if _, _, err := gen(s); err == nil || !strings.Contains(err.Error(), "assert") {
				t.Errorf("%s: want it refused, got %v", what, err)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantVerdictWithoutClaims = true
	defer func() { ir.PlantVerdictWithoutClaims = false }()
	if _, _, err := gen(good); err != nil {
		t.Fatal(err)
	}
	if _, _, err := gen(src("r <= 1999", "a + b")); err != nil {
		t.Errorf("with the claims left out of the key, the edited claim is to be taken for proven, got %v", err)
	}
}
