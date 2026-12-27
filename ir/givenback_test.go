package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// givenBack are definitions that answer what they were given, or a part of it, in some arm or in all, once and twice; and a call of each whose own text or table ends before the answer is read, with another made in between.
var givenBack = [][3]string{
	{"text", `fn g(s ∈ String, n ∈ 0..1000) (String) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; if z == 0 { s } else { s ++ "." } }`, `s = grown(i + 1); u = g(s, n + i); v = grown(i + 1); d = len(utf8_encode(u)) + len(utf8_encode(v))`},
	{"text only", `fn g(s ∈ String, n ∈ 0..1000) (String) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; s }`, `s = grown(i + 1); u = g(s, n + i); v = grown(i + 1); d = len(utf8_encode(u)) + len(utf8_encode(v))`},
	{"one of two", `fn g(s ∈ String, r ∈ String, n ∈ 0..1000) (String) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; if z == 0 { s } else { r } }`, `s = grown(i + 1); r = grown(i + 2); u = g(s, r, n + i); v = grown(i + 1); d = len(utf8_encode(u)) + len(utf8_encode(v))`},
	{"twice", `fn g(s ∈ String, n ∈ 0..1000) (String, String) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; if z == 0 { (s, s) } else { t = s ++ "."; (t, t) } }`, `s = grown(i + 1); (u, w) = g(s, n + i); v = grown(i + 1); d = len(utf8_encode(u)) + len(utf8_encode(v)) + len(utf8_encode(w))`},
	{"option", `fn g(s ∈ String, n ∈ 0..1000) (Option(String)) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; if z == 0 { 'some(s) } else if z == 1 { 'none } else { 'some(s ++ ".") } }`, `s = grown(i + 1); u = g(s, n + i); v = grown(i + 1); d = len(utf8_encode(v)) + (case u { 'some(x) -> len(utf8_encode(x)); 'none -> 0 })`},
	{"word", `fn g(t ∈ Array(String), n ∈ 0..1000) (String) where len(t) == 3 { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; t[z] }`, `t = alloc(words(n + i)); u = g(t, n + i); v = grown(i + 1); d = len(utf8_encode(u)) + len(utf8_encode(v))`},
	{"table", `fn g(t ∈ Array(0..2^40), n ∈ 0..1000) (Array(0..2^40)) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; if z == 0 { t } else { alloc(array { k : k ∈ 0..3 }) } }`, `t = alloc(nums(n + i)); u = g(t, n + i); v = nums(i + 1); d = len(u) + len(v) + (if len(u) > 0 && u[0] > 3 { 1 } else { 0 })`},
	{"table only", `fn g(t ∈ Array(0..2^40), n ∈ 0..1000) (Array(0..2^40)) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; t }`, `t = alloc(nums(n + i)); u = g(t, n + i); v = nums(i + 1); d = len(u) + len(v) + (if len(u) > 0 && u[0] > 3 { 1 } else { 0 })`},
	{"texts", `fn g(t ∈ Array(String), n ∈ 0..1000) (Array(String)) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; if z == 0 { t } else { alloc(array { grown(k) : k ∈ 0..2 }) } }`, `t = alloc(words(n + i)); u = g(t, n + i); v = grown(i + 1); d = len(utf8_encode(v)) + (if len(u) > 0 { len(utf8_encode(u[0])) } else { 0 })`},
	{"number", `fn g(x ∈ 0..2^400, n ∈ 0..1000) (0..2^401) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; if z == 0 { x } else { x + 1 } }`, `x = large(n + 60); u = g(x, n + i); w = large(n + 61); d = if u > w { 5 } else { 6 }`},
	{"number only", `fn g(x ∈ 0..2^400, n ∈ 0..1000) (0..2^401) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; x }`, `x = large(n + 60); u = g(x, n + i); w = large(n + 61); d = if u > w { 5 } else { 6 }`},
	{"bytes", `fn g(s ∈ String, n ∈ 0..1000) (Array(0..255)) { z = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; utf8_encode(s) }`, `s = grown(i + 1); u = g(s, n + i); v = grown(i + 1); d = len(u) + len(utf8_encode(v)) + (if len(u) > 0 { u[0] } else { 0 })`},
}

// givenBackPre is what they are made of.
const givenBackPre = `fn grown(n ∈ 0..1000) (String) { loop i = 0, s = "" { i >= n -> s; else -> again(i + 1, s ++ "ab") } }
fn small(n ∈ 0..1000) (0..2) { loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) } }
fn nums(n ∈ 0..1000) (Array(0..2^40)) { m = loop j = 0 invariant 0 <= j { j >= n % 3 -> j; else -> again(j + 1) }; array { k * n : k ∈ 0..m + 1 } }
fn words(n ∈ 0..1000) (t ∈ Array(String)) ensure len(t) == 3 { z = small(n); array { grown(k + z) : k ∈ 0..2 } }
fn large(n ∈ 0..1000) (0..2^400) { loop j = 0, x = 1 { j >= n % 100 -> x; else -> again(j + 1, x * 5 % 2^300) } }
`

// runGiven runs one of them with storage, every body apart.
func runGiven(t *testing.T, f [3]string) ownedRuns {
	t.Helper()
	src := givenBackPre + f[1] + "\nexport fn f(n ∈ 0..9) (Int) { loop i = 0, k = 0 { i >= 4 -> k; else -> { " + f[2] + "; again(i + 1, if d > 4 { k + 1 } else { k }) } } }\n"
	o, err := ownedOf(t, program(t, src), [][]cval{ints(0), ints(1), ints(5)}, nil)
	if err != nil {
		t.Fatalf("%s: %v", f[0], err)
	}
	return o
}

// WHAT A BODY ANSWERS IS ITS CALLER'S (shareanswer.go), run with storage: `center(s, 2)` answered s where s was wide enough, its caller ended s, and what it read after was what had been put there since
// (wrong-answers.md, 2026-12-27; found by TestTextsInUnitsInPiecesAndInColumns on windows, from a program of 300 statements up).
func TestWhatABodyAnswersIsItsCallers(t *testing.T) {
	defer BodiesApart(BodiesApart(1))
	for _, f := range givenBack {
		o := runGiven(t, f)
		t.Logf("%s: %d runs", f[0], o.runs)
		if len(o.faults) > 0 || len(o.leaks) > 0 != (f[0] == "texts") || o.runs == 0 { // whose the words are of a table it was given, a body does not know: they are kept
			t.Errorf("%s: %d runs, ended %v, faults %.300v, leaks %.300v", f[0], o.runs, o.ended, o.faults, o.leaks)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantAnswerUnshared = true
	_, err := ownedOf(t, program(t, givenBackPre+givenBack[0][1]+"\nexport fn f(n ∈ 0..9) (Int) { s = grown(n); u = g(s, n); len(utf8_encode(u)) }\n"), nil, nil)
	t.Logf("with no share: %v", err) // W13, and the body is then opened or the program compiled whole
	PlantAnswerUnasked = true
	if o := runGiven(t, givenBack[0]); len(o.faults) == 0 {
		t.Errorf("PlantAnswerUnshared, unasked: no fault: %d runs, %v, %v", o.runs, o.ended, o.leaks)
	}
	PlantAnswerUnshared, PlantAnswerUnasked = false, false
	PlantParameterUnshared = true
	defer func() { PlantParameterUnshared = false }()
	if o := runGiven(t, givenBack[3]); len(o.leaks) == 0 {
		t.Errorf("PlantParameterUnshared: nothing leaks: %d runs, %v, %v", o.runs, o.ended, o.faults)
	}
}
