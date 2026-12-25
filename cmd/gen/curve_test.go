package gen

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CURVE'S TOP IS ITS BOUND (the raylib session's, 2026-12-25): a·h² + b·h + c over a range has its greatest value at an integer beside −b/2a or at an end, and that is what a claim of it may say, and not one less. Curves
// drawn, each bound computed by trying every h. THE FAULTS: no tangent asked, and a right claim is refused; a tangent one too high, and a wrong one is accepted.
func TestACurvesTopIsItsBound(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	type curve struct{ a, b, c, lo, hi, top, bottom int }
	draw := func() curve {
		k := curve{a: r.Intn(9) - 4, b: r.Intn(201) - 100, c: r.Intn(101) - 50, lo: r.Intn(60) - 40}
		if k.a == 0 {
			k.a = -1
		}
		k.hi = k.lo + 5 + r.Intn(60)
		for h := k.lo; h <= k.hi; h++ {
			v := k.a*h*h + k.b*h + k.c
			if h == k.lo {
				k.top, k.bottom = v, v
			}
			k.top, k.bottom = max(k.top, v), min(k.bottom, v)
		}
		return k
	}
	accepted := func(k curve, top, bottom int) bool {
		return logicGen(t, fmt.Sprintf("export fn f(h ∈ %d..%d) (r ∈ Int) ensure r <= %d && r >= %d { %d * h * h + %d * h + %d }\n", k.lo, k.hi, top, bottom, k.a, k.b, k.c)) == nil
	}
	var drawn []curve
	for range 12 {
		k := draw()
		drawn = append(drawn, k)
		if !accepted(k, k.top, k.bottom) {
			t.Errorf("%+v: its own bounds are refused", k)
		}
		if accepted(k, k.top-1, k.bottom) || accepted(k, k.top, k.bottom+1) {
			t.Errorf("%+v: a bound one less is accepted", k)
		}
	}
	if logicGen(t, "export fn hill(h ∈ 0..20) (0..100) { h * (20 - h) }\nexport fn jump(t ∈ 0..60) (0..450) { (60 - t) * t / 2 }\n") != nil {
		t.Error("a hill of a game is refused")
	}
	if !planted.Due(t) {
		return
	}
	hill := curve{a: -1, b: 20, hi: 20, top: 100}
	ir.PlantSquareUncut = true
	if accepted(hill, 100, 0) {
		t.Error("PlantSquareUncut: the hill's top is proven without a tangent")
	}
	ir.PlantSquareUncut = false
	ir.PlantTangentAbove = true
	defer func() { ir.PlantTangentAbove = false }()
	for _, k := range append(drawn, hill) {
		if accepted(k, k.top-1, k.bottom) || accepted(k, k.top, k.bottom+1) {
			return
		}
	}
	t.Error("PlantTangentAbove: no wrong bound is accepted")
}
