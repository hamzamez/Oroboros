package ir

import (
	"fmt"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// A CALLEE'S POSTCONDITION REPLACED IS SEEN. Keep (keep.go) registers a kept
// definition and then states its postcondition, and its retry replaces one
// definition by another of the same name: the target's declarations change and
// their number does not. One function calling `test.h` is analysed before and
// after its `ensure` goes from result <= 9 to result <= 1000.
func TestACalleesPostconditionReplacedIsSeen(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	b.WriteString("(ir 1 (target windows) (stage A) (ops const call yield) (func g (params (%0 int)) (results int) (region\n")
	for i := 1; i <= analysisMemoMinValues+10; i++ {
		fmt.Fprintf(&b, "(val (%%%d int) (const %d))\n", i, i)
	}
	r := analysisMemoMinValues + 11
	fmt.Fprintf(&b, "(val (%%%d int) (call test.h %%0))\n(yield %%%d))))\n", r, r)
	p, err := Read(b.String())
	if err != nil {
		t.Fatal(err)
	}
	f := p.Funcs[0]
	state := func(hi int64) {
		tg.SetPrim("test.h", emit.Prim{Name: "test.h", Args: []string{"int"}, Names: []string{"x"}, Result: "int",
			Kind: "expr", Pure: true, Program: true,
			Ensures: core.App(core.Name("<="), core.Name("result"), core.Int(hi))})
	}
	analysisMemoOn = true
	defer func() { analysisMemoOn = false; ResetAnalysisMemo() }()
	ResetAnalysisMemo()
	state(9)
	if x := analyse(tg, f)[r].v; x.hi != ei(9) {
		t.Fatalf("result <= 9: the call's fact is %s", show(x))
	}
	state(1000)
	if x := analyse(tg, f)[r].v; x.hi != ei(1000) {
		t.Errorf("the postcondition replaced by result <= 1000: the call's fact is %s", show(x))
	}
	// the witness can fail: every version one key
	PlantAnalysisKeyOneVersion = true
	defer func() { PlantAnalysisKeyOneVersion = false }()
	ResetAnalysisMemo()
	state(9)
	analyse(tg, f)
	state(1000)
	if x := analyse(tg, f)[r].v; x.hi != ei(9) {
		t.Errorf("with the version out of the key the old bound 9 should answer, and the fact is %s", show(x))
	}
}
