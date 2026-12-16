package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"oroboros/eval"
	"oroboros/ir"
)

// THE WINDOWS JSON TREE'S SCAN, THE OLD COMPILER'S LOOP AGAIN (treeshape-2026-12-03, assessment-2026-12-03 §5 item 3). The
// evaluator's parser was 1.10× the old compiler's on windows, and its loop over the bytes ran three loop-invariant tests and a
// two-stage dispatch per byte. Two laws give back the old compiler's loop, instruction for instruction after clang -O2:
//   - A CASE OF A CASE STAYS TOGETHER (ir/outline.go's chosenAfter): `space?`, a block whose truth value its region then chooses
//     by, is no function, so its disjunction's arms reach the choice's own and LLVM makes one switch of every byte's tests;
//   - A RELEASE EVERY EXIT OF A LOOP MAKES IS THE LOOP'S CONTINUATION'S (ir/release.go's joinExitReleases): the stack's table,
//     released in each of the four exits with an inlined `lang.release` of its own, is carried out and released once, so the
//     exits' arms merge and their invariant tests leave the loop.
//
// Each fault puts its form back: `space?` a function again, and four releases in the measured parser.
func TestTheTreesScanIsOneSwitch(t *testing.T) {
	// the stack's release is the law's subject: in the frame it would have none (ADR 0241)
	ir.PlantNoFrames = true
	defer func() { ir.PlantNoFrames = false }()
	gen := func() string {
		out := filepath.Join(t.TempDir(), "o.ll")
		if err := run("../../targets", filepath.Join("..", "..", "examples", "json", "tree.oro"), "windows", out, "tree", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	predicate := regexp.MustCompile(`(?m)^define[^\n]*@"space\?`)
	// the measured parser is the one tree_measure calls: its releases, counted in its body
	releases := func(text string) int {
		m := regexp.MustCompile(`call ptr @"(parse~[0-9a-f]+)"`).FindStringSubmatch(text[strings.Index(text, "@tree_measure("):])
		if m == nil {
			t.Fatal("tree_measure calls no parse")
		}
		at := strings.Index(text, `@"`+m[1]+`"(`)
		body := text[at:]
		body = body[:strings.Index(body, "\n}\n")]
		return strings.Count(body, `call i64 @"lang.release~`)
	}
	text := gen()
	if predicate.MatchString(text) {
		t.Errorf("space? is a function: its truth value is materialized and tested again by its caller")
	}
	if n := releases(text); n != 1 {
		t.Errorf("the measured parser releases %d times, where its loop's exits share one release", n)
	}

	ir.PlantCaseOfCaseOutlined = true
	if !predicate.MatchString(gen()) {
		t.Errorf("PlantCaseOfCaseOutlined: space? is still no function, so this test cannot see the fault")
	}
	ir.PlantCaseOfCaseOutlined = false
	// AND A PREDICATE IS NO KEPT DEFINITION WHERE ITS CALLER CHOOSES BY IT (ADR 0214): the same case of a case, made before the
	// outliner, by the factoring
	eval.PlantPredicateKept = true
	if !predicate.MatchString(gen()) {
		t.Errorf("PlantPredicateKept: space? is still no function, so this test cannot see the fault")
	}
	eval.PlantPredicateKept = false
	ir.PlantReleasePerExit = true
	if n := releases(gen()); n != 4 {
		t.Errorf("PlantReleasePerExit: the measured parser releases %d times, not its four exits' four", n)
	}
	ir.PlantReleasePerExit = false
}
