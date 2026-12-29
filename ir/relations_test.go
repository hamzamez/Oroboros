package ir

import (
	"math/big"
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// relationBodies are functions of a table, a number and a number, each a shape the relations are asked of: a scan, a count, a copy, what is found, a rule, a table cut short, and those whose answer is by no means what a careless reading says.
var relationBodies = map[string]string{
	"scan":    "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Int) { loop j = i + 1 { j >= len(t) -> j; t[j] < 5 -> again(j + 1); else -> j } }",
	"back":    "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Int) { loop j = i { j <= 0 -> 0; j >= len(t) -> again(j - 1); t[j] > n -> j; else -> again(j - 1) } }",
	"count":   "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Int) { loop k = 0, c = 0 { k >= len(t) -> c; t[k] == n -> again(k + 1, c + 1); else -> again(k + 1, c) } }",
	"found":   "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Int) { loop k = 0 { k >= len(t) -> 0 - 1; t[k] == n -> k; else -> again(k + 1) } }",
	"sum":     "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Int) { loop k = 0, s = i { k >= len(t) -> s; else -> again(k + 1, s + t[k] - 4) } }",
	"most":    "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Int) { if i > n { i } else { n } }",
	"between": "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Int) { if i > n { n + (i - n) / 2 } else { i + (n - i) / 2 } }",
	"rule":    "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Array(Int)) { array { k + n - n : k ∈ 0..i-1 } }",
	"shorter": "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Array(Int)) { if len(t) < 1 { array { 0 : _ ∈ 0..0 } } else { array { t[k] : k ∈ 0..len(t)-2 } } }",
	"marks":   "(t ∈ Array(0..9), i ∈ 0..12, n ∈ 0..9) (Array(Int)) { var b := array { 0 : _ ∈ 0..i-1 }; loop k = 0 { k >= len(b) -> b; k > n -> b; else -> { b[k] := n; again(k + 1) } } }",
}

// said is what p, a relation, is of a run's values: a comparison of numbers and lengths, one of the two, or a claim of every element.
func (at relationRun) said(p *Prop) bool {
	switch p.K {
	case POr:
		for _, q := range p.Subs {
			if at.said(q) {
				return true
			}
		}
		return false
	case PForall:
		a := at.args[p.Subs[1].L.L.I]
		for _, x := range a.arr {
			if x.Cmp(at.value(p.Subs[1].R)) >= 0 {
				return false
			}
		}
		return true
	}
	c := at.value(p.L).Cmp(at.value(p.R))
	return map[string]bool{"ge": c >= 0, "gt": c > 0, "le": c <= 0, "lt": c < 0, "eq": c == 0}[p.Rel]
}

type relationRun struct{ args []cval }

func (at relationRun) value(e *Expr) *big.Int {
	if e.K == ELen {
		return big.NewInt(int64(len(at.args[e.L.I].arr)))
	}
	return at.args[e.I].i
}

// WHAT IS SAID OF A BODY'S ANSWER AGAINST WHAT IT IS GIVEN IS SO IN EVERY RUN (relations.go), and what is known by a careful reader is found.
func TestABodysRelationsAreTrue(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	want := map[string][]string{
		"scan":  {"%3 > %1", "(%1 >= len(%0) || %3 <= len(%0))"},
		"count": {"%3 <= len(%0)"}, "found": {"%3 < len(%0)"}, "rule": {"len(%3) = %1"}, "marks": {"len(%3) = %1"},
	}
	for name, src := range relationBodies {
		tg, f := lowerOn(t, "export fn f"+src+"\n")
		var has []string
		ps := Relations(tg, f, nil)
		for _, p := range ps {
			has = append(has, p.Show(func(i int) string { return "%" + string(rune('0'+i)) }))
		}
		t.Log(name, has)
		for _, w := range want[name] {
			found := false
			for _, h := range has {
				found = found || h == w
			}
			if !found {
				t.Errorf("%s: %s is not found, among %q", name, w, has)
			}
		}
		ran := 0
		for range 400 {
			var tab []*big.Int
			for range r.Intn(9) {
				tab = append(tab, big.NewInt(r.Int63n(10)))
			}
			args := append([]cval{{arr: tab, tab: true}}, ints(r.Int63n(13), r.Int63n(10))...)
			out, err := runResult(f, args)
			if err != nil {
				continue
			}
			ran++
			at := relationRun{append(args, out)}
			for i, p := range ps {
				if !at.said(p) {
					t.Fatalf("%s: %s is said and %v answers %v", name, has[i], args, out)
				}
			}
		}
		if ran < 200 {
			t.Errorf("%s: %d runs of 400", name, ran)
		}
	}
}

// A RELATION NOT PROVEN IS NOT SAID: with the faults that say them all, or that prove one from what is not so, a run is found that denies one.
func TestARelationUnprovenIsFound(t *testing.T) {
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	tg, f := lowerOn(t, "export fn f"+relationBodies["most"]+"\n")
	PlantRelationsUnasked = true
	ps := Relations(tg, f, nil)
	PlantRelationsUnasked = false
	out, err := runResult(f, append([]cval{{tab: true}}, ints(9, 3)...))
	if err != nil {
		t.Fatal(err)
	}
	at := relationRun{append(append([]cval{{tab: true}}, ints(9, 3)...), out)}
	for _, p := range ps {
		if !at.said(p) {
			return
		}
	}
	t.Error("every relation is so where none was asked")
}

// WHAT IS NOT SO OF ONE RUN IS NOT ASKED OF THE PROVER, which seeks it to the end: of two numbers stirred together nothing is so, and each of their relations is said no to by a run.
func TestAFalseRelationIsRunAway(t *testing.T) {
	planted.Beside(t)
	tg, f := lowerOn(t, "export fn f(a ∈ 0..2^32-1, b ∈ 0..2^32-1) (Int) { a ⊕ (b * 5 mod 2^32 >> 3) ⊕ (a << 9 mod 2^32) }")
	asked := func() int64 {
		was := RelationsAsked.Get()
		if ps := Relations(tg, f.Clone(), nil); len(ps) > 0 {
			t.Errorf("%d relations are said of it", len(ps))
		}
		return int64(RelationsAsked.Get() - was)
	}
	few := asked()
	if few > 2 { // one that only a rare run denies
		t.Errorf("the prover was asked %d relations that are not so", few)
	}
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"PlantFalseRelationsProven": &PlantFalseRelationsProven, "PlantHostRunBitsGuessed": &PlantHostRunBitsGuessed} {
		*p = true
		if n := asked(); n < 2*few+2 {
			t.Errorf("%s: the prover was asked %d, and %d without it", name, n, few)
		}
		*p = false
	}
}

// A NUMBER THAT EVERY CALL GIVES ALIKE IS NO TERM OF A RELATION: an answer at most 9 is what its set says, and next/rules' search of a relation, given a width of 4 and a capacity of 2^20, was asked three such for 13 of its 15 s.
func TestAConstantIsNoRelation(t *testing.T) {
	planted.Beside(t)
	tg, f := lowerOn(t, "export fn f(t ∈ Array(0..9), c ∈ 9..9) (Int) { loop k = 0 { k >= len(t) -> 0; k >= c -> k; t[k] == 3 -> k; else -> again(k + 1) } }")
	said := func() (of, all int) {
		ps := Relations(tg, f.Clone(), nil)
		for _, p := range ps {
			if strings.Contains(p.Show(func(i int) string { return "%" + strconv.Itoa(i) }), "%1") {
				of++
			}
		}
		return of, len(ps)
	}
	if of, all := said(); of != 0 || all == 0 {
		t.Errorf("%d relations, %d of them with the constant; want some, and none", all, of)
	}
	if !planted.Due(t) {
		return
	}
	PlantConstantRelated = true
	of, _ := said()
	PlantConstantRelated = false
	if of == 0 {
		t.Error("PlantConstantRelated: none of the constant is said still, so this test cannot see it")
	}
}

// WHAT TWO SETS SAY BY THEMSELVES IS NO RELATION: a function that answers nothing answers 0, and was told to its callers as less than every number it is given that is 1 or more. Where the sets do not say it, it is said.
func TestWhatTheSetsSayIsNoRelation(t *testing.T) {
	planted.Beside(t)
	cases := []struct {
		src     string
		answers []string
		none    bool
	}{
		{"export fn f(a ∈ 20..60, b ∈ 0..9) (Int) { if a > b { 0 } else { 0 } }", []string{"int 0 0"}, true},
		{"export fn f(a ∈ 20..60, b ∈ 70..90) (Int) { if a > 30 { a } else { 30 } }", []string{"int 30 60"}, false}, // above a, which the sets do not say, and nothing of b
	}
	said := func(i int) (of string) {
		tg, f := lowerOn(t, cases[i].src)
		for _, p := range Relations(tg, f, cases[i].answers) {
			of += p.Show(func(i int) string { return "%" + strconv.Itoa(i) }) + "; "
		}
		return
	}
	var is []string
	for i, c := range cases {
		s := said(i)
		if is = append(is, s); c.none && s != "" || !c.none && (!strings.Contains(s, "%0") || strings.Contains(s, "%1")) {
			t.Errorf("%s: it is said that %s", c.src, s)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantRelatedByTheirSets = true
	for i, c := range cases {
		if said(i) == is[i] {
			t.Errorf("PlantRelatedByTheirSets: %s: the same is said, so this test cannot see it", c.src)
		}
	}
	PlantRelatedByTheirSets = false
}
