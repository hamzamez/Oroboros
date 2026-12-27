package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A MAP WRITTEN OUT HAS EACH KEY ONCE (docs/spec/maps.md §3.1): it is the graph of a function. One key given twice was two entries by `len`, one in the host's map, and its value was the first row's on Go and the last one's in the browser.
func TestAMapWrittenOutHasEachKeyOnce(t *testing.T) {
	planted.Beside(t)
	program := func(m string) string {
		return `use io
use time
export fn main() {
    a = if time.unix() < 0 { 4 } else { 3 }
    s = decimal(a)
    m = ` + m + `
    io.print_line(s ++ " " ++ decimal(len(m)) ++ (case m[3] { 'some(v) -> " " ++ decimal(v); 'none -> " none" }))
}
`
	}
	const text = `if s == "3" { 1 } else { len(map { s : 1, "3" : 2 }) }`
	for _, c := range []struct{ m, want string }{
		{`map { 7 : 1, 7 : 2 }`, "!a map written out has each key once, and 7 is there twice"},
		{`map { a : 2, 3 : 5 }`, "!a map written out has each key once, and a and 3 are two of its keys"},
		{`if a == 3 { map { 4 : 1, 5 : 2 } } else { map { a : 1, 3 : 2, a + 1 : 6 } }`, "3 2 none"},
		{`{ k = map { s : 1, "3" : 2 }; map { 3 : len(k) } }`, `!are two of its keys, and decimal(a) != "3" does not follow`},
		{`map { 3 : ` + text + ` }`, "3 1 1"},
	} {
		answersOn(t, program(c.m), c.want, "go", "browser")
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantKeysTwice = true
	defer func() { eval.PlantKeysTwice = false }()
	if got, _ := answeredOn(t, program(`map { a : 2, 3 : 5 }`), "3 1 5", "go"); !strings.HasPrefix(got, "3 2") {
		t.Errorf("PlantKeysTwice: %s", got)
	}
}

// A MAP A FUNCTION GIVEN TO A HOST FILLS is read at each call as the calls before left it, and after them: it was read as the empty map it was before the first.
func TestAMapAFunctionOfAHostsFills(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use time
use HOST
export fn main() {
    n = if time.unix() < 0 { 4 } else { 6 }
    t = array { i % 5 : i ∈ 0..n - 1 }
    var m := map(8)
    EACH
        case m[x] {
            'some(v) -> if 0 <= v && v < 9 && len(m) < 8 { m[x] := v + 1 } else { () }
            'none -> if len(m) < 4 { m[x] := 1 } else { () }
        }
    END
    io.print_line(decimal(len(m)) ++ " " ++ (case m[0] { 'some(v) -> decimal(v); 'none -> "none" }) ++ " " ++ (case m[4] { 'some(v) -> decimal(v); 'none -> "none" }))
}
`
	on := map[string]string{
		"go":      strings.NewReplacer("HOST", "go/slices", "EACH", "slices.Values(t, fn(x) {", "END", "true })").Replace(src),
		"browser": strings.NewReplacer("HOST", "js/Array", "EACH", "Array.forEach(t, fn(x) {", "END", "})").Replace(src),
	}
	for target, src := range on {
		answersOn(t, src, "4 2 none", target)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantMapEmptyInACallback = true
	defer func() { eval.PlantMapEmptyInACallback = false }()
	for target, src := range on {
		if got, ok := answeredOn(t, src, "0 none none", target); !ok {
			t.Errorf("PlantMapEmptyInACallback on %s: %s", target, got)
		}
	}
}

// A MAP WRITTEN OUT AND CHOSEN by an `if`, or by a loop's rounds, is a map: read at a key it was refused as no variant.
func TestAMapWrittenOutIsChosen(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use time
fn pick(a ∈ Int) (Map(Int, 0..9)) { if a == 3 { map { 3 : 1, 5 : 2 } } else { map { 1 : 1 } } }
export fn main() {
    a = if time.unix() < 0 { 4 } else { 3 }
    var b := map(4)
    b[9] := 8
    frozen = { var c := map(4); c[a] := 6; c }
    m = if a == 4 { map { 3 : 1, 5 : 2 } } else { frozen }
    e = if a == 3 { map { } } else { map { 3 : 4 } }
    k = loop i = 0, k = map { 1 : 1 } { i == 2 -> k; else -> again(i + 1, map { i : 7 }) }
    p = pick(a)
    x = fn(m) { case m[3] { 'some(v) -> decimal(v); 'none -> "none" } }
    io.print_line(x(m) ++ " " ++ x(e) ++ " " ++ decimal(len(e)) ++ " " ++ x(p) ++ " " ++ (case k[1] { 'some(v) -> decimal(v); 'none -> "none" }))
}
`
	answersOn(t, src, "6 none 0 1 7", "go", "browser", "windows")
	if !planted.Due(t) {
		return
	}
	eval.PlantChosenMapPlain = true
	defer func() { eval.PlantChosenMapPlain = false }()
	if got, ok := answeredOn(t, src, "!a choice gives a map", "go"); !ok {
		t.Errorf("PlantChosenMapPlain: %s", got)
	}
}

// A TABLE OF NOTHING BUT WHAT ITS ENTRIES DO is refused, where the compiler panicked at its length; one of a pure rule has a length and no storage.
func TestATableOfTheUnit(t *testing.T) {
	t.Parallel()
	const src = `use io
use time
export fn main() {
    n = if time.unix() < 0 { 4 } else { 3 }
    t = array { ENTRY : k ∈ 0..n - 1 }
    io.print_line(decimal(len(t)))
}
`
	answersOn(t, strings.Replace(src, "ENTRY", `io.print_line("a" ++ decimal(k))`, 1), "!holds nothing but how long it is", "go")
	answersOn(t, strings.Replace(src, "ENTRY", "()", 1), "3", "go", "browser", "windows")
}

// A NUMBER WITH PLACES IN AN OPTION keeps its bounds where the run decides the tag, and a map in a `var` may be exchanged for another in one arm: both were refused.
func TestWhatAnArmChooses(t *testing.T) {
	t.Parallel()
	answersOn(t, `use io
use num
use time
fn g(n ∈ 0..99) (String) { o = if n == 7 { 'none } else { 'some(n * 0.01) }; case o { 'some(x) -> num.decimal(x, 2); 'none -> "none" } }
fn f(n ∈ 0..9) (Nat) { var m := map(16); m[n] := 1; if n > 3 { m := map(32) } else { () }; if len(m) < 16 { m[9] := 1 } else { () }; len(m) }
export fn main() { z = if time.unix() < 0 { 1 } else { 0 }; io.print_line(g(7 + z)); io.print_line(g(12 + z)); io.print_int(f(5 + z)); io.print_int(f(2 + z)); io.print_int(f(9 - z)) }
`, "none 0.12 1 2 1", "go", "browser", "windows")
}
