package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// rho-research §9's next measurement: the double word's selection predicted at the rung's input (doublesAfterTheRung, which the
// rung's demand and D_A read) against the selection SelectDouble makes after the rung, value by value through the origins. Where
// they agree everywhere, the selection is taken once and the later pass only applies it. Run with ORO_RHOTRACE=1.
func TestRhoDoubleWordPredicted(t *testing.T) {
	if os.Getenv("ORO_RHOTRACE") == "" {
		t.Skip("a measurement: ORO_RHOTRACE=1")
	}
	type key struct{ src, target string }
	var cases []key
	fh, err := os.Open(filepath.Join("..", "..", "gauntlet", "check", "outcomes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 4 && f[0] == "==" && f[3] == "emitted" && f[2] != "browser" && f[2] != "node" {
			cases = append(cases, key{f[1], f[2]})
		}
	}
	fh.Close()
	var funcs, predicted, actual, onlyPredicted, onlyActual, inZ, since int
	var examples []string
	ir.RhoPredictedE = map[*ir.Func]map[ir.V]bool{}
	ir.RhoTrace = func(stage string, f *ir.Func) {
		pred, ok := ir.RhoPredictedE[f]
		if stage != "words" || !ok {
			return
		}
		funcs++
		got := map[ir.V]bool{}
		for v := range ir.Doubles(f) {
			if o := f.Origin(v); o >= 0 {
				got[o] = true
			} else {
				since++ // made since the rung's input: E′ = P ∖ Z says none
			}
		}
		big := map[ir.V]bool{}
		for v := 0; v < f.NV(); v++ {
			if o := f.Origin(ir.V(v)); o >= 0 && f.Types[v] == "big" {
				big[o] = true
			}
		}
		predicted += len(pred)
		actual += len(got)
		for o := range pred {
			if got[o] {
				continue
			}
			if big[o] {
				inZ++ // the rung took it for a reason of its own (a join with a value it holds)
				continue
			}
			onlyPredicted++
			if len(examples) < 12 {
				examples = append(examples, "predicted, not selected: "+f.Name+" v"+fmt.Sprint(o))
			}
		}
		for o := range got {
			if !pred[o] {
				onlyActual++
				if len(examples) < 12 {
					examples = append(examples, "selected, not predicted: "+f.Name+" v"+fmt.Sprint(o))
				}
			}
		}
		delete(ir.RhoPredictedE, f)
	}
	defer func() { ir.RhoTrace, ir.RhoPredictedE = nil, nil }()
	dir := t.TempDir()
	ext := map[string]string{"go": ".go", "java": ".java", "windows": ".ll"}
	for _, c := range cases {
		src := filepath.Join("..", "..", filepath.FromSlash(c.src))
		if err := run("../../targets", src, c.target, filepath.Join(dir, "out"+ext[c.target]), "", "../../lib", false, ""); err != nil {
			t.Logf("%s %s: %v", c.src, c.target, firstLine(err.Error()))
		}
	}
	t.Logf("%d cases, %d functions through the rung; %d values predicted in E, %d selected", len(cases), funcs, predicted, actual)
	t.Logf("predicted and not selected: %d (and %d the rung held in ℤ); selected and not predicted: %d; selected, made since: %d",
		onlyPredicted, inZ, onlyActual, since)
	// E′ = P ∖ Z (TestTheDoubleWordAfterTheRungIsThePredictionLessZ): the measurement is the theorem's check on the corpus
	if onlyPredicted+onlyActual+since > 0 {
		t.Errorf("E′ is not P ∖ Z on the corpus")
	}
	for _, e := range examples {
		t.Logf("    %s", e)
	}
}
