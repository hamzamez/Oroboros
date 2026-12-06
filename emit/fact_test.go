package emit

import (
	"strings"
	"testing"
)

// theories.md §7.4: each admission condition refuses by name, and `lang`'s own
// facts are admitted.
func TestFactAdmissionIsTheFBFragment(t *testing.T) {
	if len(langFacts) != 12 {
		t.Fatalf("lang's theory must load all twelve facts, got %d", len(langFacts))
	}
	refused := map[string]string{
		`fact two (x ∈ Int, y ∈ Int) x % 3 <= y % 3`:          "F-C",
		`fact cover (x ∈ Int, y ∈ Int) 0 <= len(x)`:           "condition 3",
		`fact nest (x ∈ Int) 0 <= x % 3 % 5`:                  "not flat",
		`fact fl (x ∈ F64) 0 <= sqrt(x)`:                      "float",
		`fact q (a ∈ Array(Int)) forall(i(int)(), 0 <= a(i))`: "F-D",
		`lemma l (x ∈ Int) 0 <= x`:                            "F-E",
		`fact lin (x ∈ Int) 0 <= x`:                           "no trigger",
	}
	for src, want := range refused {
		_, err := readFacts(src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want a refusal naming %q, got %v", src, want, err)
		}
	}
}

