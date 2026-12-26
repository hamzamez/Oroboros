package gen

import (
	"strings"
	"testing"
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
