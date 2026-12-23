package build

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// RANDOM PROGRAMS OVER TABLES WHOSE ELEMENTS ARE STORAGE (ownfill-2026-12-12). A table of words owns what was moved into it and frees it at its death, so what each program
// asks is whether anything is read after it was freed, or freed twice. Go answers for it: a host that collects cannot be wrong that way.
//
// The shapes are chosen for what fails. Words are cut from two texts, since a table of one text's is held as positions in it and copies nothing. Two tables begin full of words
// of their own. Others die in a scope of their own: a written one, a rule's of another table's words in another order, a literal, or two of them at the arms of a choice, read
// while they live. Fresh words are made between, so what was freed is written over. A generator without any one of these found nothing in a compiler that had the fault.
type tgen struct {
	r   *rand.Rand
	n   int
	mix float64 // how often what is stored is another table's
}

const tabN = 4

func (g *tgen) fresh() string {
	return fmt.Sprintf("ascii(%s, %d + q, %d)", []string{"src", "alt"}[g.r.Intn(2)], g.r.Intn(100), g.r.Intn(10))
}

func (g *tgen) word(ts []string) string {
	switch c := g.r.Float64(); {
	case c < .5:
		return fmt.Sprintf("%s[%d]", ts[g.r.Intn(len(ts))], g.r.Intn(tabN))
	case c < .6:
		return `""`
	}
	return g.fresh()
}

func (g *tgen) put(ts []string) string {
	if g.r.Float64() < g.mix {
		return g.word(ts)
	}
	return g.fresh()
}

func (g *tgen) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }

func (g *tgen) written(ts []string) string {
	v := g.name("z")
	s := fmt.Sprintf(`{ var %s := array { "" : _ ∈ 0..%d }; `, v, tabN-1)
	for x := 0; x < tabN; x++ {
		if g.r.Intn(3) > 0 {
			s += fmt.Sprintf("%s[%d] := %s; ", v, x, g.put(ts))
		}
	}
	return s + v + " }"
}

func (g *tgen) table(ts []string, deep bool) string {
	switch c := g.r.Intn(10); {
	case deep && c < 6:
		return fmt.Sprintf("if q > %d { %s } else { %s }", 2+g.r.Intn(6), g.table(ts, false), g.table(ts, false))
	case c < 4:
		return g.written(ts)
	case c < 8:
		return fmt.Sprintf("alloc(array { %s[%d - k] : k ∈ 0..%d })", ts[g.r.Intn(len(ts))], tabN-1, tabN-1)
	}
	var es []string
	for x := 0; x < tabN; x++ {
		es = append(es, g.word(ts))
	}
	return "alloc(array { " + strings.Join(es, ", ") + " })"
}

func say(w string) string {
	return fmt.Sprintf(`ignore(io.print_line(%s)); ignore(io.print_line("|"))`, w)
}

func (g *tgen) stmts(ts []string, k int, deep bool) []string {
	var out []string
	ts = append([]string(nil), ts...)
	for ; k > 0; k-- {
		switch c := g.r.Intn(10); {
		case c < 4: // a table that dies in its scope
			u, r := g.name("u"), g.name("r")
			out = append(out, fmt.Sprintf("%s = { %s = %s; if %s[%d] == %s[%d] { 1 } else { 2 } }; ignore(io.print_int(%s))", r, u, g.table(ts, true), u, g.r.Intn(tabN), u, g.r.Intn(tabN), r))
		case c < 5:
			t := g.name("t")
			out = append(out, t+" = "+g.table(ts, true))
			ts = append(ts, t)
		case c < 7:
			out = append(out, fmt.Sprintf("%s[%d] := %s", ts[g.r.Intn(2)], g.r.Intn(tabN), g.put(ts)))
		case c < 9 || !deep:
			out = append(out, say(g.word(ts)))
		default:
			a, b := append(g.stmts(ts, 2, false), "()"), append(g.stmts(ts, 2, false), "()")
			out = append(out, fmt.Sprintf("if q > %d { %s } else { %s }", g.r.Intn(9), strings.Join(a, "; "), strings.Join(b, "; ")))
		}
	}
	return out
}

func randomTables(seed int64) string {
	g := &tgen{r: rand.New(rand.NewSource(seed))}
	g.mix = []float64{0, 0, .1, .5}[g.r.Intn(4)]
	ls := []string{`    var a := array { "" : _ ∈ 0..3 }`, `    var b := array { "" : _ ∈ 0..3 }`}
	for x := 0; x < tabN; x++ {
		ls = append(ls, fmt.Sprintf("    a[%d] := %s", x, g.fresh()), fmt.Sprintf("    b[%d] := %s", x, g.fresh()))
	}
	ab := []string{"a", "b"}
	for _, s := range g.stmts(ab, 2, true) {
		ls = append(ls, "    "+s)
	}
	ls = append(ls, fmt.Sprintf("    loop i = 0 { i >= %d -> (); else -> { %s; again(i + 1) } }", 1+g.r.Intn(3), strings.Join(g.stmts(ab, 2, true), "; ")))
	for _, s := range g.stmts(ab, 3, true) {
		ls = append(ls, "    "+s)
	}
	return "use io\nfn run(src ∈ Array(0..127), alt ∈ Array(0..127), q ∈ 0..9) () where len(src) == 200 && len(alt) == 200 {\n" + strings.Join(ls, "\n") +
		"\n    loop j = 0 { j > 3 -> (); else -> { " + say("a[j]") + "; " + say("b[j]") + "; again(j + 1) } }\n}\n" +
		"export fn main() () { s = alloc(array { 65 + k % 26 : k ∈ 0..199 }); z = alloc(array { 97 + k % 23 : k ∈ 0..199 }); loop q = 0 { q > 9 -> (); else -> { run(s, z, q); again(q + 1) } } }\n"
}

func TestRandomTablesOwnTheirWords(t *testing.T) {
	planted.Beside(t)
	seed := planted.Seed(t) % 1e9
	for k := int64(0); k < int64(max(planted.Sample(6), 2)); k++ { // two at least: windows and windows32
		src := randomTables(seed + k)
		want, err := runOn(t, src, "go")
		if err != nil {
			t.Errorf("seed %d on go: %v\n%s", seed+k, err, src)
			continue
		}
		target := []string{"windows", "windows32"}[k%2]
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("seed %d on %s: %v\n%s\ngot  %.300s\nwant %.300s", seed+k, target, err, src, got, want)
		}
	}
	// the generator reaches the fault: with a rule's elements unread, W11 refuses some program of a few fixed ones
	if !planted.Due(t) {
		return
	}
	refused := 0
	ir.PlantFillUnread = true
	for k := int64(1); k <= 6; k++ {
		if _, err := runOn(t, randomTables(k), "windows"); err != nil && strings.Contains(err.Error(), "W11") {
			refused++
		}
	}
	ir.PlantFillUnread = false
	if refused == 0 {
		t.Error("with a rule's elements unread W11 refuses none of the fixed programs: the generator does not reach the fault")
	}
}
