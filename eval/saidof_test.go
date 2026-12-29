package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// closedText is a program written here and compiled with its bodies apart, as what each body is given, and how many went back to their calls.
func closedText(t *testing.T, src, target string) (given map[string]string, opened int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	was := eval.Bodies.Opened.Get() + eval.Bodies.Fell.Get()
	units, err := compileWith(target, path, "", "gen", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	given = map[string]string{}
	for _, u := range units {
		var tys []string
		for _, p := range u.Func.Params {
			tys = append(tys, u.Func.Types[p])
		}
		given[u.Func.Name] = strings.Join(tys, ", ")
	}
	return given, eval.Bodies.Opened.Get() + eval.Bodies.Fell.Get() - was
}

const slotOro = `use io
use os
fn next(x ∈ 0..20480, k ∈ 0..9) (Option(5..90), 0..20480) {
    y = loop i = 0, x = x { i >= k -> x; else -> again(i + 1, if x + i <= 20480 { x + i } else { 0 }) }
    (if y mod 3 == 0 { 'none } else { 'some(y mod 80 + 5) }, y)
}
fn shown(t ∈ Option(Int), k ∈ 0..9) (Int) {
    p = case t { 'none -> 0; 'some(n) -> n }
    loop i = 0, s = 0 { i >= k -> s; else -> again(i + 1, s + p) }
}
export fn main() () {
    n = len(os.Args()) mod 10
    (t, y) = next(n * 3, n)
    io.print_int(shown(t, n) + y)
}
`

// A MISSING PAYLOAD IS ZERO, and a body given one is told so: `next` answers an Option(5..90), whose slot is 0 where it is 'none, and `shown`, which takes any number, was told by next's header that what it is given is 5 or more. That what
// it is given is 0 too was found when all was decided, and the round done again.
func TestAMissingPayloadIsZero(t *testing.T) {
	defer func(n int) { eval.CloseFrom = n }(eval.CloseFrom)
	eval.CloseFrom = 1
	slot := func() (string, int64) {
		was := eval.Bodies.Sought.Get()
		given, _ := closedText(t, slotOro, "windows")
		for name, tys := range given {
			if strings.Contains(name, "shown") {
				return strings.Split(tys, ", ")[1], int64(eval.Bodies.Sought.Get() - was)
			}
		}
		t.Fatalf("shown is no body of %v", given)
		return "", 0
	}
	s, once := slot()
	if s != "int 0 84" {
		t.Errorf("shown's payload is said to be in %s; it is 0 or 5..84", s)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantSlotsZeroUnsaid = true
	_, twice := slot()
	eval.PlantSlotsZeroUnsaid = false
	if twice <= once {
		t.Errorf("PlantSlotsZeroUnsaid: %d bodies were read, and %d without it, so this test cannot see it", twice, once)
	}
}

// WHAT IS SAID OF A RECORD IS SAID OF A VARIANT IN IT, by the value's own shape: `step` is given a game whose turn is a variant, and nothing was said of any of its parts; what a loop gives back is then any number, and the claims `step` was
// proven by are not what its text says. So it is of a pair, and of a variant by itself.
func TestAVariantInARecordIsSaid(t *testing.T) {
	defer func(n int) { eval.CloseFrom = n }(eval.CloseFrom)
	eval.CloseFrom = 1
	of := func() string {
		given, _ := closedText(t, turnOro, "go")
		for name, tys := range given {
			if strings.Contains(name, "step") {
				return tys
			}
		}
		return "no body"
	}
	if s := of(); s != "int 0 1, int 0 90, int 0 20480, int 0 9" {
		t.Errorf("step is given %s", s)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRecordsSetUnsaid = true
	s := of()
	eval.PlantRecordsSetUnsaid = false
	if s == "int 0 1, int 0 90, int 0 20480, int 0 9" {
		t.Error("PlantRecordsSetUnsaid: step is given the same, so this test cannot see it")
	}
}

const turnOro = `use io
use os
set Turn = 'flying ∪ 'ready(0..90) ∪ 'over
set Ball = record { turn ∈ Turn, x ∈ 0..20480 }
fn step(b ∈ Ball, k ∈ 0..9) (Ball) {
    x = loop i = 0, x = b.x { i >= k -> x; else -> again(i + 1, if i * 3 <= 20480 - x { x + i * 3 } else { 0 }) }
    case b.turn {
        'flying -> b with { x : x }
        'ready(n) -> b with { turn : if n > 0 { 'ready(n - 1) } else { 'flying }, x : x }
        'over -> b
    }
}
export fn main() () {
    n = len(os.Args())
    s = loop i = 0, s = record { turn : 'ready(90), x : 0 } { i >= n -> s; else -> again(i + 1, step(step(s, i mod 10), 3)) }
    io.print_int(s.x)
}
`

// A SECOND REFUSAL OPENS WHAT IT RESTS ON, as the first does: `half` asks an even number of `wrap`, which is opened, and is seen then to ask it of `twice`. The entry's function made again had lost what was said of it, that its refusal names
// the calls it rests on, and every body left was opened, `other` with them.
func TestASecondRefusalOpensWhatItRestsOn(t *testing.T) {
	defer func(n int) { eval.CloseFrom = n }(eval.CloseFrom)
	eval.CloseFrom = 1
	if _, n := closedText(t, evenOro, "go"); n != 2 {
		t.Errorf("%d bodies went back to their calls, want 2", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantAgainUnmarked = true
	_, n := closedText(t, evenOro, "go")
	eval.PlantAgainUnmarked = false
	if n != 3 {
		t.Errorf("PlantAgainUnmarked: %d bodies went back to their calls, so this test cannot see it", n)
	}
}

const evenOro = `use io
use os
fn twice(k ∈ 0..9) (Int) { loop i = 0, s = 0 { i >= k -> s; else -> again(i + 1, s + 2) } }
fn wrap(k ∈ 0..9) (Int) { t = twice(k); u = other(k); loop i = 0, s = t { i >= k + u % 2 -> s; else -> again(i + 1, s + 2) } }
fn other(k ∈ 0..9) (Int) { loop i = 0, s = 0 { i >= k -> s; else -> again(i + 1, s + i) } }
fn half(x ∈ 0..100) (Int) where x % 2 == 0 { x / 2 }
export fn main() () {
    n = len(os.Args()) mod 10
    a = wrap(n)
    b = half(a)
    d = twice((n + b) mod 10)
    io.print_int(d + other(n))
}
`
