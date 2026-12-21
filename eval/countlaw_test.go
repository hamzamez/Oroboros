package eval_test

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A COUNT IS A QUOTIENT, SO NO MORE IS PROVEN THAN COUNTED (5(c)): each entry's "P of N integer operations bounded" has
// 0 <= P <= N. windows32's runtime read "10 of 5" and "3 of −3" (owedsweep-2026-12-10), two errors: what the representations
// add was taken as b.Ops − a.Ops, negative where a representation absorbs an operation of the program's
// (ir.PlantAddedByDifference), and a kept definition's instances counted proven while its nodes were not
// (eval.PlantNodesUnraised). Planted: each breaks the law on that program.
func TestNoMoreIsProvenThanCounted(t *testing.T) {
	re := regexp.MustCompile(`: (-?\d+) of (-?\d+) integer operations bounded`)
	broken := func() []string {
		var bad []string
		err := compileNoting("windows32", "../lib/rt/i686.oro", false, func(s string) {
			if m := re.FindStringSubmatch(s); m != nil {
				p, _ := strconv.Atoi(m[1])
				n, _ := strconv.Atoi(m[2])
				if p < 0 || n < 0 || p > n {
					bad = append(bad, s)
				}
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		return bad
	}
	if bad := broken(); len(bad) > 0 {
		t.Fatalf("more proven than counted: %q", bad)
	}
	for _, f := range []struct {
		name string
		on   *bool
	}{{"ir.PlantAddedByDifference", &ir.PlantAddedByDifference}, {"eval.PlantNodesUnraised", &eval.PlantNodesUnraised}} {
		*f.on = true
		bad := broken()
		*f.on = false
		if len(bad) == 0 {
			t.Errorf("%s: every count still holds, so this test cannot see it", f.name)
		}
	}
}
