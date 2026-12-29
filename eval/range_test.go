package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A RANGE IS A STATIC SET (ADR 0213, Law S as erasure): erased wherever staging erases it, refused wherever it would reach
// run time, and ∅ has no end (ADR 0090). E1 and E2 carry an unchanging range through a loop of known and of unknown length;
// E3 chooses between two ranges by a condition known only at run time; a range with an end known only at run time depends
// on the run; sup(3..1) is of ∅. PLANTED: PlantRangeAsPair makes a range the pair of its ends again, and E3 compiles,
// carried by the projection it reads; PlantEmptyRangeEnd gives ∅ its written ends, and sup(3..1) compiles to 1.
func TestARangeIsAStaticSet(t *testing.T) {
	dir := t.TempDir()
	gen := func(src string) error {
		path := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return compileNoting("go", path, false, nil)
	}
	const (
		e1    = "export fn g() (Int) { r = loop i = 0, s = 1..2 { i < 2 -> again(i + 1, s); else -> s }; sup(r) }\n"
		e2    = "export fn g(n ∈ 0..5) (Int) { r = loop i = 0, s = 1..2 { i < n -> again(i + 1, s); else -> s }; sup(r) }\n"
		e3    = "export fn g(n ∈ 0..5) (Int) { r = loop i = 0, s = 1..2 { i < n -> again(i + 1, if i == 2 { 3..4 } else { s }); else -> s }; sup(r) }\n"
		empty = "export fn g() (Int) { sup(3..1) }\n"
	)
	for _, src := range []string{e1, e2, "export fn g(n ∈ 0..5) (Int) { n + inf(1..9) + sup(2..2) }\n"} {
		if err := gen(src); err != nil {
			t.Errorf("%s: a range staging erases is refused: %v", strings.TrimSpace(src), err)
		}
	}
	for _, c := range []struct{ src, says string }{
		{e3, "which set a choice gives is not known before the program runs"},
		{"export fn h(n ∈ 3..5) (Int) { sup(3..n) }\n", "an end of this one is known only at run time"},
		{empty, "3..1 is empty"},
	} {
		if err := gen(c.src); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want it refused saying %q, got %v", strings.TrimSpace(c.src), c.says, err)
		}
	}
	eval.PlantRangeAsPair = true
	err := gen(e3)
	eval.PlantRangeAsPair = false
	if err != nil {
		t.Errorf("with a range the pair of its ends E3 should compile, so the test can see the rule: %v", err)
	}
	eval.PlantEmptyRangeEnd = true
	err = gen(empty)
	eval.PlantEmptyRangeEnd = false
	if err != nil {
		t.Errorf("with ∅ given its ends sup(3..1) should compile, so the test can see the rule: %v", err)
	}
}
