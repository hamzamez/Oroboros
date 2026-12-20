package ir

import (
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

// A LENGTH IS MADE AGAIN IN A BLOCK ONLY WHERE ITS TABLE LIVES THERE (outline.go's shape): on LLVM `len t` reads t's storage,
// which a release before the block may have freed, so the outliner hands the block the length, not the table, where t is not
// free in it as written. cmd/build's TestALengthIsNotReadAfterItsTable saw it on words' tale, whose compile no longer puts
// a length of a released table free in a block since the realizations are the evaluator's (realgap-2026-12-06); this is the
// rule on its own text. PLANTED: PlantLenCopiedFree makes the length again inside, and the block's function takes the table.
func TestALengthIsMadeAgainOnlyWhereItsTableLives(t *testing.T) {
	const text = `(ir 1
  (target windows)
  (stage P)
  (ops add len require yield)
  (func t-f (params (%0 (array int))) (results int)
    (region
      (val (%1 int) (len %0))
      (do (require name "#def:x" (claim assumed true)))
      (val (%2 int) (add exact %1 %1))
      (val (%3 int) (add exact %2 %1))
      (val (%4 int) (add exact %3 %2))
      (do (require name "#def:" (claim assumed true)))
      (yield %4))))
`
	tg, err := emit.LoadTargetLayers("windows", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	outlined := func() (lens int, tables int) {
		p, err := Read(text)
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		f.final = true
		regOf(tg).blocked = append(regOf(tg).blocked, f)
		made, err := Outline(tg, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(made) != 1 {
			t.Fatalf("%d functions made, want the block's one", len(made))
		}
		g := made[0]
		g.Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if s.Op == OLen {
					lens++
				}
			}
		})
		for _, p := range g.Params {
			if isSized(g.Types[p]) {
				tables++
			}
		}
		return lens, tables
	}
	if lens, tables := outlined(); lens != 0 || tables != 0 {
		t.Errorf("the block reads the length of a table it does not hold: %d len, %d table parameter(s); want the length handed in", lens, tables)
	}
	PlantLenCopiedFree = true
	defer func() { PlantLenCopiedFree = false }()
	if lens, _ := outlined(); lens == 0 {
		t.Error("PlantLenCopiedFree: the length should be made again inside the block, so the test can see the rule")
	}
}
