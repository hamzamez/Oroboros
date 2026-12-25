package ir

import (
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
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
	{"a word read after its place is written", `    var b := array { "a" ++ decimal(n + i) : i ∈ 0..2 }
    s = b[1]
    b[1] := "c" ++ decimal(n)
    x = "d" ++ decimal(n)
    len(utf8_encode(x)) + len(utf8_encode(s)) + len(utf8_encode(b[1]))`, false},
	{"a place written each round", `    var b := array { "a" ++ decimal(n + i) : i ∈ 0..2 }
    loop i = 0, z = 0 {
        i >= n -> z + len(utf8_encode(b[0]))
        else -> { w = b[i mod 3]; b[i mod 3] := "c" ++ decimal(i); again(i + 1, z + len(utf8_encode(w))) }
    }`, false},
	{"a word put twice, and one read after its place is written", `    s = "a" ++ decimal(n)
    var b := array { s : i ∈ 0..2 }
    r = b[1]
    b[1] := "c" ++ decimal(n)
    x = "d" ++ decimal(n)
    len(utf8_encode(x)) + len(utf8_encode(r)) + len(utf8_encode(b[1])) + len(utf8_encode(s))`, false},
	{"a word lent to a table, its place written after", `    var b := array { "a" ++ decimal(n + i) : i ∈ 0..2 }
    t = array { b[0], b[1] }
    b[0] := "c" ++ decimal(n)
    x = "d" ++ decimal(n)
    len(utf8_encode(x)) + len(utf8_encode(t[0])) + len(utf8_encode(b[0]))`, false},
	{"words lent to a buffer in a loop, a place written after", `    var b := array { "a" ++ decimal(n + i) : i ∈ 0..2 }
    var t := array { "" : i ∈ 0..2 }
    loop i = 0 { i >= 3 -> (); else -> { t[i] := b[2 - i]; again(i + 1) } }
    b[0] := "c" ++ decimal(n)
    x = "d" ++ decimal(n)
    len(utf8_encode(x)) + len(utf8_encode(t[n mod 3])) + len(utf8_encode(b[0]))`, false},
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

// What a store replaces is ended by it, once nobody reads it: the two programs above that store, by each of their faults.
func TestAStoreEndsTheWordItReplaces(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	points := [][]cval{ints(1), ints(4)}
	run := func(src string) (ownedRuns, error) { return ownedOf(t, program(t, shareHead+src+"\n}\n"), points, nil) }
	src := map[string]string{}
	for _, c := range shareCases {
		src[c.what] = c.src
	}
	PlantOverwrittenWordKept = true
	o, err := run(src["a place written each round"])
	PlantOverwrittenWordKept = false
	if err != nil || len(o.leaks) == 0 {
		t.Errorf("nothing ended at a store: nothing is lost (%v)", err)
	}
	PlantWordReadKept = true
	_, err = run(src["a word read after its place is written"])
	PlantWordReadKept = false
	if err == nil || !strings.Contains(err.Error(), "is used after its place may have been written") {
		t.Errorf("a word read before a store and used after it: %v", err)
	}
	const literals = `    var b := array { "x" : i ∈ 0..2 }
    b[n mod 3] := "y"
    len(utf8_encode(b[0]))`
	if _, err := run(literals); err != nil {
		t.Errorf("a table of literals: %v", err)
	}
	PlantAnyWordEnded = true
	defer func() { PlantAnyWordEnded = false }()
	if _, err := run(literals); err == nil || !strings.Contains(err.Error(), "the words are not all its own") {
		t.Errorf("a literal ended by a store: %v", err)
	}
}

// sharesIn are the shares made in a program.
func sharesIn(t *testing.T, src string) int {
	was, n := OwnedHook, 0
	var mu sync.Mutex
	OwnedHook = func(_ *emit.Target, f *Func) {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OCall && s.Name == shareName {
					mu.Lock()
					n++
					mu.Unlock()
				}
			}
		})
	}
	defer func() { OwnedHook = was }()
	if err := CompileWhole(program(t, src), "windows"); err != nil {
		t.Fatal(err)
	}
	return n
}

// A share costs a search of the count, so none is made where it buys nothing: a table of literals, and one whose own words are moved about in it.
func TestAShareIsMadeWhereItBuys(t *testing.T) {
	literals := `export fn f(n ∈ 0..5) (Int) {
    t = array { "x", if n > 2 { "y" } else { "z" }, "x" }
    len(utf8_encode(t[n mod 3]))
}
`
	moved := shareHead + `    var b := array { "a" ++ decimal(n + i) : i ∈ 0..2 }
    b[0] := b[1]
    len(utf8_encode(b[n mod 3]))
}
`
	for what, src := range map[string]string{"a table of literals": literals, "a table whose words are moved about": moved} {
		if n := sharesIn(t, src); n != 0 {
			t.Errorf("%s: %d shares", what, n)
		}
	}
	if planted.Due(t) {
		PlantSortShares = true
		defer func() { PlantSortShares = false }()
		if sharesIn(t, moved) == 0 {
			t.Error("its fault planted, a table whose words are moved about gets no share")
		}
	}
}

// A key taken out of its map is ended, by who takes it out, but where a text that may be it is read after.
func TestAKeyTakenOutIsEnded(t *testing.T) {
	points := [][]cval{ints(1), ints(4)}
	run := func(src string) (ownedRuns, error) { return ownedOf(t, program(t, shareHead+src+"\n}\n"), points, nil) }
	const (
		out = `    var m := map(8)
    m["a" ++ decimal(n)] := 1
    m["b" ++ decimal(n)] := 2
    remove(m, "a" ++ decimal(n))
    remove(m, "c")
    len(m)`
		each = `    var m := map(8)
    loop i = 0 {
        i >= n -> len(m)
        else -> { m["a" ++ decimal(i)] := i; remove(m, "a" ++ decimal(i)); again(i + 1) }
    }`
		read = `    var m := map(8)
    m["a" ++ decimal(n)] := 1
    ks = keys(m)
    remove(m, "a" ++ decimal(n))
    x = "z" ++ decimal(n)
    len(m) + len(utf8_encode(x)) + if len(ks) > 0 { len(utf8_encode(ks[0])) } else { 0 }`
	)
	for _, src := range []string{out, each} {
		if o, err := run(src); err != nil || len(o.faults)+len(o.leaks) > 0 || o.runs == 0 {
			t.Errorf("%v %v %v\n%s", err, o.faults, o.leaks, src)
		}
	}
	if o, err := run(read); err != nil || len(o.faults) > 0 || o.runs == 0 {
		t.Errorf("a key read after: %v %v", err, o.faults)
	}
	if !planted.Due(t) {
		return
	}
	PlantRemovedKeyKept = true
	o, err := run(each)
	PlantRemovedKeyKept = false
	if err != nil || len(o.leaks) == 0 {
		t.Errorf("no key ended: nothing is lost (%v)", err)
	}
	const another = `    var m := map(8)
    m[if n > 2 { "a" ++ decimal(n) } else { "b" }] := 1
    m["c"] := 2
    remove(m, "c")
    len(m)`
	for _, c := range []struct {
		plant     *bool
		src, says string
	}{{&PlantRemovedKeyRead, read, "which may be it, is used after"}, {&PlantAnyRemovedKey, another, "the map does not own its keys"}} {
		*c.plant = true
		_, err = run(c.src)
		*c.plant = false
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("want %q: %v", c.says, err)
		}
	}
	PlantHeldUnseen = true
	o, err = run(read)
	PlantHeldUnseen = false
	if err != nil || len(o.faults) == 0 {
		t.Errorf("the table of keys unseen: nothing is read after its end (%v)", err)
	}
}
