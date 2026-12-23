package ir

import (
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
