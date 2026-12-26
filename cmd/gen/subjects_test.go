package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
)

// genErr is cmd/gen's refusal of src on target, in this process, so a planted fault reaches it.
func genErr(t *testing.T, src, target string) string {
	t.Helper()
	dir, err := os.MkdirTemp(".", "subjectstest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "p.oro"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	err = run("../../targets", filepath.Join(dir, "p.oro"), target, filepath.Join(dir, "p.out"), "", "../../lib", false, "")
	if err == nil {
		return ""
	}
	return err.Error()
}

// A REFUSAL SAYS ITS SUBJECT AS THE PROGRAM WROTE IT (the book's finding 313): a conjunct's `%` once, being an argument of its
// sentence and no format; an `ensure` by the result names its header gives (`r`, `a <= b`, where it said `result` and
// `result#0`, a component by its place now); a table by its name and a literal table as J writes it (where it said no name and
// the core's application of `array` to 97, 98, 99); a discarded relevant value by the call the statement wrote (`os.WriteFile`, where it said the
// library's innermost `result.err_map`). EACH PLANTED FAULT brings its old message back.
func TestARefusalSaysItsSubject(t *testing.T) {
	cases := []struct {
		name, src, want, old string
		plant                *bool
	}{
		{"percent", "export fn parity(n ∈ -100..100, t ∈ Array(Int)) (Int) where len(t) == 2 { t[n % 2] }",
			"0 <= n % 2 does not follow", "n %% 2", &eval.PlantPartEscaped},
		{"ensure", "fn ends(a ∈ Array(Int)) (r ∈ Bool) where len(a) >= 1 ensure r { a[0] <= a[len(a) - 1] }\n" +
			"export fn main() (Int) { if ends(array { 1, 2, 3 }) { 1 } else { 0 } }",
			"does not establish its `ensure`, r", "`ensure`, result", &core.PlantEnsureUnsaid},
		{"components", "fn split(n ∈ 0..1000) (a ∈ 0..1000, b ∈ 0..1000) ensure a <= b && a + b == n { (n - n / 2, n / 2) }\n" +
			"export fn main() (Int) { (a, b) = split(7); a * 10 + b }",
			"`ensure`, a <= b", "component 1 of its result <= component 2 of its result", &core.PlantEnsureUnsaid},
		{"table", "export fn bump(t ∈ Array(Int)) (Int) { t + 1 }",
			"t is a table, but Int is required here", "in argument 1 of `+` is a table", &eval.PlantTableUnnamed},
		{"relevant", "use os\n\nexport fn save(path ∈ String, data ∈ Array(0..255)) (Int) {\n    os.WriteFile(path, data)\n    0\n}",
			"the result of os.WriteFile is a value of a relevant type", "result.err_map", &eval.PlantRelevantInnermost},
	}
	for _, c := range cases {
		if got := genErr(t, c.src, "go"); !strings.Contains(got, c.want) {
			t.Errorf("%s: want %q in the refusal, got %q", c.name, c.want, got)
		}
		*c.plant = true
		got := genErr(t, c.src, "go")
		*c.plant = false
		if !strings.Contains(got, c.old) {
			t.Errorf("%s: under the planted fault want the old %q, got %q", c.name, c.old, got)
		}
	}
	const idx = "export fn main() (Int) { t = array { 2, 3, 5 }; t[5] }"
	if got := genErr(t, idx, "go"); !strings.Contains(got, "array { 2, 3, 5 }[5] is an indexing") {
		t.Errorf("a literal table: got %q", got)
	}
	eval.PlantLiteralCore = true
	got := genErr(t, idx, "go")
	eval.PlantLiteralCore = false
	if !strings.Contains(got, "`array`(2, 3, 5)") {
		t.Errorf("under the planted fault a literal table should be the core's again: %q", got)
	}
}
