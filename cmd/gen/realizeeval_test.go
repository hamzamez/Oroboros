package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE REALIZATIONS BY THE EVALUATOR (step 5(e2), realgap-2026-12-06; the only way since step 4a deleted the reducer's): laws the
// staged realizations need, each kept in the path and seen here.
//   - V's algebra on a table made by a rule (ir/strpred.go's tableRule): a copy of x is x and the concatenation of x and y is
//     x·y, so lang.cat's and lang.text_v's str.text owes nothing it cannot prove; crc32 on windows prints through both.
//     PlantTableRulesOpaque reads such a table as an atom of V, and the realization is refused.
//   - A theory's instance hands a lent buffer back live (eval/entry.go's results): a string map's insert writes its cells,
//     which the plan goes on writing. PlantTheoryBufferFrozen freezes it, and words on windows stores into a frozen table (W7).
//   - A realization's parameter's set is assumed inside (ir/assumed.go, ADR 0028), and stated where it is substituted:
//     `decimal` of a value on fixed limbs copies its digits by `ascii_of`, whose size `98 - top` is bounded by lo's set at
//     the site. PlantParamSetsUnassumed states none, and the copy's size is unbounded (the fixed limbs' five differential
//     cases, assessment-2026-12-06 §4).
func TestTheRealizationsByTheEvaluator(t *testing.T) {
	planted.Beside(t)
	read := func(p string) map[string]string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]string{"p.oro": string(b)}
	}
	crc, words := read("../../examples/hash/crc32.oro"), read("../../examples/map/words.oro")
	limbs := map[string]string{"p.oro": `use io

fn fact(n ∈ 0..50) (0..2^300) {
    loop acc = 1, i = 2 { i > n -> acc; else -> again(acc * i, i + 1) }
}

fn run(n) { decimal(fact(n)) }

export fn main() {
    io.print_line(run(10))
    io.print_line(run(50))
}
`}
	for name, src := range map[string]map[string]string{"crc32": crc, "words": words, "limbs": limbs} {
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
	// and with no last stop at the guards (notationname-2026-12-20), nor rounds of its own (walls-2026-12-25), nor what an earlier decision found of the loop (decidedonce-2026-12-26), each of which bounds the argument's operation without its set
	ir.PlantParamSetsUnassumed, ir.PlantGuardsNotLast, ir.PlantRoundsOfTheLoop, ir.PlantTextsEndOpen = true, true, true, true
	_, err = surfaceGen(t, "windows", limbs)
	ir.PlantParamSetsUnassumed, ir.PlantGuardsNotLast, ir.PlantRoundsOfTheLoop, ir.PlantTextsEndOpen = false, false, false, false
	// the argument unbounded: refused at the copy's size under -checked (cmd/build), at an operation on it here
	if err == nil || !strings.Contains(err.Error(), "size") && !strings.Contains(err.Error(), "inside the word") {
		t.Errorf("PlantParamSetsUnassumed: limbs %v; want the copy's size, or an operation on the argument, unbounded", err)
	}
	eval.PlantTheoryBufferFrozen = true
	_, err = surfaceGen(t, "windows", words)
	eval.PlantTheoryBufferFrozen = false
	if err == nil || !strings.Contains(err.Error(), "W7") {
		t.Errorf("PlantTheoryBufferFrozen: words %v; want a store into a frozen table (W7)", err)
	}
}
