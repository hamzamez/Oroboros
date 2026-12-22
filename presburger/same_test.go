package presburger

import (
	"math/rand"
	"testing"
)

// TWO FORMULAS ARE THE SAME WHERE THEIR TEXTS ARE, by what sameFacts compared before, and what is the same has one digest: of random formulas over few names and numbers, so that many are.
func TestTheSameFormulaIsItsText(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	var of func(d int) *Formula
	of = func(d int) *Formula {
		l := Const(int64(r.Intn(3) - 1))
		if r.Intn(4) == 0 {
			l = ConstBig(ZOf(1 << 62).Mul(ZOf(int64(4 + r.Intn(2)))).Big())
		}
		l = l.Add(Var([]string{"x", "y", "xy"}[r.Intn(3)]), int64(1+r.Intn(2)))
		switch k := r.Intn(8); {
		case d == 0 || k < 2:
			return &Formula{Kind: FGe, T: l}
		case k == 2:
			return &Formula{Kind: FEq, T: l}
		case k == 3:
			return &Formula{Kind: FDiv, T: l, D: int64(2 + r.Intn(2))}
		case k == 4:
			return Prop([]string{"p", "q"}[r.Intn(2)])
		case k == 5:
			return &Formula{Kind: FNot, Xs: []*Formula{of(d - 1)}}
		case k == 6:
			return &Formula{Kind: FAnd, Xs: []*Formula{of(d - 1), of(d - 1)}}
		}
		return &Formula{Kind: FOr, Xs: []*Formula{of(d - 1), of(d - 1)}}
	}
	var fs []*Formula
	for range 700 {
		fs = append(fs, of(2))
	}
	same := 0
	for i, f := range fs {
		for _, g := range fs[:i] {
			text := f.String() == g.String()
			if f.Same(g) != text {
				t.Fatalf("%s and %s: the same %v", f, g, f.Same(g))
			}
			if text {
				same++
				if f.Digest() != g.Digest() {
					t.Fatalf("%s has two digests", f)
				}
			}
		}
	}
	if same < 100 || same > len(fs)*len(fs)/4 {
		t.Errorf("%d pairs the same: the search shows nothing", same)
	}
	a, b := fs[:50], append([]*Formula{}, fs[:50]...)
	r.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
	c := *b[7]
	b[7] = &c // made again
	if !SameSet(a, b) {
		t.Error("the same facts in another order are not found the same")
	}
	b[7] = &Formula{Kind: FGe, T: Var("z")}
	if SameSet(a, b) || SameSet(a, a[1:]) {
		t.Error("other facts are found the same")
	}
}
