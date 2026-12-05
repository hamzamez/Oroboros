package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/eval"
	"oroboros/ir"
	"oroboros/planted"
)

// THE REALIZATIONS BY THE EVALUATOR (step 5(e2), behind ir.RealizeByEvaluator until ADR 0207's gate holds of it): two laws the
// staged realizations need, each kept in the default path and seen here with the switch on.
//   - V's algebra on a table made by a rule (ir/strpred.go's tableRule): a copy of x is x and the concatenation of x and y is
//     x·y, so lang.cat's and lang.text_v's str.text owes nothing it cannot prove; crc32 on windows prints through both.
//     PlantTableRulesOpaque reads such a table as an atom of V, and the realization is refused.
//   - A theory's instance hands a lent buffer back live (eval/entry.go's results): a string map's insert writes its cells,
//     which the plan goes on writing. PlantTheoryBufferFrozen freezes it, and words on windows stores into a frozen table (W7).
func TestTheRealizationsByTheEvaluator(t *testing.T) {
	prev := ir.RealizeByEvaluator
	ir.RealizeByEvaluator = true
	defer func() { ir.RealizeByEvaluator = prev }()
	read := func(p string) map[string]string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]string{"p.oro": string(b)}
	}
	crc, words := read("../../examples/hash/crc32.oro"), read("../../examples/map/words.oro")
	for name, src := range map[string]map[string]string{"crc32": crc, "words": words} {
		if _, err := surfaceGen(t, "windows", src); err != nil {
			t.Errorf("%s on windows with the realizations by the evaluator: %v", name, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTableRulesOpaque = true
	_, err := surfaceGen(t, "windows", crc)
	ir.PlantTableRulesOpaque = false
	if err == nil || !strings.Contains(err.Error(), "utf8_valid") {
		t.Errorf("PlantTableRulesOpaque: crc32 %v; want str.text's utf8_valid not to follow", err)
	}
	eval.PlantTheoryBufferFrozen = true
	_, err = surfaceGen(t, "windows", words)
	eval.PlantTheoryBufferFrozen = false
	if err == nil || !strings.Contains(err.Error(), "W7") {
		t.Errorf("PlantTheoryBufferFrozen: words %v; want a store into a frozen table (W7)", err)
	}
}
