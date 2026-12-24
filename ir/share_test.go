package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

const shareHead = "export fn f(n ∈ 0..5) (Int) {\n"

// shareCases are programs in which a table or a map has a word that somebody else has too, or that is nobody's.
var shareCases = []struct {
	what, src string
	keys      bool
}{ // each loses something where no share is made
	{"a word put in twice", `    s = "a" ++ decimal(n)
    t = array { s, s }
    len(utf8_encode(t[n mod 2]))`, false},
	{"a word read after it is put", `    s = "a" ++ decimal(n)
    t = array { s, "b" ++ decimal(n) }
    x = len(utf8_encode(t[n mod 2]))
    x + len(utf8_encode(s))`, false},
	{"a literal among them", `    t = array { "a" ++ decimal(n), "lit" }
    len(utf8_encode(t[n mod 2]))`, false},
	{"another table's word", `    t = array { "a" ++ decimal(n), "b" ++ decimal(n) }
    x = "c" ++ decimal(n)
    u = array { t[1], x }
    len(utf8_encode(u[n mod 2])) + len(utf8_encode(t[0])) + len(utf8_encode(x))`, false},
	{"a word of one table or a literal", `    s = if n > 2 { "a" ++ decimal(n) } else { "lit" }
    t = array { s, "b" ++ decimal(n) }
    len(utf8_encode(t[n mod 2])) + len(utf8_encode(s))`, false},
	{"a word put in each round", `    s = "a" ++ decimal(n)
    loop i = 0, z = 0 {
        i >= n -> z + len(utf8_encode(s))
        else -> { t = array { s, "b" ++ decimal(i) }; again(i + 1, len(utf8_encode(t[i mod 2]))) }
    }`, false},
	{"a map's key read after", `    var m := map(8)
    k = "a" ++ decimal(n)
    m[k] := 1
    len(m) + len(utf8_encode(k))`, true},
	{"a map's literal key", `    var m := map(8)
    m["a" ++ decimal(n)] := 1
    m["lit"] := 2
    len(m)`, true},
	{"the keys of a map with a literal's", `    var m := map(8)
    m["a" ++ decimal(n)] := 1
    m["lit"] := 2
    ks = keys(m)
    s = if len(ks) > 0 { ks[0] } else { "none" }
    len(utf8_encode(s)) + len(m)`, true},
	{"two maps with one key", `    k = "a" ++ decimal(n)
    var m := map(8)
    var u := map(8)
    m[k] := 1
    u[k] := 2
    len(m) + len(u)`, true},
}

// Every word of a table, and every key of a map, is given back, and once, whoever else has it: the run with storage finds nothing lost and nothing read after its end. Without the shares each of the
// programs loses a word, so the test can see.
func TestATableSharesItsWords(t *testing.T) { sharesOf(t, false, &PlantNoShare) }

// A map's keys the same.
func TestAMapSharesItsKeys(t *testing.T) { sharesOf(t, true, &PlantNoShareOfKeys) }

func sharesOf(t *testing.T, keys bool, plant *bool) {
	points := [][]cval{ints(0), ints(1), ints(4)}
	run := func(what, src string) ownedRuns {
		o, err := ownedOf(t, program(t, shareHead+src+"\n}\n"), points, nil)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if o.runs == 0 && len(o.faults) == 0 {
			t.Fatalf("%s: no run: %v", what, o.ended)
		}
		return o
	}
	for _, c := range shareCases {
		if c.keys != keys {
			continue
		}
		if o := run(c.what, c.src); len(o.faults)+len(o.leaks) > 0 {
			t.Errorf("%s: %v %v", c.what, o.faults, o.leaks)
		}
	}
	if !planted.Due(t) {
		return
	}
	*plant = true
	for _, c := range shareCases {
		if c.keys == keys {
			if o := run(c.what, c.src); len(o.leaks) == 0 {
				t.Errorf("%s, with no share made: nothing is lost, so it shows nothing", c.what)
			}
		}
	}
	*plant = false
	if keys {
		return
	}
	// W11 refuses the end of a text that another may have where nobody asks who
	PlantSharedReleased = true
	defer func() { PlantSharedReleased = false }()
	_, err := ownedOf(t, program(t, shareHead+shareCases[1].src+"\n}\n"), points, nil)
	if err == nil || !strings.Contains(err.Error(), "without asking who has it") {
		t.Errorf("a shared text given back unasked: %v", err)
	}
}
