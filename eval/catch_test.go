package eval_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// catchesAlone are the functions that catch a panic and put nothing back, each with why nothing that held can go on.
var catchesAlone = map[string]string{
	"bodyOf":          "its evaluator is this body's own, and goes with it",
	"atUnknowns":      "its evaluator is this definition's own",
	"Kinds":           "its evaluator is this question's own",
	"Claims":          "its evaluators are the claims' own",
	"claimRefused":    "its evaluator is this claim's own",
	"provenFreely":    "its evaluator is the member's at texts",
	"uncalledAtTexts": "its evaluator is made for the one question",
	"followsFrom":     "its evaluators are the proof's own",
	"stages":          "its evaluator is this definition's own",
	"entry":           "its evaluator is this entry's own",
	"keeping":         "its evaluator is the function's the host keeps",
	"proveLogic":      "each lemma's evaluator is its own",
	"each":            "it runs a definition's decision, whose evaluator is its own",
	"others":          "the program is refused already, and nothing is staged after it",
	"spec":            "it panics again",
	"ruled":           "it panics again",
	"call":            "it panics again",
	"asMember":        "it panics again",
}

// uncaught gives the functions of a file's text that catch a panic, are not of alone, and put back neither all that held (ev.back) nor the evaluator whole, and those of alone it meets.
func uncaught(text string, alone map[string]string, met map[string]bool) (bad []string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	for _, f := range regexp.MustCompile(`(?m)^func (?:\([^)]*\) )?(\w+)(?:.*\}$|(?s:.*?)^\})`).FindAllStringSubmatch(text, -1) {
		if !strings.Contains(f[0], "recover()") {
			continue
		}
		if alone[f[1]] != "" {
			met[f[1]] = true
		} else if !strings.Contains(f[0], "e.back(held)") && !strings.Contains(f[0], "*e = was") {
			bad = append(bad, f[1])
		}
	}
	return bad
}

// WHO CATCHES A PART GIVEN UP PUTS BACK ALL THAT HELD WHILE IT WAS STAGED (ev.during): a list of its own missed one, and what was staged next was believed (wrong-answers.md, 2026-12-27). A new catch is of
// this test's asking: it puts all back, or says why nothing can go on.
func TestEveryCatchPutsBackWhatHeld(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	met, n := map[string]bool{}, 0
	for _, p := range files {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		n += strings.Count(string(b), "recover()")
		for _, f := range uncaught(string(b), catchesAlone, met) {
			t.Errorf("eval/%s: %s catches a panic and does not put back what held while the part was staged: e.back(held), of `held := e.during` taken before it (eval.go, during)", p, f)
		}
	}
	for f := range catchesAlone {
		if !met[f] {
			t.Errorf("%s is said to catch a panic by itself, and catches none: take it out of catchesAlone", f)
		}
	}
	if n < 20 {
		t.Errorf("%d catches read, where there were 23: the reading has lost them", n)
	}
	// and one that puts back a list of its own is seen
	if bad := uncaught("func (e *ev) tries() {\n\tdefer func() {\n\t\tif recover() != nil {\n\t\t\te.depth = 0\n\t\t}\n\t}()\n}\n", catchesAlone, map[string]bool{}); len(bad) != 1 || bad[0] != "tries" {
		t.Errorf("a catch with a list of its own: %v, want it named", bad)
	}
}
