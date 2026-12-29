package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// ONE MEANING WITH SEVERAL BODIES IS AN `if`, AND THE PROOF CHOOSES: where what is known says which way it goes, the other body is no part of what is emitted; where nothing does, the test is run.
func TestABodyIsChosenByProof(t *testing.T) {
	const bodies = `fn small(t ∈ Array(0..9)) (Int) { loop i = 0, s = 0 { i >= len(t) -> s; else -> again(i + 1, s + t[i]) } }
fn large(t ∈ Array(0..9)) (Int) { loop i = len(t), s = 0 invariant 0 <= i && i <= len(t) { i <= 0 -> s; else -> again(i - 1, s + t[i - 1]) } }
fn sum(t ∈ Array(0..9)) (Int) { if len(t) <= 16 { small(t) } else { large(t) } }
export fn f(t ∈ Array(0..9), k ∈ 0..100) (Int) where len(t) <= 100`
	loops := func(target, rest string) (int, bool) {
		t.Helper()
		out, err := surfaceGen(t, target, map[string]string{"p.oro": bodies + rest})
		if err != nil {
			t.Fatalf("%s: %v", rest, err)
		}
		return strings.Count(out, "for {") + strings.Count(out, "for ;") + strings.Count(out, "for (;"), strings.Contains(out, "<= 16")
	}
	for _, target := range []string{"go", "browser"} {
		for _, c := range []struct {
			what, rest string
			loops      int
			test       bool
		}{
			{"a table known short", " && len(t) <= 8 { sum(t) }", 1, false},
			{"one known long", " && len(t) > 20 { sum(t) }", 1, false},
			{"one of either length", " { sum(t) }", 2, true},
			{"at the very end", " && len(t) <= 16 { sum(t) }", 1, false},
			{"and one past it", " && len(t) <= 17 { sum(t) }", 2, true},
			{"known by a test above", " { if len(t) < 5 { sum(t) } else { 0 } }", 1, false},
			{"known of another table", " && k <= 8 { sum(t) }", 2, true},
		} {
			if n, test := loops(target, c.rest); n != c.loops || test != c.test {
				t.Errorf("%s on %s: %d loops, the test there %v; want %d and %v", c.what, target, n, test, c.loops, c.test)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantProvenTestKept = true
	n, test := loops("go", " && len(t) <= 8 { sum(t) }")
	ir.PlantProvenTestKept = false
	if n != 2 || !test {
		t.Errorf("the test left as it was: %d loops, the test there %v", n, test)
	}
	ir.PlantAssumedDecided = true
	defer func() { ir.PlantAssumedDecided = false }()
	out, err := surfaceGen(t, "go", map[string]string{"p.oro": bodies + " && len(t) <= 8 { sum(t) }"})
	if err == nil && !strings.Contains(out, "big.Int") {
		t.Error("what is assumed decided by itself: the sum is bounded all the same")
	}
}
