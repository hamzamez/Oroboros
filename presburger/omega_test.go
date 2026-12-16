package presburger

import (
	"math/big"
	"math/rand"
	"testing"
)

func zs(m map[string]int64) map[string]Z {
	out := map[string]Z{}
	for x, a := range m {
		out[x] = ZOf(a)
	}
	return out
}

// linMap is Σ coef[x]·x + k, the map's entries summed onto the constant: the module's canonical form whatever the map's order
func linMap(coef map[string]Z, k *big.Int) Lin {
	l := ConstBig(k)
	for x, a := range coef {
		l = l.Plus(Var(x), a)
	}
	return l
}

func ge(k int64, coef map[string]int64) Constraint {
	return Constraint{T: linMap(zs(coef), big.NewInt(k))}
}
func eq(k int64, coef map[string]int64) Constraint {
	return Constraint{T: linMap(zs(coef), big.NewInt(k)), Eq: true}
}

// KNOWN ANSWERS, among them the ones only integrality decides: a system with a
// rational solution and no integer one.
func TestKnownSystems(t *testing.T) {
	type c = map[string]int64
	cases := []struct {
		name string
		cs   []Constraint
		want Result
	}{
		{"x ≥ 1 and x ≤ 0", []Constraint{ge(-1, c{"x": 1}), ge(0, c{"x": -1})}, Unsat},
		{"2x = 1", []Constraint{eq(-1, c{"x": 2})}, Unsat},
		{"3x + 2y = 1", []Constraint{eq(-1, c{"x": 3, "y": 2})}, Sat},
		{"x = 2y, x = 2z + 1: parity", []Constraint{eq(0, c{"x": 1, "y": -2}), eq(-1, c{"x": 1, "z": -2})}, Unsat},
		{"1 ≤ 2x ≤ 1", []Constraint{ge(-1, c{"x": 2}), ge(1, c{"x": -2})}, Unsat},
		{"0 ≤ x, 2x ≤ 1", []Constraint{ge(0, c{"x": 1}), ge(1, c{"x": -2})}, Sat},
		// Pugh 1991's example: 27 ≤ 11x + 13y ≤ 45 and −10 ≤ 7x − 9y ≤ 4 has
		// rational solutions and no integer one.
		{"Pugh's example", []Constraint{
			ge(-27, c{"x": 11, "y": 13}), ge(45, c{"x": -11, "y": -13}),
			ge(10, c{"x": 7, "y": -9}), ge(4, c{"x": -7, "y": 9}),
		}, Unsat},
		{"an unbounded variable", []Constraint{ge(-5, c{"x": 1, "y": 3})}, Sat},
		{"6x + 9y = 7: gcd 3 does not divide 7", []Constraint{eq(-7, c{"x": 6, "y": 9})}, Unsat},
		{"7x + 12y + 31z = 43 with bounds: z = 1, y = 1, x = 0", []Constraint{
			eq(-43, c{"x": 7, "y": 12, "z": 31}),
			ge(0, c{"x": 1}), ge(0, c{"y": 1}), ge(0, c{"z": 1}),
			ge(10, c{"x": -1}), ge(10, c{"y": -1}), ge(10, c{"z": -1}),
		}, Sat},
		{"no constraint", nil, Sat},
	}
	for _, tc := range cases {
		if got := Satisfiable(tc.cs); got != tc.want {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
	// parallel rows that meet are an equality, not a contradiction; the fault
	// reads them as one (PlantParallelTouching)
	meet := []Constraint{ge(-3, c{"x": 1}), ge(3, c{"x": -1}), ge(0, c{"x": 1, "y": 1}), ge(5, c{"x": -1, "y": -1})}
	if got := Satisfiable(meet); got != Sat {
		t.Errorf("x ≥ 3, x ≤ 3: %v, want sat", got)
	}
	PlantParallelTouching = true
	got := Satisfiable(meet)
	PlantParallelTouching = false
	if got != Unsat {
		t.Errorf("with meeting rows read as contradicting, x ≥ 3, x ≤ 3 should be unsat, so the witness can fail: %v", got)
	}
}

// AGAINST EXHAUSTIVE SEARCH. Random systems over three or four variables, each
// boxed in [−B, B] so that enumerating the box decides them exactly; equalities,
// coefficients up to 7 and constants up to 20, so that the dark shadow, the
// splinters and the mod-hat step are all reached. A fault in any of them gives a
// wrong answer here.
func TestAgainstExhaustiveSearch(t *testing.T) {
	const B = 4
	rng := rand.New(rand.NewSource(1))
	names := []string{"a", "b", "c", "d"}
	sat, unsat := 0, 0
	for n := 0; n < 4000; n++ {
		nv := 3 + rng.Intn(2)
		vars := names[:nv]
		var cs []Constraint
		for _, x := range vars {
			cs = append(cs, ge(B, map[string]int64{x: 1}), ge(B, map[string]int64{x: -1}))
		}
		for k := 0; k < 2+rng.Intn(3); k++ {
			coef := map[string]int64{}
			for _, x := range vars {
				if rng.Intn(3) > 0 {
					coef[x] = int64(rng.Intn(15) - 7)
				}
			}
			c := Constraint{T: linMap(zs(coef), big.NewInt(int64(rng.Intn(41)-20))), Eq: rng.Intn(4) == 0}
			cs = append(cs, c)
		}
		want := brute(cs, vars, B)
		got := Satisfiable(cs)
		if got == Unknown {
			t.Fatalf("system %d gave up: %v", n, cs)
		}
		if (got == Sat) != want {
			t.Fatalf("system %d: %v, exhaustive search says sat=%v\n%v", n, got, want, cs)
		}
		if want {
			sat++
		} else {
			unsat++
		}
	}
	if sat < 500 || unsat < 500 {
		t.Fatalf("the random systems are lopsided: %d sat, %d unsat", sat, unsat)
	}
}

func brute(cs []Constraint, vars []string, B int64) bool {
	val := map[string]int64{}
	var try func(i int) bool
	try = func(i int) bool {
		if i == len(vars) {
			for _, c := range cs {
				s := KOf(c.T).Int64() // the random systems' constants are small
				for _, xc := range c.T.Terms() {
					x, a := xc.X, xc.C
					s += a.n * val[x]
				}
				if c.Eq && s != 0 || !c.Eq && s < 0 {
					return false
				}
			}
			return true
		}
		for v := -B; v <= B; v++ {
			val[vars[i]] = v
			if try(i + 1) {
				return true
			}
		}
		return false
	}
	return try(0)
}

// A SHADOW'S ROWS ARE CHARGED: a step of Fourier–Motzkin does |lower|·|upper| + |rest| rows of work, so a question is bounded by
// the rows its shadows make, and past RowBudget its answer is Unknown. A dense system of five variables makes more than five hundred
// rows: under a budget of 500 it is Unknown, and with the shadows charged to nothing it is answered. THE PLANTED FAULT: the rows
// uncharged, the work its steps alone, as when a law's ∀∀∀ ran an hour (relevance_test.go).
func TestAShadowsRowsAreCharged(t *testing.T) {
	dense := func() []Constraint {
		vars := []string{"a", "b", "c", "d", "e"}
		var cs []Constraint
		seed := uint64(7)
		next := func(n int64) int64 {
			seed = seed*6364136223846793005 + 1442695040888963407
			return int64(seed>>33)%n - n/2
		}
		for i := 0; i < 16; i++ {
			c := Constraint{T: Const(20 + next(10))}
			for _, v := range vars {
				if a := next(7); a != 0 {
					c.T = c.T.Plus(Var(v), ZOf(a))
				}
			}
			cs = append(cs, c)
		}
		return cs
	}
	was := RowBudget
	defer func() { RowBudget = was }()
	if r := Satisfiable(dense()); r == Unknown {
		t.Fatalf("the dense system under the whole budget: %v, want an answer", r)
	}
	RowBudget = 500
	if r := Satisfiable(dense()); r != Unknown {
		t.Errorf("under 500 rows: %v, want unknown", r)
	}
	PlantShadowUncharged = true
	r := Satisfiable(dense())
	PlantShadowUncharged = false
	if r == Unknown {
		t.Error("PlantShadowUncharged: still unknown, so this test cannot see the charge")
	}
}
