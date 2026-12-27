package ir_test

// THE EVALUATOR IS LINKED INTO ir'S TESTS (step 4a, reducerdel-2026-12-06): a theory's instance and a realization's term are
// staged by the evaluator alone (ir.StageEntry), which imports ir and so cannot be imported by it. An external test file may,
// and it is linked into the one test binary, so eval's init registers its staging for ir's internal tests as for a program.

import (
	"os"
	"path/filepath"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

func init() {
	ir.DomainsUnowed = func(on bool) {
		eval.PlantDomainUnowed = false
		if on {
			eval.PlantDomainUnowed = true
		}
	}
	ir.BodiesApart = func(from int) (was int) {
		was, eval.CloseFrom = eval.CloseFrom, from
		return was
	}
	// a program through the whole compiler, for a test that watches what is done inside it (factrun_test.go)
	ir.CompileWhole = func(path, target string) error {
		layers, err := emit.SearchPath(path, "../targets")
		if err != nil {
			return err
		}
		libs := []string{filepath.Dir(path), "../lib"}
		tg, err := emit.LoadTargetOf(path, target, layers, libs)
		if err != nil {
			return err
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		forms, err := core.ReadCompiled(string(text), path, nil)
		if err != nil {
			return err
		}
		r, err := core.LoadResolved(forms, core.SearchPath(libs), tg)
		if err != nil {
			return err
		}
		_, err = eval.Compile(tg, r, "t", false, func(string) {})
		return err
	}
}
