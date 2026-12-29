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
		if c.keys == keys && !strings.Contains(c.src, `"lit"`) { // a literal owes no share (literal.go)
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
	// a word put in a table, and beside a word of that table in a join after, is not one moved about in it
	const beside = `export fn f(n ∈ 0..5) (Int) {
    a = "w" ++ decimal(n)
    var t := array { a, "u", "v" ++ decimal(n) }
    s = loop i = 0, z = a { i >= n -> z; else -> again(i + 1, t[2]) }
    len(utf8_encode(s)) + len(utf8_encode(a))
}
`
	run := func() ownedRuns {
		o, err := ownedOf(t, program(t, beside), [][]cval{ints(0), ints(3)}, nil)
		if err != nil || len(o.faults) > 0 || o.runs != 2 {
			t.Fatalf("%v, %v, %d runs", err, o.faults, o.runs)
		}
		return o
	}
	if o := run(); len(o.leaks) > 0 {
		t.Errorf("a word beside its table's is lost: %v", o.leaks)
	}
	if planted.Due(t) {
		PlantMovedByItsClass = true
		PlantPutsAskedOnce = true // asked again once the join has its share, the word is seen to be no word of the table's
		o := run()
		PlantMovedByItsClass = false
		PlantPutsAskedOnce = false
		if len(o.leaks) == 0 {
			t.Error("its fault planted, a word beside its table's is given back")
		}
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
    m["a"] := n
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

// A map's texts are ended by the store over them, by their key's removal and by the map, however it was filled; and one read before is whole after.
func TestAMapEndsItsTexts(t *testing.T) {
	points := [][]cval{ints(1), ints(4), ints(40)}
	run := func(src string) (ownedRuns, error) {
		return ownedOf(t, program(t, "export fn f(n ∈ 0..60) (Int) {\n"+src+"\n}\n"), points, nil)
	}
	const (
		over = `    var m := map(8)
    loop i = 0 { i >= n || len(m) >= 8 -> len(m); else -> { m[1] := "a" ++ decimal(i); again(i + 1) } }`
		many = `    var m := map(50)
    loop i = 0 { i >= n || len(m) >= 50 -> (); else -> { m[i] := "a" ++ decimal(i); again(i + 1) } }
    loop i = 0 { i >= n -> (); else -> { remove(m, 2 * i); again(i + 1) } }
    len(m) + (case m[1] { 'some(s) -> len(utf8_encode(s)); 'none -> 0 })`
		named = `    var m := map(8)
    k = "k" ++ decimal(n)
    m[k] := "a" ++ decimal(n)
    m["l"] := k
    m[k] := "b"
    remove(m, "l")
    len(m)`
		read = `    var m := map(8)
    m[1] := "a" ++ decimal(n)
    s = case m[1] { 'some(s) -> s; 'none -> "" }
    m[1] := "b" ++ decimal(n)
    x = "z" ++ decimal(n)
    len(utf8_encode(s)) + len(utf8_encode(x)) + len(m)`
		literal = `    m = map { 1 : "a" ++ decimal(n), 2 : "b" }
    len(m) + (case m[1] { 'some(s) -> len(utf8_encode(s)); 'none -> 0 })`
		removed = `    var m := map(8)
    m[1] := "a" ++ decimal(n)
    m[2] := "b" ++ decimal(n)
    s = case m[1] { 'some(s) -> s; 'none -> "" }
    remove(m, 1)
    remove(m, 7)
    x = "z" ++ decimal(n)
    len(utf8_encode(s)) + len(utf8_encode(x)) + (case m[2] { 'some(s) -> len(utf8_encode(s)); 'none -> 0 })`
	)
	// what is taken out is ended there, not where its place is written again: a second map's texts stand beside none of the first's
	const after = `    var m := map(50)
    loop i = 0 { i >= n || len(m) >= 50 -> (); else -> { m[i] := "a" ++ decimal(i); again(i + 1) } }
    loop i = 0 { i >= n -> (); else -> { remove(m, i); again(i + 1) } }
    var p := map(50)
    loop i = 0 { i >= n || len(p) >= 50 -> (); else -> { p[i] := "b" ++ decimal(i); again(i + 1) } }
    len(p) + (case m[1] { 'some(s) -> len(utf8_encode(s)); 'none -> 0 })`
	for _, src := range []string{over, many, named, read, literal, removed, after} {
		if o, err := run(src); err != nil || len(o.faults)+len(o.leaks) > 0 || o.runs != len(points) {
			t.Errorf("%v %v %v\n%s", err, o.faults, o.leaks, src)
		}
	}
	if !planted.Due(t) {
		return
	}
	was, _ := run(after)
	PlantLastTextLeft = true
	if o, err := run(after); err != nil || o.most < was.most+15 {
		t.Errorf("the last place keeps its word, and %d cells are held at once where %d were (%v)", o.most, was.most, err)
	}
	PlantLastTextLeft = false
	for _, c := range []struct {
		plant *bool
		src   string
		leaks bool
	}{{&PlantMapTextsInCells, over, true}, {&PlantTextsUngrown, many, false}, {&PlantUnreadDropShallow, read, true}} {
		*c.plant = true
		o, err := run(c.src)
		*c.plant = false
		if err == nil && len(o.faults) == 0 && o.runs == len(points) && !(c.leaks && len(o.leaks) > 0) {
			t.Errorf("a fault planted, and nothing is lost or wrong\n%s", c.src)
		}
	}
}

// A text that is made here on one path and a literal, or another's, on another is given back, with no copy made, and nothing else is: a choice, a loop's variable, a table's word, and a text joined twice.
func TestATextOrALiteralIsGivenBack(t *testing.T) {
	points := [][]cval{ints(1), ints(4), ints(7)}
	run := func(src string) (ownedRuns, error) {
		return ownedOf(t, program(t, "export fn f(n ∈ 0..60) (Int) {\n"+src+"\n}\n"), points, nil)
	}
	const (
		choice = `    b = array { 65 + (k mod 9) : k ∈ 0..n }
    s = if n > 2 { ascii(b, 0, 2) } else { "b" }
    loop i = 0, x = 0 { i >= n -> x; else -> again(i + 1, (x + len(utf8_encode(s))) mod 1000) }`
		grown = `    loop i = 0, s = "" { i >= n -> len(utf8_encode(s)); else -> again(i + 1, s ++ decimal(i)) }`
		lent  = `    var b := array { "" : _ ∈ 0..3 }
    b[n mod 4] := "x" ++ decimal(n)
    b[(n + 1) mod 4] := "z" ++ decimal(n)
    loop i = 0, s = "" { i >= n -> len(utf8_encode(s)) + len(utf8_encode(b[1])); else -> again(i + 1, if i mod 2 == 0 { b[i mod 4] } else { s ++ "y" }) }`
		twice = `    a = "a" ++ decimal(n)
    loop i = 0, s = a, u = a { i >= n -> len(utf8_encode(s)) + len(utf8_encode(u)); else -> again(i + 1, u, if i > 2 { s } else { "k" ++ decimal(i) }) }`
	)
	for _, src := range []string{choice, grown, lent, twice} {
		if o, err := run(src); err != nil || len(o.faults)+len(o.leaks) > 0 || o.runs != len(points) {
			t.Errorf("%v %d %v %v\n%s", err, o.runs, o.faults, o.leaks, src)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantJoinUnshared = true
	o, err := run(lent)
	PlantJoinUnshared = false
	if err != nil || len(o.leaks) == 0 { // the join is then no one's, and what is made for it is lost
		t.Errorf("a join's texts unshared, and nothing is lost: %v (%v)", o.leaks, err)
	}
	const head = "export fn f(n ∈ 0..60) (Int) {\n"
	if k := sharesIn(t, head+choice+"\n}\n"); k != 0 {
		t.Errorf("a literal is given %d shares", k)
	}
	PlantLiteralNobodys = true
	k := sharesIn(t, head+choice+"\n}\n")
	PlantLiteralNobodys = false
	if k == 0 {
		t.Error("its fault planted, a literal is given no share")
	}
	PlantLiteralUnasked = true
	_, err = run(choice)
	PlantLiteralUnasked = false
	if err == nil || !strings.Contains(err.Error(), "without asking who has it") {
		t.Errorf("one given back as a text made here is accepted: %v", err)
	}
}

// A TABLE THAT COMES TO OWN ITS WORDS BY A JOIN'S SHARE owes one for what is read out of it and used after a store: which ways join was asked last, and the program was refused.
func TestAReadIsSharedOnceItsTableOwns(t *testing.T) {
	const src = `    var t := array { "" : i ∈ 0..2 }
    r = t[n mod 3]
    t[1] := if n > 2 { t[0] } else { "b" ++ decimal(n) }
    s = t[1]
    t[n mod 3] := if n > 1 { t[2] } else { "c" ++ decimal(n) }
    x = "d" ++ decimal(n)
    len(utf8_encode(x)) + len(utf8_encode(r)) + len(utf8_encode(s))`
	run := func() (ownedRuns, error) {
		return ownedOf(t, program(t, shareHead+src+"\n}\n"), [][]cval{ints(0), ints(1), ints(2), ints(4)}, nil)
	}
	if o, err := run(); err != nil || o.runs != 4 || len(o.faults)+len(o.leaks) > 0 {
		t.Errorf("%v: %d runs, %v %v", err, o.runs, o.faults, o.leaks)
	}
	if !planted.Due(t) {
		return
	}
	PlantJoinsSharedLast = true
	defer func() { PlantJoinsSharedLast = false }()
	if _, err := run(); err == nil || !strings.Contains(err.Error(), "is used after its place may have been written") {
		t.Errorf("a read asked for before its table owned anything: %v", err)
	}
}

// A LIST OF TEXTS THAT GROWS copies its words into another table, and moves none about in one: each is given back with the list, whatever fills the room behind them.
func TestATableThatGrowsGivesItsWordsBack(t *testing.T) {
	grown := func(fill, end string) string {
		return `    var t := array { "" : _ ∈ 0..0 }
    var m := 0
    loop i = 0 invariant 0 <= m && m <= len(t) && len(t) <= 100 {
        i >= n -> ()
        else -> {
            y = "a" ++ decimal(i)
            if m >= len(t) && m < 20 { t := array { if j < m { t[j] } else { ` + fill + ` } : j ∈ 0..2 * m } } else { () }
            if m < len(t) { t[m] := y; m := m + 1 } else { () }
            again(i + 1)
        }
    }
` + end
	}
	cases := map[string]string{
		"filled with the empty text": grown(`""`, "    len(t)"),
		"filled with what is put":    grown("y", "    len(t)"),
		"and a table of it":          grown(`""`, "    u = alloc(array { t[j] : j ∈ 0..m - 1 })\n    x = \"d\" ++ decimal(n)\n    len(u) + len(utf8_encode(x))"),
	}
	run := func(src string) (ownedRuns, error) {
		return ownedOf(t, program(t, shareHead+src+"\n}\n"), [][]cval{ints(0), ints(1), ints(5)}, nil)
	}
	for what, src := range cases {
		if o, err := run(src); err != nil || o.runs != 3 || len(o.faults)+len(o.leaks) > 0 {
			t.Errorf("%s: %v: %d runs, %v %v", what, err, o.runs, o.faults, o.leaks)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantGrownIsMovedAbout = true
	defer func() { PlantGrownIsMovedAbout = false }()
	if o, err := run(cases["filled with the empty text"]); err != nil || len(o.leaks) == 0 {
		t.Errorf("a list that grows taken for one that is sorted: nothing is lost (%v)", err)
	}
}
