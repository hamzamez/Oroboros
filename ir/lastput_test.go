package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TEXT PUT IN n CELLS HAS n WORDS THAT HOLD IT: the one it was made with, and n − 1 shares. The last put hands the first over, where nothing reads the text after it; each other takes a share, and each cell ends its own.
func TestTheLastPutIsAMove(t *testing.T) {
	const head = `export fn f(n ∈ 0..5) (Int) {
    var w := array { "" : _ ∈ 0..2 }
    s = "w" ++ decimal(n)
`
	cases := []struct {
		what, puts string
		shares     int
	}{
		{"two cells", "w[0] := s\n w[1] := s\n len(utf8_encode(w[n mod 3]))", 1},
		{"three", "w[0] := s\n w[1] := s\n w[2] := s\n len(utf8_encode(w[n mod 3]))", 2},
		{"read between", "w[0] := s\n k = len(utf8_encode(s))\n w[1] := s\n k + len(utf8_encode(w[n mod 3]))", 1},
		{"read after", "w[0] := s\n w[1] := s\n len(utf8_encode(w[n mod 3])) + len(utf8_encode(s))", 2},
		{"one of them in an arm", "w[0] := s\n if n > 2 { w[1] := s } else { () }\n len(utf8_encode(w[n mod 3]))", 1},
		{"put in a loop", "w[0] := s\n loop i = 0 { i >= 2 -> (); else -> { w[i + 1] := s\n again(i + 1) } }\n len(utf8_encode(w[n mod 3]))", 2},
	}
	run := func(src string) (ownedRuns, error) {
		return ownedOf(t, program(t, src), [][]cval{ints(0), ints(1), ints(3), ints(5)}, nil)
	}
	for _, c := range cases {
		src := head + c.puts + "\n}\n"
		if n := sharesIn(t, src); n != c.shares {
			t.Errorf("%s: %d shares, and %d are owed", c.what, n, c.shares)
		}
		if o, err := run(src); err != nil || len(o.faults) > 0 || len(o.leaks) > 0 || o.runs != 4 {
			t.Errorf("%s: %v, faults %v, leaks %v, %d runs", c.what, err, o.faults, o.leaks, o.runs)
		}
	}
	if !planted.Due(t) {
		return
	}
	two := head + cases[0].puts + "\n}\n"
	PlantLastPutUnordered = true
	o, err := run(two)
	PlantLastPutUnordered = false
	if err != nil || len(o.faults) == 0 && len(o.leaks) == 0 { // the table then owns no word of it, and nobody gives it back
		t.Errorf("planted, each put is the last, and nothing is lost: %v", err)
	}
	PlantLastPutShares = true
	defer func() { PlantLastPutShares = false }()
	if n := sharesIn(t, two); n != 2 {
		t.Errorf("planted, each put shares, and there are %d", n)
	}
}
