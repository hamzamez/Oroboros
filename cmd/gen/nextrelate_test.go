package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// reach.always (lib/next) is a theorem and no program runs it: here a claim is asked that rests on it, with it and without.
func TestAWalkStaysWhereOneCanGet(t *testing.T) {
	t.Parallel()
	const src = `use next/reach
export fn at(tail ∈ Array(0..1000), head ∈ Array(0..1000), place ∈ Array(0..1000), c ∈ 0..1000, w ∈ Array(0..1000), k ∈ 0..1000) (r ∈ 0..1000)
    where len(head) == len(tail) && k < len(w) && (∀ i ∈ 0..len(w) - 1 : w[i] < len(tail)) && (∀ i ∈ 0..len(w) - 2 : tail[w[i + 1]] == head[w[i]]) &&
        (∀ e ∈ 0..len(tail) - 1 : tail[e] < len(place) && head[e] < len(place)) && place[tail[w[0]]] < c && (∀ e ∈ 0..len(tail) - 1 : place[tail[e]] < c ⇒ place[head[e]] < c)
{ PROOF assert place[head[w[k]]] < c; c }
`
	if _, err := genGo(t, strings.Replace(src, "PROOF", "assert reach.always(tail, head, place, c, w, k);", 1)); err != nil {
		t.Error(err)
	}
	if _, err := genGo(t, strings.Replace(src, "PROOF", "", 1)); err == nil || !strings.Contains(err.Error(), "an `assert` does not follow at its point: place(head(w(k))) < c") {
		t.Errorf("without the theorem it is to be refused, and is not: %v", err)
	}
}

// A DEFINITION CALLED ONCE IS ASKED BY ITSELF BEFORE A PROGRAM IS REFUSED (eval/shared.go). `traced` stands under its header, called at two places it was proven so, and at one it was proven among what its caller knows of tables of its own, and refused.
func TestADefinitionCalledOnceStandsAlone(t *testing.T) {
	planted.Beside(t)
	const src = `use next/reach

fn next(s ∈ 1..2147483646) (r ∈ 1..2147483646) { a = s * 48271 % 2147483647; if a < 1 { 1 } else { a } }

fn graph(s0) {
    var tail := array { 0 : _ ∈ 0..99 }
    var head := array { 0 : _ ∈ 0..99 }
    (s, m) = loop i = 0, j = 0, s = s0, m = 0
        invariant 0 <= i && i <= 10 && 0 <= j && j <= 10 && 0 <= m && len(tail) == 100 && len(head) == 100 &&
            (∀ e ∈ 0..m - 1 : e < 100 ⇒ tail[e] < 10 && head[e] < 10 && tail[e] <= i) && (∀ e ∈ 0..m - 1 : ∀ f ∈ 0..m - 1 : e <= f && f < 100 ⇒ tail[e] <= tail[f])
    {
        i >= 10 || m >= 100 -> (s, m)
        j >= 10 -> again(i + 1, 0, s, m)
        else -> { a = next(s); if a / 64 % 8 == 0 { tail[m] := i; head[m] := j; again(i, j + 1, a, m + 1) } else { again(i, j + 1, a, m) } }
    }
    (s, alloc(tail[0:m]), alloc(head[0:m]))
}
fn line(tail ∈ Array(0..2^26-1), head ∈ Array(0..2^26-1), s ∈ 0..9)
    where len(tail) <= 2^26 && len(head) == len(tail) && (∀ i ∈ 0..len(tail) - 1 : ∀ j ∈ 0..len(tail) - 1 : i <= j ⇒ tail[i] <= tail[j]) && (∀ e ∈ 0..len(tail) - 1 : tail[e] < 10 && head[e] < 10)
{
    (count, order, place, via, back) = reach.traced(tail, head, 10, s)
    loop v = 0, l = 0 invariant 0 <= v && 0 <= l { v >= 10 -> l; place[v] >= count -> again(v + 1, l); else -> again(v + 1, l + len(reach.way(tail, head, order, via, back, place[v]))) }
}
export fn f(s1 ∈ 1..2147483646) (Int) {
    loop k = 0, s0 = s1, w = 0 invariant 0 <= k {
        k >= 80 -> w
        else -> { (s, tail, head) = graph(s0); again(k + 1, s, w + line(tail, head, k % 10)) }
    }
}
`
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil {
		t.Error(err)
	}
	// and one that is false is refused as ever
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": "fn g(n ∈ Nat) (r ∈ Int) ensure r > n { n }\nexport fn f(n ∈ 0..9) (Int) { g(n) }\n"}); err == nil || !strings.Contains(err.Error(), "r > n") {
		t.Errorf("a claim that is false: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantOnceCalledUnasked = true
	defer func() { eval.PlantOnceCalledUnasked = false }()
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "invariant") {
		t.Errorf("refused at the first attempt, as before: %v; the test sees nothing", err)
	}
}
