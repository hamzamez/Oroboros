package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A PRIMITIVE WITH SEVERAL RESULTS IS ELIMINATED BY APPLYING IT TO A
// CONTINUATION — `((p a…) (fn (x y) body))` — so the operator of the outer
// application is itself an application (values.go, multiPrimCall). The
// refinement walk returned at any operator that was not a name, which skipped
// three things at once: the primitive's own `where`, its arguments, and the
// whole continuation body. hex-2026-09-14 found it by planting a short buffer
// under hex.Encode, which built and panicked inside the host.

// A CLAUSE THAT IS GIVEN TWICE MUST NOT SILENTLY LOSE ONE COPY. `(where …)`
// assigned a field, so a second one replaced the first and a precondition the
// author wrote vanished without a word — the conjunction is spelled `(and …)`.
func TestARepeatedWhereOrEnsuresIsRefused(t *testing.T) {
	t.Parallel()
	for clause, claim := range map[string]string{"where": "where 0 <= n where n <= 9", "ensure": "ensure 0 <= r ensure r <= 9"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "t.oro")
		src := "set Int = host \"int\"\nmodule tgt {\n    fn f(n ∈ Int) (r ∈ Int) pure " + claim + " { host expr \"f(${n})\" }\n}\n"
		if err := os.WriteFile(path, []byte(withWord(src)), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := LoadTarget(path)
		if err == nil {
			t.Errorf("a second (%s …) was accepted and one of the two was dropped", clause)
		} else if !strings.Contains(err.Error(), clause) {
			t.Errorf("the refusal should name the clause: %v", err)
		}
	}
}
