package build

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A PLANTED FAULT IS WITNESSED WHEN ITS WITNESS, RUN WITH THE FAULT ON, FAILS (witnesses-2026-12-10: 39 faults guarded code a
// compile runs and no test switched on, most since step 5(e1) deleted the paths their tests flipped them on). A test cannot see
// another fail in its own process without failing itself, so each witness is run again in a process of its own, its fault set
// through ORO_PLANTS, which its package's TestMain applies as cmd/gen does; it must fail, and by its own test. The runs are
// here, in a package Go's test cache does not answer: ir and cmd/gen are traced, and start no process (TestATracedPackageStartsNoReader).
func TestMain(m *testing.M) {
	core.PlantsFromEnv()
	code := m.Run()
	if oroBuilt != "" {
		os.RemoveAll(filepath.Dir(oroBuilt)) // the compiler oroExe built for every test of the run
	}
	os.Exit(code)
}

// witnesses are faults whose witness is a whole test: each with the test that fails under it, and its package's directory.
var witnesses = []struct{ dir, plant, test string }{
	{"ir", "ir.PlantFillLenApart", "TestTheWrittenPrefixTheorem"},
	{"cmd/gen", "emit.PlantEntryTableIsWords", "TestAParameterTableIsTheHostsIntegers"},
	{"cmd/gen", "emit.PlantNoTelescopeHull", "TestATelescopeIsASeparation"},
	{"cmd/gen", "ir.PlantPairResultAnySet", "TestAnEntryPointsResultIsItsDeclaredSets"},
	{"cmd/gen", "emit.PlantVariantNoSet", "TestAClaimOverASumIsItsCases"},
	{"cmd/gen", "ir.PlantConstantIndicesUnread", "TestEveryConstantIsTried"},
	{"cmd/build", "emit.PlantGivenBackConsumed", "TestACallThatGivesATableBackReadsIt"},
	{"cmd/build", "ir.PlantInlinedHeld", "TestASignedQuotientReachingTheWordsEndIsTheTheorys"},
	{"cmd/build", "ir.PlantLentFactFromOperand", "TestABufferWrittenInAnOrderedHost"},
	{"cmd/build", "emit.PlantNoHostSegment", "TestASegmentAtAHostThatWritesIt"},
	// the census recorded these five as passing with their fault on, by bare names ORO_PLANTS skipped (readers-2026-12-10)
	{"cmd/build", "ir.PlantPathSpelled", "TestTwoPathsAreTwoSymbols"},
	{"cmd/build", "eval.PlantSpecInInvariant", "TestAWindowProcedureReadsWhatItIsLent"},
	{"cmd/build", "eval.PlantSumComponentWhole", "TestAnEnsureNamesAComponent"},
	{"cmd/build", "emit.PlantTablesUnwritten", "TestATableACallMayWrite"},
	{"cmd/build", "ir.PlantUConstantSupply,ir.PlantRungForgets", "TestTheSignedReadingOfAnUnsignedWordCompiles"},
	// found by switching every weakening fault on at once in a full check (owedsweep-2026-12-10)
	{"cmd/build", "ir.PlantCallbackTableUnfixed", "TestACallbacksTableIsABoundary"},
	{"cmd/gen", "emit.PlantNoLenBound", "TestATablesElementIsAWord"},
	{"cmd/gen", "ir.PlantBoundaryClassFree", "TestAResultTablesFaults"},
	// and by switching every unsound one on at once (owedsweep-2026-12-10)
	{"cmd/build", "ir.PlantOneVersion", "TestABufferHoldingACStringIsOne"},
	{"cmd/build", "ir.PlantCallCheckUnread", "TestTheLimbRenderIsTheHostsNumeral"},
	{"eval", "eval.PlantHandedOnUsed", "TestAGuardOwesARemainderAndAPureCallGivesBack"},
}

// witnessEnv is the environment of a witness's run: the fault on, and the whole witness run, the check's schedule not
// inherited: its faults (ORO_FAULTS, ORO_FAULT_FILES, planted.Due) and its sampling (ORO_PROPERTY=sample, ir's inSample).
// Inherited, a witness skipped what its fault breaks and passed for that.
func witnessEnv(plant string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "ORO_FAULTS=") && !strings.HasPrefix(kv, "ORO_FAULT_FILES=") && !strings.HasPrefix(kv, "ORO_PLANTS=") &&
			!strings.HasPrefix(kv, "ORO_PROPERTY=") && !strings.HasPrefix(kv, "ORO_CHANGED=") {
			env = append(env, kv)
		}
	}
	return append(env, "ORO_PLANTS="+plant)
}

func TestEachFaultFailsItsWitness(t *testing.T) {
	planted.Beside(t)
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
			cmd.Env = append(witnessEnv(w.plant), planted.ReadsBy(t))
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

// corpusWitnesses are faults whose witness is a program of the corpus (the check's emission step): with the fault on, gen
// refuses it or emits another text than this tree does with it off. Found
// by sweeping the emission step under each fault (witnesses-2026-12-10), and each fault over the compiles that reach its
// code (readers-2026-12-10).
var corpusWitnesses = []struct {
	plant, src, target, emitted string
	checked                     bool // compiled -checked, as the baseline compiles it (a differential case)
}{
	{"ir.PlantJoinMovesTwice", "examples/big/fact.oro", "windows", "examples_big_fact.windows.ll", false},
	{"ir.PlantCStmtUUnconverted", "examples/big/fib.oro", "windows", "examples_big_fib.windows.ll", false},
	{"ir.PlantClaimAtRunTime", "gauntlet/differential/cases/big-divmod.oro", "browser", "gauntlet_differential_cases_big-divmod.browser.mjs", true},
	{"ir.PlantElementTop", "examples/map/collatz.oro", "windows", "examples_map_collatz.windows.ll", false},
	{"ir.PlantLemmaNoThreshold", "gauntlet/differential/cases/pow-big.oro", "browser", "gauntlet_differential_cases_pow-big.browser.mjs", true},
	{"emit.PlantObserverFault", "examples/big/popcount.oro", "windows", "examples_big_popcount.windows.ll", false},
	{"ir.PlantPowBoundClipped", "gauntlet/differential/cases/pow-big.oro", "browser", "gauntlet_differential_cases_pow-big.browser.mjs", true},
	{"core.PlantProjectionAsImport", "examples/native/find-win.oro", "windows", "examples_native_find-win.windows.ll", false},
	{"emit.PlantProvidesOwnNameOnly", "examples/big/popcount.oro", "browser", "examples_big_popcount.browser.mjs", false},
	{"ir.PlantReuseSize", "examples/big/pair.oro", "windows", "examples_big_pair.windows.ll", false},
	{"core.PlantSetFnUnfolded", "examples/logic/merge.oro", "browser", "examples_logic_merge.browser.mjs", false},
	{"core.PlantSetFnsUnimported", "examples/logic/merge.oro", "browser", "examples_logic_merge.browser.mjs", false},
	{"core.PlantSigAliasUnresolved", "examples/hash/crc32.oro", "windows", "examples_hash_crc32.windows.ll", false},
	{"ir.PlantSignFault", "gauntlet/differential/cases/big-sign.oro", "windows", "gauntlet_differential_cases_big-sign.windows.ll", true},
	{"ir.PlantStaticNumeralEscapes", "gauntlet/differential/cases/big-bits.oro", "windows", "gauntlet_differential_cases_big-bits.windows.ll", true},
	{"ir.PlantStructCellArmsUnread", "examples/native/find-win.oro", "windows", "examples_native_find-win.windows.ll", false},
	{"ir.PlantTextWidthOfAWord", "examples/logic/eratosthenes.oro", "windows", "examples_logic_eratosthenes.windows.ll", false},
	{"ir.PlantTheoryOrdersKept", "gauntlet/differential/cases/double-word.oro", "go", "gauntlet_differential_cases_double-word.go.go", true},
}

func TestEachFaultChangesItsCorpusWitness(t *testing.T) {
	planted.Beside(t)
	if os.Getenv("ORO_PLANTS") != "" {
		t.Skip("a witness's own run")
	}
	if testing.Short() {
		t.Skip("compiles each witness twice in a process of its own")
	}
	if !planted.Due(t) {
		return
	}
	oro := filepath.Join(t.TempDir(), "oro.exe")
	b := exec.Command("go", "build", "-tags", "tree", "-o", oro, "./cmd/oro")
	b.Dir = "../.."
	if out, err := b.CombinedOutput(); err != nil {
		t.Fatalf("building cmd/oro: %v\n%s", err, out)
	}
	// EACH COMPILE IS A PROCESS OF ITS OWN, two at a time, for the memory the check gives a test, and a program two faults share is compiled without one once
	slots := make(chan struct{}, 2)
	gen := func(src, target string, checked bool, plant, out string) ([]byte, error) {
		slots <- struct{}{}
		defer func() { <-slots }()
		args := []string{"gen", "-root=.", "-target=" + target, "-o", out}
		if checked {
			args = append(args, "-checked")
		}
		cmd := exec.Command(oro, append(args, src)...)
		cmd.Dir = "../.."
		cmd.Env = append(witnessEnv(plant), planted.ReadsBy(t))
		if b, err := cmd.CombinedOutput(); err != nil {
			return b, err
		}
		return os.ReadFile(out)
	}
	type program struct {
		src, target, emitted string
		checked              bool
	}
	type text struct {
		once sync.Once
		b    []byte
		err  error
	}
	clean := map[program]*text{}
	for _, w := range corpusWitnesses {
		clean[program{w.src, w.target, w.emitted, w.checked}] = &text{}
	}
	dir := t.TempDir()
	var all sync.WaitGroup
	for i, w := range corpusWitnesses {
		all.Add(1)
		go func() {
			defer all.Done()
			at := func(kind string) string { return filepath.Join(dir, fmt.Sprintf("%s%d", kind, i), w.emitted) }
			for _, k := range []string{"clean", "fault"} {
				if err := os.MkdirAll(filepath.Dir(at(k)), 0o755); err != nil {
					t.Error(err)
					return
				}
			}
			// the program's text is what this tree gives without the fault: whether that is the baseline is the emission step's to judge, and a tree whose accept is being asked has
			// another (numerals-2026-12-12)
			c := clean[program{w.src, w.target, w.emitted, w.checked}]
			c.once.Do(func() { c.b, c.err = gen(w.src, w.target, w.checked, "", at("clean")) })
			if c.err != nil {
				t.Errorf("%s on %s without the fault: %v\n%s", w.src, w.target, c.err, c.b)
				return
			}
			if got, err := gen(w.src, w.target, w.checked, w.plant, at("fault")); err == nil && bytes.Equal(got, c.b) {
				t.Errorf("%s on %s with %s on is its text without it: the fault is witnessed by nothing", w.src, w.target, w.plant)
			}
		}()
	}
	all.Wait()
}
