package eval_test

import (
	"regexp"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

var countRE = regexp.MustCompile(`(\d+) of (\d+) integer operations bounded; (\d+) of (\d+) loop`)

// counts is what compiling src on target says of its proofs, the notes' numbers summed.
func counts(t *testing.T, target, src string) [4]int {
	t.Helper()
	var lines []string
	if _, err := compileWith(target, src, "", "a", false, func(s string) { lines = append(lines, s) }); err != nil {
		t.Fatal(err)
	}
	var out [4]int
	for _, l := range lines {
		if m := countRE.FindStringSubmatch(l); m != nil {
			for i := range out {
				var n int
				for _, c := range m[i+1] {
					n = n*10 + int(c-'0')
				}
				out[i] += n
			}
		}
	}
	return out
}

// A PROOF IS COUNTED ONCE A DEFINITION (5(c), hamza 2026-12-06): `widen`, called twice, is one definition, its operations and
// its loop each counted once, proven iff proven at both calls. THE PLANTED FAULT counts per instance, as before: the same
// program counts its definition at each call.
func TestAProofIsCountedOnceADefinition(t *testing.T) {
	ir.ClosedLoopsRun = false // its calls of constants are the witness's subject, so code
	defer func() { ir.ClosedLoopsRun = true }()
	per := counts(t, "windows", "testdata/blocks.oro")
	// its own three loops, and four of the numeral it prints: how long it is, and its digits, each written for two sizes of number (render-2026-12-28)
	if per != [4]int{8, 8, 7, 7} {
		t.Errorf("blocks.oro counts %v, want 8 of 8 operations and 7 of 7 loops", per)
	}
	ir.PlantCountedPerInstance = true
	defer func() { ir.PlantCountedPerInstance = false }()
	inst := counts(t, "windows", "testdata/blocks.oro")
	if inst[1] <= per[1] || inst[3] <= per[3] {
		t.Errorf("per instance %v is no more than per definition %v: this test cannot see the quotient", inst, per)
	}
}
