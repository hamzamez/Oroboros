package core

import (
	"fmt"
	"strings"
	"testing"
)

// deltaTower is n definitions, each applying the one below it on both arms of a
// conditional: its normal form has one node, and reduced afresh at every
// occurrence it costs 2ⁿ.
func deltaTower(n int) string {
	var b strings.Builder
	b.WriteString("f0 = fn(c, x) { x }\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "f%d = fn(c, x) { if c { f%d(c, x) } else { f%d(x, x) } }\n", i, i-1, i-1)
	}
	fmt.Fprintf(&b, "t = fn(c, x) { f%d(c, x) }\n", n)
	return b.String()
}

// AN UNFOLDING COSTS ONCE (delta.go): the steps of a tower of n definitions grow
// with n and not with 2ⁿ. Planted: every occurrence reduced afresh, and they
// double at each definition.
func TestAnUnfoldingCostsOnce(t *testing.T) {
	steps := func(n int) int {
		forms, err := Read(deltaTower(n))
		if err != nil {
			t.Fatal(err)
		}
		prog, _, err := Load(forms)
		if err != nil {
			t.Fatal(err)
		}
		env := testEnv(prog, "if")
		for lo, hi := 1, 1<<22; ; {
			if lo == hi {
				return lo
			}
			m := (lo + hi) / 2
			nf, err := Normalize(prog.Defs["t"], env, m)
			if err != nil {
				lo = m + 1
				continue
			}
			if got := nf.String(); got != "(fn (c x) x)" {
				t.Fatalf("the tower of %d is %s", n, got)
			}
			hi = m
		}
	}
	a, b, c := steps(4), steps(8), steps(12)
	if c-b > b-a+1 {
		t.Errorf("a tower of 4, 8 and 12 takes %d, %d and %d steps: each definition should cost the same", a, b, c)
	}
	PlantDeltaUnshared = true
	defer func() { PlantDeltaUnshared = false }()
	pa, pb, pc := steps(4), steps(8), steps(12)
	if pc < 8*pb || pb < 8*pa {
		t.Errorf("with every occurrence reduced afresh the steps, %d, %d and %d, should double at each definition", pa, pb, pc)
	}
	t.Logf("steps at 4, 8 and 12 definitions: %d, %d, %d; reduced afresh %d, %d, %d", a, b, c, pa, pb, pc)
}

// A NORMAL FORM IS THE SAME WITH THE TABLE AND WITHOUT.
func TestAnUnfoldingIsItsDefinitionsNormalForm(t *testing.T) {
	nf := func() string {
		forms, err := Read(deltaTower(6) + "sum = fn(c, x) { add(f3(c, x), add(f5(x, c), g(f3(x, x)))) }\ng = fn(y) { add(y, f2(y, y)) }\n")
		if err != nil {
			t.Fatal(err)
		}
		prog, _, err := Load(forms)
		if err != nil {
			t.Fatal(err)
		}
		out, err := Normalize(prog.Defs["sum"], testEnv(prog, "if", "add"), DefaultFuel)
		if err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	with := nf()
	PlantDeltaUnshared = true
	defer func() { PlantDeltaUnshared = false }()
	if without := nf(); with != without {
		t.Errorf("with the table %s, without %s", with, without)
	}
}

// AN UNFOLDING IS A COPY (delta.go): a constant definition's value read at three
// places is three terms, as three reductions gave. Planted: the table's own term, and
// one application stands at two places.
func TestAnUnfoldingIsACopy(t *testing.T) {
	shared := func() int {
		forms, err := Read("e = add(m, add(m, 1))\nt = fn(n) { pair(e, pair(e, e)) }\n")
		if err != nil {
			t.Fatal(err)
		}
		prog, _, err := Load(forms)
		if err != nil {
			t.Fatal(err)
		}
		nf, err := Normalize(prog.Defs["t"], testEnv(prog, "add", "pair", "m"), DefaultFuel)
		if err != nil {
			t.Fatal(err)
		}
		if got := nf.String(); got != "(fn (n) (pair (add m (add m 1)) (pair (add m (add m 1)) (add m (add m 1)))))" {
			t.Fatalf("the residual is %s", got)
		}
		seen, twice := map[*Term]bool{}, 0
		var walk func(t *Term)
		walk = func(t *Term) {
			if t.Kind == KApp {
				if seen[t] {
					twice++
				}
				seen[t] = true
			}
			for _, k := range t.Kids {
				walk(k)
			}
		}
		walk(nf)
		return twice
	}
	if n := shared(); n != 0 {
		t.Errorf("%d applications of the residual stand at two places", n)
	}
	PlantDeltaShared = true
	defer func() { PlantDeltaShared = false }()
	if shared() == 0 {
		t.Error("with the table's own term given out some application should stand at two places, so the test can fail")
	}
}
