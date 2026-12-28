package build

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// RANDOM PROGRAMS OVER TABLES OF INTEGERS OF ANY SIZE (ADR 0189 item 6; ir/ownnum.go). On windows such a table owns numerals, and each is freed when it is written over or its
// table dies; Go's are collected, so Go answers. What is made here is what moves a numeral between owners: a read stored in another place or table, kept past a store to its
// own, carried by a loop that then makes its own, joined with a fresh one, answered by a function kept apart, and a table lent to a function that writes it.
func (g *tgen) big(ts, ns []string, d int) string {
	switch c := g.r.Intn(12); {
	case d > 0 && c < 5:
		return fmt.Sprintf("(%s %s %s)", g.big(ts, ns, d-1), []string{"+", "-", "*"}[g.r.Intn(3)], g.big(ts, ns, d-1))
	case c < 7:
		return fmt.Sprintf("%s[%d]", ts[g.r.Intn(len(ts))], g.r.Intn(tabN))
	case c < 8:
		return fmt.Sprintf("at(%s, q %% %d)", ts[g.r.Intn(len(ts))], 1+g.r.Intn(tabN))
	case c < 10 && len(ns) > 0:
		return ns[g.r.Intn(len(ns))]
	}
	return []string{"0", "1", "-7", "q", "2^64", "3^60", "(10^40 + q)"}[g.r.Intn(7)]
}

func (g *tgen) bounded(ts, ns []string) string {
	if g.r.Intn(3) == 0 {
		return g.big(ts, ns, 0)
	}
	return "(" + g.big(ts, ns, 2) + ") % 10^50"
}

func (g *tgen) bigTable(ts, ns []string) string {
	switch t := ts[g.r.Intn(len(ts))]; g.r.Intn(4) {
	case 0:
		return fmt.Sprintf("rev(%s)", t)
	case 1:
		return fmt.Sprintf("alloc(array { %s[%d - k] + k : k ∈ 0..%d })", t, tabN-1, tabN-1)
	case 2:
		return fmt.Sprintf("if q > %d { alloc(array { %s[k] : k ∈ 0..%d }) } else { rev(%s) }", g.r.Intn(4), t, tabN-1, ts[g.r.Intn(len(ts))])
	}
	var es []string
	for x := 0; x < tabN; x++ {
		es = append(es, g.bounded(ts, ns))
	}
	return "alloc(array { " + strings.Join(es, ", ") + " })"
}

func (g *tgen) bigStmts(ts, ns []string, k int, deep bool) []string {
	var out []string
	ts, ns = append([]string(nil), ts...), append([]string(nil), ns...)
	for ; k > 0; k-- {
		switch c := g.r.Intn(12); {
		case c < 5:
			out = append(out, fmt.Sprintf("%s[%d] := %s", ts[g.r.Intn(2)], g.r.Intn(tabN), g.bounded(ts, ns)))
		case c < 7:
			v := g.name("v")
			out = append(out, v+" = "+g.bounded(ts, ns))
			ns = append(ns, v)
		case c < 8:
			v := g.name("v")
			out = append(out, fmt.Sprintf("%s = if q > %d { %s } else { %s }", v, g.r.Intn(4), g.big(ts, ns, 0), g.bounded(ts, ns)))
			ns = append(ns, v)
		case c < 9:
			v := g.name("v")
			out = append(out, fmt.Sprintf("%s = loop j = 0, x = %s { j >= q -> x; else -> again(j + 1, (x * 3 + %s) %% 10^50) }", v, g.big(ts, ns, 0), g.big(ts, ns, 0)))
			ns = append(ns, v)
		case c < 10:
			t := g.name("t")
			out = append(out, t+" = "+g.bigTable(ts, ns))
			ts = append(ts, t)
		case c < 11:
			out = append(out, fmt.Sprintf("bump(%s, %d, %s)", ts[g.r.Intn(2)], g.r.Intn(tabN), g.bounded(ts, ns)))
		case deep:
			a, b := append(g.bigStmts(ts, ns, 2, false), "()"), append(g.bigStmts(ts, ns, 2, false), "()")
			out = append(out, fmt.Sprintf("if q > %d { %s } else { %s }", g.r.Intn(4), strings.Join(a, "; "), strings.Join(b, "; ")))
		}
	}
	return out
}

func randomNumerals(seed int64) string {
	g := &tgen{r: rand.New(rand.NewSource(seed))}
	ab, ls := []string{"a", "b"}, []string{"    var a := array { 0 : _ ∈ 0..3 }", "    var b := array { q : _ ∈ 0..3 }"}
	for _, s := range g.bigStmts(ab, nil, 4, true) {
		ls = append(ls, "    "+s)
	}
	ls = append(ls, fmt.Sprintf("    loop i = 0 { i >= %d -> (); else -> { %s; again(i + 1) } }", 1+g.r.Intn(3), strings.Join(append(g.bigStmts(ab, nil, 3, true), "()"), "; ")))
	ls = append(ls, "    "+strings.Join(append(g.bigStmts(ab, nil, 3, true), "c = "+g.bigTable(ab, nil)), "\n    "))
	return "use io\n" +
		"fn at(t ∈ Array(Int), i ∈ 0..3) (Int) where len(t) == 4 { t[i] }\n" +
		"fn rev(t ∈ Array(Int)) (r ∈ Array(Int)) where len(t) == 4 ensure len(r) == 4 { alloc(array { t[3 - k] : k ∈ 0..3 }) }\n" +
		"fn bump(b ∈ Array(Int) inout, i ∈ 0..3, x ∈ Int) () where len(b) == 4 { old = b[i]; b[i] := x; b[3 - i] := b[3 - i] + old }\n" +
		"fn run(q ∈ 0..5) () {\n" + strings.Join(ls, "\n") +
		"\n    loop j = 0 { j > 11 -> (); else -> { io.print_int(if j < 4 { a[j] } else { if j < 8 { b[j - 4] } else { c[j - 8] } }); again(j + 1) } }\n}\n" +
		"export fn main() () { loop q = 0 { q > 5 -> (); else -> { run(q); again(q + 1) } } }\n"
}

func TestRandomTablesOwnTheirNumerals(t *testing.T) {
	planted.Beside(t)
	seed := planted.Seed(t) % 1e9
	for k := int64(0); k < int64(max(planted.Sample(4), 2)); k++ { // two at least: windows and windows32
		src := randomNumerals(seed + k)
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
	// the generator reaches each fault, and W11 refuses it
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		what  string
		plant *bool
	}{{"a value put in a table as it is", &ir.PlantNumeralPutUncopied}, {"a read kept past a store", &ir.PlantNumeralReadKept}} {
		refused := 0
		*p.plant = true
		for k := int64(1); k <= 3; k++ {
			if _, err := runOn(t, randomNumerals(k), "windows"); err != nil && strings.Contains(err.Error(), "W11") {
				refused++
			}
		}
		*p.plant = false
		if refused == 0 {
			t.Errorf("%s: W11 refuses none of the fixed programs: the generator does not reach the fault", p.what)
		}
	}
}

// A JOIN OF BORROWED VALUES PUT IN A TABLE IS COPIED (ir/contract.go, owedCopies; ownrule-2026-12-15): `v7 = if q > 0 { b[2] } else { a[0] }; a[0] := v7` is a join, and was taken for the function's
// to give by its shape; two reads it is not owned, and the table must own what it holds. W11 refused it, on windows32 at seed 306447101, whose program asks `q > 0` under `q > 3`: an arm no run enters, and no join since such an arm hands nothing on
// (nightly-2026-12-22). This is that statement alone.
func TestAJoinOfReadsPutInATableIsCopied(t *testing.T) {
	const src = `use io
fn run(q ∈ 0..5) () {
    var a := array { 10^30 + k : k ∈ 0..3 }
    var b := array { q * 10^25 : _ ∈ 0..3 }
    v = if q > 0 { b[2] } else { a[1] }
    a[0] := v
    loop j = 0 { j > 7 -> (); else -> { io.print_int(if j < 4 { a[j] } else { b[j - 4] }); again(j + 1) } }
}
export fn main() () { loop q = 0 { q > 5 -> (); else -> { run(q); again(q + 1) } } }
`
	want, err := runOn(t, src, "go")
	if err != nil {
		t.Fatalf("on go: %v", err)
	}
	for _, target := range []string{"windows", "windows32"} {
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("on %s: %v\ngot  %.300s\nwant %.300s", target, err, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPutOwnedByShape = true
	defer func() { ir.PlantPutOwnedByShape = false }()
	for _, target := range []string{"windows", "windows32"} {
		if _, err := runOn(t, src, target); err == nil || !strings.Contains(err.Error(), "W11") {
			t.Errorf("on %s: with a put's owner read by shape, W11 is to refuse it, got %v", target, err)
		}
	}
}
