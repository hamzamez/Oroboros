package main

import (
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"oroboros/core"
	"oroboros/planted"
)

// A PLANTED FAULT IS WITNESSED WHEN ITS WITNESS, RUN WITH THE FAULT ON, FAILS (witnesses-2026-12-10: 39 faults guarded code a
// compile runs and no test switched on, most since step 5(e1) deleted the paths their tests flipped them on). A test cannot see
// another fail in its own process without failing itself, so each witness is run again in a process of its own, its fault set
// through ORO_PLANTS, which its package's TestMain applies as cmd/gen does; it must fail, and by its own test. The runs are
// here, in a package Go's test cache does not answer: ir and cmd/gen are traced, and start no process (TestATracedPackageStartsNoReader).
func TestMain(m *testing.M) {
	core.PlantsFromEnv()
	os.Exit(m.Run())
}

// witnesses are faults whose witness is a whole test: each with the test that fails under it, and its package's directory.
var witnesses = []struct{ dir, plant, test string }{
	{"ir", "ir.PlantAnalysisMemoOff", "TestTheAnalysisMemoChangesNoFact"},
	{"ir", "ir.PlantFillLenApart", "TestTheWrittenPrefixTheorem"},
	{"cmd/gen", "emit.PlantEntryTableIsWords", "TestAParameterTableIsTheHostsIntegers"},
	{"cmd/gen", "emit.PlantNoTelescopeHull", "TestATelescopeIsASeparation"},
	{"cmd/build", "ir.PlantConstantIndicesUnread", "TestTinyRetroPadLoadsAFile"},
	{"cmd/build", "emit.PlantGivenBackConsumed", "TestACallThatGivesATableBackReadsIt"},
	{"cmd/build", "ir.PlantInlinedHeld", "TestASignedQuotientReachingTheWordsEndIsTheTheorys"},
	{"cmd/build", "ir.PlantLentFactFromOperand", "TestABufferWrittenInAnOrderedHost"},
	{"cmd/build", "emit.PlantNoHostSegment", "TestASegmentAtAHostThatWritesIt"},
}

// witnessEnv is the environment of a witness's run: the fault on, and the whole witness run, the check's schedule not
// inherited: its faults (ORO_FAULTS, ORO_FAULT_FILES, planted.Due) and its sampling (ORO_PROPERTY=sample, ir's inSample).
// Inherited, a witness skipped what its fault breaks and passed for that.
func witnessEnv(plant string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "ORO_FAULTS=") && !strings.HasPrefix(kv, "ORO_FAULT_FILES=") && !strings.HasPrefix(kv, "ORO_PLANTS=") &&
			!strings.HasPrefix(kv, "ORO_PROPERTY=") {
			env = append(env, kv)
		}
	}
	return append(env, "ORO_PLANTS="+plant)
}

func TestEachFaultFailsItsWitness(t *testing.T) {
	if os.Getenv("ORO_PLANTS") != "" {
		t.Skip("a witness's own run")
	}
	if testing.Short() {
		t.Skip("runs each witness again in a process of its own")
	}
	if !planted.Due(t) {
		return
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 2)
	for _, w := range witnesses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			cmd := exec.Command("go", "test", "-count=1", "-run", "^"+w.test+"$", "./"+w.dir)
			cmd.Dir = "../.."
			cmd.Env = witnessEnv(w.plant)
			out, err := cmd.CombinedOutput()
			switch {
			case err == nil:
				t.Errorf("%s passes with %s on: the fault is witnessed by nothing", w.test, w.plant)
			case !strings.Contains(string(out), "--- FAIL: "+w.test):
				t.Errorf("%s with %s on did not fail by its own test: %.300s", w.test, w.plant, out)
			}
		}()
	}
	wg.Wait()
}
