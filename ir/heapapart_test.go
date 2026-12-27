package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// BodiesApart sets how many statements a program has for its definitions' bodies to be compiled once, and answers what it was (evallink_test.go).
var BodiesApart func(from int) (was int)

// armsAnswered are functions whose arms answer what is made there beside what is nobody's, and each one's use.
var armsAnswered = [][3]string{
	{"Option(String)", `if z == 0 { 'none } else { 'some(grown(n)) }`, `case X { 'some(s) -> len(utf8_encode(s)); 'none -> 1 }`},
	{"String", `if z == 0 { "none" } else { grown(n) }`, `len(utf8_encode(X))`},
	{"(String, String)", `if z == 0 { ("", grown(n + 1)) } else { (grown(n), "b") }`, `{ (s, t) = X; len(utf8_encode(s)) + len(utf8_encode(t)) }`},
	{"Option(Array(0..2^40))", `if z == 0 { 'none } else { 'some(array { k * n : k ∈ 0..n }) }`, `case X { 'some(t) -> t[0] + len(t); 'none -> 1 }`},
	{"Array(0..2^40)", `if z == 0 { array { 1, 2, 3 } } else { array { k * n : k ∈ 0..n } }`, `len(X)`},
	{"(Bool, Array(0..2^40), Option(String))", `if z == 0 { (true, array { k : k ∈ 0..n }, 'none) } else { (false, array { 7 }, 'some(grown(n))) }`,
		`{ (b, t, o) = X; len(t) + (case o { 'some(s) -> len(utf8_encode(s)); 'none -> 1 }) }`},
	{"Array(0..2^40)", `{ t = array { k * n : k ∈ 0..n }; u = array { k + n : k ∈ 0..n + 1 }; if z == 0 { t } else { u } }`, `len(X)`},
	{"String", `{ s = grown(n); if z == 0 { s ++ "." } else { s } }`, `len(utf8_encode(X))`},
}

// runApart runs one form with storage, every body apart.
func runApart(t *testing.T, form [3]string) ownedRuns {
	t.Helper()
	src := `fn grown(n ∈ 0..1000) (String) { loop i = 0, s = "" { i >= n -> s; else -> again(i + 1, s ++ "ab") } }
fn made(n ∈ 0..100) (` + form[0] + `) { z = loop j = 0 { j >= n % 3 -> j; else -> again(j + 1) }; ` + form[1] + ` }
export fn f(n ∈ 0..9) (Int) { loop i = 0, k = 0 { i >= 4 -> k; else -> { d = ` + strings.ReplaceAll(form[2], "X", "made(n + i)") + `; again(i + 1, if d > 0 { k + 1 } else { k }) } } }
`
	o, err := ownedOf(t, program(t, src), [][]cval{ints(0), ints(1), ints(5)}, nil)
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	return o
}

// Each made has a loop, or it would be staged where it is called.
//
// WHAT A BODY COMPILED ONCE MAKES IS GIVEN BACK ONCE, AND BY ITS CALLER. The run with storage (heaprun_test.go) on a program whose definitions' bodies are apart: until now it ran programs compiled whole, and two faults of
// storage between a body and its caller were seen only where a program was built and run (closedwin-2026-12-27).
func TestWhatABodyApartMakesIsGivenBackOnce(t *testing.T) {
	defer BodiesApart(BodiesApart(1))
	run := func(form [3]string) ownedRuns { return runApart(t, form) }
	apart := 0
	for _, form := range armsAnswered {
		o := run(form)
		if len(o.faults) > 0 || len(o.leaks) > 0 || o.runs < 6 { // f and made, three times each, and grown
			t.Errorf("%s: %d runs, ended %v, faults %v, leaks %v", form[1], o.runs, o.ended, o.faults, o.leaks)
		}
		apart += o.runs
	}
	t.Logf("%d runs", apart)
	if !planted.Due(t) {
		return
	}
	PlantAnsweredLiteralKept = true
	defer func() { PlantAnsweredLiteralKept = false }()
	if o := run(armsAnswered[0]); len(o.leaks) == 0 {
		t.Errorf("PlantAnsweredLiteralKept: nothing leaks: %d runs, %v", o.runs, o.ended)
	}
}

// wordsAnswered are functions that answer a table of texts, and each one's use: its words its own, a literal's, both, and beside it another text, a part of it or not.
var wordsAnswered = [][3]string{
	{"Array(String)", `FILLw }`, `SUM`},
	{"Array(String)", `if z == 0 { array { "a", "b" } } else { FILLw } }`, `SUM`},
	{"Option(Array(String))", `if z == 0 { 'none } else { FILL'some(w) } }`, `case X { 'none -> 1; 'some(w) -> SUMW }`},
	{"(String, Array(String))", `FILL(grown(3), w) }`, `{ (s, w) = X; len(utf8_encode(s)) + SUMW }`},
	{"(String, Array(String))", `FILLt = alloc(w); (t[0], t) }`, `{ (s, w) = X; SUMW + len(utf8_encode(s)) }`},
	{"String", `FILLt = alloc(w); t[z] ++ "." }`, `len(utf8_encode(X))`},
}

// THE WORDS OF A TABLE A FUNCTION ANSWERS ARE GIVEN BACK WITH IT (answerwords.go): its caller gave back the table and kept each word, for it saw no one put them there.
func TestTheWordsAFunctionAnswersAreGivenBack(t *testing.T) {
	defer BodiesApart(BodiesApart(1))
	written := strings.NewReplacer(
		"FILL", `{ var w := array { "" : _ ∈ 0..z }; loop i = 0 invariant 0 <= i { i > z -> (); else -> { w[i] := grown(i + n); again(i + 1) } }; `,
		"SUMW", `loop j = 0, m = 0 invariant 0 <= j && 0 <= m { j >= len(w) || m > 2^30 -> m; else -> again(j + 1, m + len(utf8_encode(w[j]))) }`,
		"SUM", `{ t = X; loop j = 0, m = 0 invariant 0 <= j && 0 <= m { j >= len(t) || m > 2^30 -> m; else -> again(j + 1, m + len(utf8_encode(t[j]))) } }`)
	run := func(form [3]string) ownedRuns {
		return runApart(t, [3]string{form[0], written.Replace(form[1]), written.Replace(form[2])})
	}
	for _, form := range wordsAnswered {
		if o := run(form); len(o.faults) > 0 || len(o.leaks) > 0 || o.runs < 6 {
			t.Errorf("%s %s: %d runs, ended %v, faults %v, leaks %v", form[0], form[1], o.runs, o.ended, o.faults, o.leaks)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantAnsweredWordsUnsaid = true
	o := run(wordsAnswered[0])
	PlantAnsweredWordsUnsaid = false
	if len(o.leaks) == 0 {
		t.Errorf("PlantAnsweredWordsUnsaid: nothing leaks: %d runs, %v", o.runs, o.ended)
	}
	// a table of the words of one it was given, which its caller has too
	others := [3]string{"others' words", `fn g(t ∈ Array(String), n ∈ 0..1000) (Array(String)) where len(t) == 3 { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; alloc(array { t[k] : k ∈ 0..z }) }`,
		`t = alloc(words(n + i)); u = g(t, n + i); d = (if len(u) > 0 { len(utf8_encode(u[0])) } else { 0 }) + len(utf8_encode(t[1]))`}
	if o = runGiven(t, others); len(o.faults) > 0 || o.runs == 0 {
		t.Errorf("another's words: %d runs, %v, %v", o.runs, o.ended, o.faults)
	}
	PlantAnsweredWordsUnasked = true
	defer func() { PlantAnsweredWordsUnasked = false }()
	if o = runGiven(t, others); len(o.faults) == 0 {
		t.Errorf("PlantAnsweredWordsUnasked: no fault: %d runs, %v, %v", o.runs, o.ended, o.leaks)
	}
}
