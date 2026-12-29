package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TABLE A FUNCTION ANSWERS OUTLIVES EVERY TABLE MADE IN IT, so a word read out of one of those and put in it is given a share, on whichever way through the function it is answered: `if … { … } else { array { … } }`
// has no join, where the rule of joins would have said it. Found by the time of a compile (`oro gen examples/files/du.oro` on windows, twice what it was): W11 refused the body and the program was compiled the
// longer way. Written out as an export's answer there was no other way, and the program was refused.
func TestAnAnsweredTableKeepsItsWords(t *testing.T) {
	const names = `fn names(n ∈ 0..9) (r ∈ Array(String)) {
    var t := array { "" : _ ∈ 0..0 }
    var m := 0
    loop i = 0 invariant 0 <= m && m <= len(t) && len(t) <= 100 {
        i >= n -> ()
        else -> {
            y = "a" ++ decimal(i)
            if m >= len(t) && m < 20 { t := array { if j < m { t[j] } else { "" } : j ∈ 0..2 * m } } else { () }
            if m < len(t) { t[m] := y; m := m + 1 } else { () }
            again(i + 1)
        }
    }
    if n == 7 { array { "none" } } else {
        var u := array { "" : _ ∈ 0..m }
        loop j = 0 { j >= m -> (); else -> { u[j] := t[m - 1 - j]; again(j + 1) } }
        alloc(u)
    }
}
`
	const used = names + `export fn f(n ∈ 0..9) (Int) {
    a = names(n)
    x = "d" ++ decimal(n)
    b = names(9 - n)
    len(utf8_encode(x)) + (if len(a) > 2 { len(utf8_encode(a[2])) } else { 0 }) + (if len(b) > 0 { len(utf8_encode(b[0])) } else { 0 })
}
`
	defer BodiesApart(BodiesApart(1))
	run := func() (ownedRuns, error) {
		return ownedOf(t, program(t, used), [][]cval{ints(0), ints(2), ints(5), ints(7), ints(9)}, nil)
	}
	if o, err := run(); err != nil || o.runs == 0 || len(o.faults)+len(o.leaks) > 0 {
		t.Errorf("%v: %d runs, %v %v", err, o.runs, o.faults, o.leaks)
	}
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"PlantAnsweredEndsHere": &PlantAnsweredEndsHere, "PlantPutsAskedOnce": &PlantPutsAskedOnce} {
		*p = true
		_, err := ownedOf(t, program(t, strings.Replace(names, "fn names", "export fn names", 1)), nil, nil)
		*p = false
		if err == nil || !strings.Contains(err.Error(), "is used after it is released") {
			t.Errorf("%s: %v", name, err)
		}
	}
}
