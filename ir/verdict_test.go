package ir

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A PROOF'S KEY HAS WHAT THE TARGET SAYS OF WHAT THE FUNCTION CALLS (verdict.go): a program's own function, one kept or an arrow's, is no part of the target that was loaded, so what it promises is written in the key itself.
func TestAProofsKeyHasItsCalls(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	f := &Func{Name: "f", Results: []string{"int"}, Types: []string{"int"}, Body: &Region{T: TYield, Args: []V{0}, Stmts: []Stmt{{Op: OCall, Name: "p#own", Res: []V{0}}}}}
	key := func(top int64) string {
		tg.SetPrim("p#own", emit.Prim{Name: "p#own", Result: "int", Program: true, Ensures: core.App(core.Name("<="), core.Name(core.ResultName), core.Int(top))})
		k, ok := proofKey(tg, f, false)
		if !ok {
			t.Fatal("nothing is stored: this test asks nothing")
		}
		return k
	}
	if key(9) != key(9) {
		t.Error("one function of one promise has two keys")
	}
	if key(9) == key(10) {
		t.Error("two promises of what it calls have one key")
	}
	if planted.Due(t) {
		PlantVerdictWithoutHost = true
		defer func() { PlantVerdictWithoutHost = false }()
		if key(9) != key(10) {
			t.Error("with what it calls left out, the two are to have one key")
		}
	}
}

// WHAT A FUNCTION IS KNOWN BY IS IN ITS TEXT, for its proof is stored under it and is run from it (eval's gate). A field of the function, of a statement or of a region held in memory alone says here why no proof rests on it:
// `rows`, the sets of a table's columns, had only to be in memory, and a proof of a narrower set was taken for a wider one's (wrong-answers.md, 2026-12-30).
func TestWhatAProofRestsOnIsInItsText(t *testing.T) {
	t.Parallel()
	written := map[reflect.Type]string{
		reflect.TypeFor[Func]():   "Name Params Results Body rows Types Callback Internal pure Long final",
		reflect.TypeFor[Stmt]():   "Op Mode Name Lit Type Args Res Sub Scoped Via Halts Digit Claim Store",
		reflect.TypeFor[Region](): "Params Pis Stmts T Args Cond Then Else",
	}
	apart := map[reflect.Type]map[string]string{
		reflect.TypeFor[Func](): {
			"unasked makes onRung holds words made fusedMasks assumes facts taken exactDemand saidNew keyStride exactResults undecided origin predictedE ResultTok never last remembers bodies tag carries numTables same": "found of the function after it is proven, or by the proof itself of what the text says",
			"ParamNames Unjoined Unsaid Within Every spared": "for the words of a refusal",
			"Unrun Process ranNodes marks elemMarks claims":  "asked of the function whether its proof is stored or not",
			"EndsAsked":     "a question not put again: a loop in it is left unproven, which no proof rests on",
			"born nameless": "made by naming the states of the statements, which are in the text (statename.go)",
			"copies":        "its own statements again, each with its call",
			"unstated":      "the results are in the text, and how they are kept is chosen after the proof",
		},
		reflect.TypeFor[Stmt](): {
			"Binder Src Of Wrote Node Line":                "for the words of a refusal",
			"Realized FromTerm Held HaltsAsked Lemma RawW": "of whether an operation is in the word, which is asked whether the proof is stored or not",
			"Shown heads sized":                            "what a proof found",
			"Answers":                                      "asked apart (CheckCallbackResults)",
			"ForClaim":                                     "a load the text has, which goes where the claims go",
			"At To In":                                     "made by naming the states of the statements, which are in the text (statename.go)",
		},
		reflect.TypeFor[Region](): {
			"Binders": "for the words of a refusal",
			"At":      "made by naming the states of the statements, which are in the text (statename.go)",
		},
	}
	for ty, w := range written {
		said := map[string]bool{}
		for _, n := range strings.Fields(w) {
			said[n] = true
		}
		for ns := range apart[ty] {
			for _, n := range strings.Fields(ns) {
				if said[n] {
					t.Errorf("%s.%s is said twice", ty.Name(), n)
				}
				said[n] = true
			}
		}
		for i := range ty.NumField() {
			if n := ty.Field(i).Name; !said[n] {
				t.Errorf("%s.%s is held, and nothing says whether a proof rests on it: write it in the text (print.go, read.go), or say here why none does", ty.Name(), n)
			} else {
				delete(said, n)
			}
		}
		for n := range said {
			t.Errorf("%s has no %s", ty.Name(), n)
		}
	}
	// the columns' sets are read back, and are no part of what a printer reads
	f := &Func{Name: "f", Params: []V{0}, Results: []string{"int"}, Types: []string{"array int", "int"}, rows: map[V][]string{0: {"int 0 +inf", "int"}},
		Body: &Region{T: TYield, Args: []V{1}, Stmts: []Stmt{{Op: OLen, Args: []V{0}, Res: []V{1}}}}}
	text := Print(&Program{Target: "go", Stage: StageA, Funcs: []*Func{f}})
	p, err := Read(text)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "(rows (%0 (int 0 +inf) int))") || !slices.Equal(p.Funcs[0].Columns(0), f.rows[0]) || Print(p) != text {
		t.Errorf("the columns' sets are not read back as they were written:\n%s", text)
	}
	if strings.Contains(Print(&Program{Target: "go", Stage: StageP, Funcs: []*Func{f}}), "rows") {
		t.Error("a printer is given the columns' sets, which it has no use for")
	}
}
