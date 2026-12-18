package ir

import (
	"oroboros/planted"
	"path/filepath"
	"reflect"
	"testing"
)

// AN ANALYSIS IS A FUNCTION OF ITS FUNCTION (analysismemo.go): the corpus (the
// gauntlet's native programs on Go and windows, and K(ℕ*)'s add, mul, sub and
// render on windows) compiled with every hit analysed afresh as well, and no
// recorded answer differs from it. Planted: the key without the types and the
// body, so a pass that rewrites the function is answered with the analysis
// before it.
func TestTheAnalysisMemoChangesNoFact(t *testing.T) {
	if inSample() {
		t.Skip("the memo is off (analysisMemoOn), so no compile is answered by it: a run from scratch checks it")
	}
	run := func() (int, int) {
		ResetAnalysisMemo()
		srcs, _ := filepath.Glob(filepath.Join("..", "examples", "native", "*.oro"))
		for _, src := range srcs {
			for _, target := range []string{"go", "windows"} {
				_, _, _ = compilePath(t, src, target, Options{})
			}
		}
		for _, tg := range numeralTargets(t) {
			if tg.Name != "windows" {
				continue
			}
			for _, fn := range []string{"add", "mul", "sub", "render"} {
				if _, err := buildNatCallee(tg, fn, natPrefix+fn); err != nil {
					t.Fatal(err)
				}
			}
		}
		return AnalysisMemoStats()
	}
	analysisMemoOn, PlantAnalysisMemoChecked = true, true
	defer func() { analysisMemoOn, PlantAnalysisMemoChecked = false, false }()
	hits, mism := run()
	if mism != 0 {
		t.Errorf("%d analyses from the table differ from their recomputation", mism)
	}
	if hits == 0 {
		t.Fatal("no analysis was answered by the table, so the comparison cannot see it")
	}
	t.Logf("%d analyses answered by the table, every one equal to its recomputation", hits)
	if planted.Due(t) {
		PlantAnalysisKeyNoBody = true
		_, mism = run()
		PlantAnalysisKeyNoBody = false
		if mism == 0 {
			t.Error("with the types and the body out of the key, some analysis should differ, so the witness can fail")
		}
		t.Logf("with the types and the body out of the key: %d analyses differ", mism)
	}
}

// THE KEY HASHES EVERY FIELD (analysismemo.go's irHash): a field added to a
// region, a π-parameter or a statement is hashed, or this count fails and says
// so; Func's fields are pinned, the analysis reading its parameters, types and
// body.
func TestTheAnalysisKeyHashesEveryField(t *testing.T) {
	for _, c := range []struct {
		v    any
		n    int
		what string
	}{
		{Stmt{}, 24, "Stmt: Shown is what a proven claim says of a call, read where its body is put (assumed.go) and by no analysis; irHash.stmt; Binder is the source name a normal form reads back (ADR 0212), Node the application a statement is an instance of (ADR 0214), and Halts the decision's verdict on a loop, its output, read by the pruner after the count: no analysis reads them"},
		{Region{}, 9, "Region: irHash.region; Binders are its parameters' source names, a normal form's (ADR 0212), which no analysis reads"},
		{Pi{}, 5, "Region's π: irHash.region"},
		{Func{}, 29, "Func: ranNodes are the loops a closed run ran, counted after every analysis (closed.go); Long is what the final text says of lengths, written after every analysis (long.go); claims counts what the function owes and assumes are a library step's sets (fit.go), neither read by an analysis; analysisKey hashes Name, Params, Results, Types and Body, the parts the analysis reads; ParamNames are the program's names for a refusal's known: line, which no analysis reads; final and same are Outline's, after it; keyStride is RealizeMaps', read by the release pass, after the analysis; Internal is the LLVM printer's, which no analysis reads; origin is RhoTrace's, a measurement's; predictedE is the rung's input's prediction, read by D_A and the rung, never by the analysis; taken is the decision's count, which the analysis does not read; Unrun is a lemma's proof's, read by endsUnrun after the decision; numTables is the rung's, read by the release pass (ownnum.go); fusedMasks is Fuse's memory of the masks it wrote, read by a later Fuse alone"},
	} {
		if got := reflect.TypeOf(c.v).NumField(); got != c.n {
			t.Errorf("%s has %d fields where the key was written for %d: hash the new one (%s)", reflect.TypeOf(c.v).Name(), got, c.n, c.what)
		}
	}
}
