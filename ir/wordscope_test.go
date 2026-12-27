package ir

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OUTLIVES THE TEXT OF ITS WORDS (segtab.go, textOutlived; wintext-2026-12-27): each word is of a text made in a round, and the table is there before the round and after it. Held as places in the
// text, the words of every round were read in one round's: refused by W11 where the read was after the loop, and a wrong answer where it was in it. Each program is run over a heap: its answer is asked, that nothing
// is read after it is given back or given back twice, and that nothing is left. THE PLANTED FAULT holds each as before.
func TestATableOutlivesTheTextOfItsWords(t *testing.T) {
	const first = "fn first(s ∈ String) (0..255) { b = utf8_encode(s); if len(b) > 0 { b[0] } else { 0 } }\n"
	const f = first + "export fn f(n ∈ 0..5) (Int) {\n    var line := array { \"\" : _ ∈ 0..9 }\n"
	const all = "    loop i = 0, s = 0 { i >= 10 -> s; else -> again(i + 1, s * 3 % 100003 + first(line[i])) }\n}\n"
	const word = "ascii(array { 65 + i + k : k ∈ 0..3 }, 0, 4)"
	digest := func(at func(i int64) int64) string {
		s := int64(0)
		for i := range int64(10) {
			s = s*3%100003 + at(i)
		}
		return fmt.Sprint(s)
	}
	for _, c := range []struct {
		what, src string
		want      func(n int64) string
	}{
		{"read after the loop", f + "    loop i = 0 { i < 10 -> { line[i] := " + word + "; again(i + 1) }; else -> () }\n    first(line[n])\n}\n",
			func(n int64) string { return fmt.Sprint(65 + n) }},
		{"read in a later round", f + "    loop i = 0, s = 0 { i < 10 -> { line[i] := " + word + "; x = if i > n { first(line[i - n]) } else { 0 }; again(i + 1, s + x) }; else -> s }\n}\n",
			func(n int64) string {
				s := int64(0)
				for i := n + 1; i < 10; i++ {
					s += 65 + i - n
				}
				return fmt.Sprint(s)
			}},
		{"from the arms of a choice", f + "    loop i = 0 { i < 10 -> { if (i + n) mod 3 == 0 { line[i] := " + word + " } else { line[i] := ascii(array { 90 + i + k : k ∈ 0..5 }, 1, 3) }; again(i + 1) }; else -> () }\n" + all,
			func(n int64) string {
				return digest(func(i int64) int64 {
					if (i+n)%3 == 0 {
						return 65 + i
					}
					return 91 + i
				})
			}},
		{"in a loop within the text's", f + "    loop i = 0 { i < 5 -> { b = array { 65 + n + 2 * i + k : k ∈ 0..3 }; loop j = 0 { j < 2 -> { line[2 * i + j] := ascii(b, j, 1 + j); again(j + 1) }; else -> () }; again(i + 1) }; else -> () }\n" + all,
			func(n int64) string { return digest(func(i int64) int64 { return 65 + n + i }) }},
		{"put twice", f + "    loop i = 0 { i < 9 -> { w = " + word + "; line[i] := w; line[i + 1] := w; again(i + 1) }; else -> () }\n" + all,
			func(n int64) string { return digest(func(i int64) int64 { return 65 + min(i, 8) }) }},
		{"written over", f + "    loop i = 0 { i < 20 -> { line[i mod 10] := " + word + "; if i mod 7 == n { line[i mod 10] := \"\" } else { () }; again(i + 1) }; else -> () }\n" + all,
			func(n int64) string {
				return digest(func(i int64) int64 {
					if (i+10)%7 == n {
						return 0
					}
					return 75 + i
				})
			}},
		{"of a text that is the loop's variable", f + "    s = loop i = 0, s = 0, b = array { 65 + n + k : k ∈ 0..3 } { i < 10 -> { line[i] := ascii(b, 0, 4); x = if i > 0 { first(line[i - 1]) } else { 0 }; again(i + 1, s + x, array { 66 + i + n + k : k ∈ 0..3 }) }; else -> s }\n    s * 1000 + first(line[n])\n}\n",
			func(n int64) string { return fmt.Sprint((9*(65+n)+36)*1000 + 65 + 2*n) }},
		{"answered by a definition", first + "fn lines(n ∈ 0..9) (Array(String)) {\n    var line := array { \"\" : _ ∈ 0..9 }\n    loop i = 0 { i < 10 -> { line[i] := ascii(array { 65 + n + i + k : k ∈ 0..3 }, 0, 4); again(i + 1) }; else -> () }\n    line\n}\n" +
			"export fn f(n ∈ 0..5) (Int) { t = lines(n); u = lines(9 - n); if len(t) > n && len(u) > n { first(t[n]) * 1000 + first(u[n]) } else { 0 } }\n",
			func(n int64) string { return fmt.Sprint((65+2*n)*1000 + 74) }},
		{"never read", f + "    loop i = 0 { i < 10 -> { line[i] := " + word + "; again(i + 1) }; else -> () }\n    len(line) + n\n}\n",
			func(n int64) string { return fmt.Sprint(10 + n) }},
	} {
		at := []int64{0, 1, 3, 5}
		var points [][]cval
		for _, n := range at {
			points = append(points, ints(n))
		}
		run := func() (ownedRuns, error) {
			return ownedOf(t, program(t, c.src), points, func(k int) string { return c.want(at[k]) })
		}
		o, err := run()
		if err != nil || o.runs != len(at) {
			t.Errorf("%s: %v, %d runs, %v", c.what, err, o.runs, o.ended)
			continue
		}
		if bad := append(append(o.faults, o.wrong...), o.leaks...); len(bad) > 0 {
			t.Errorf("%s: %s", c.what, strings.Join(bad, "; "))
		}
		if !planted.Due(t) || c.what == "never read" || c.what == "from the arms of a choice" { // which nothing reads in any text, and whose texts are two, so never held as places in one
			continue
		}
		PlantSegmentTextOutlived = true
		o, err = run()
		PlantSegmentTextOutlived = false
		if err == nil && len(o.faults)+len(o.wrong) == 0 {
			t.Errorf("%s: held as places in a text it outlives, it answers as well, so the test sees nothing", c.what)
		}
	}
}

// A TABLE OF ONE TEXT'S WORDS IS STILL THEIR PLACES, WHEREVER THE TEXT IS MADE, as long as the table is made where the text is (segtab.go): beside it, in the round both are of, or before it, holding nothing.
func TestWordsOfATextInScopeAreItsPlaces(t *testing.T) {
	for _, c := range []struct {
		what, src string
		places    bool
	}{
		{"both made once", "export fn f(n ∈ 0..5) (Int) {\n    b = alloc(array { 65 + n + k : k ∈ 0..9 })\n    var line := array { \"\" : _ ∈ 0..3 }\n    loop j = 0 { j < 4 -> { line[j] := ascii(b, j, 1 + j); again(j + 1) }; else -> () }\n    if line[n mod 4] == \"B\" { 1 } else { 0 }\n}\n", true},
		{"the table before the text", "export fn f(n ∈ 0..5) (Int) {\n    var line := array { \"\" : _ ∈ 0..3 }\n    b = alloc(array { 65 + n + k : k ∈ 0..9 })\n    loop j = 0 { j < 4 -> { line[j] := ascii(b, j, 1 + j); again(j + 1) }; else -> () }\n    if line[n mod 4] == \"B\" { 1 } else { 0 }\n}\n", true},
		{"both of a round", "export fn f(n ∈ 0..5) (Int) {\n    loop i = 0, s = 0 { i >= 5 -> s; else -> {\n        b = alloc(array { 65 + n + i + k : k ∈ 0..9 })\n        var line := array { \"\" : _ ∈ 0..3 }\n        loop j = 0 { j < 4 -> { line[j] := ascii(b, j, 1 + j); again(j + 1) }; else -> () }\n        again(i + 1, s + (if line[n mod 4] == \"B\" { 1 } else { 0 }))\n    } }\n}\n", true},
		{"the text of a round, the table of all", "export fn f(n ∈ 0..5) (Int) {\n    var line := array { \"\" : _ ∈ 0..3 }\n    loop j = 0 { j < 4 -> { line[j] := ascii(alloc(array { 65 + n + j + k : k ∈ 0..9 }), j, 1 + j); again(j + 1) }; else -> () }\n    if line[n mod 4] == \"B\" { 1 } else { 0 }\n}\n", false},
	} {
		words := false
		was := OwnedHook
		OwnedHook = func(_ *emit.Target, f *Func) {
			f.Walk(func(r *Region) {
				for i := range r.Stmts {
					if s := &r.Stmts[i]; s.Op == ONew && f.Types[s.Res[0]] == "buffer string" {
						words = true
					}
				}
			})
		}
		err := CompileWhole(program(t, c.src), "windows")
		OwnedHook = was
		if err != nil {
			t.Errorf("%s: %v", c.what, err)
		} else if words == c.places {
			t.Errorf("%s: a table of words %v, held as places wanted %v", c.what, words, c.places)
		}
	}
}
