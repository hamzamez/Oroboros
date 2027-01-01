package presburger

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A MODEL IS FOUND FROM THE INSIDE OF THE TERMS OUT: congruences taken one of the other, with the numbers random number generators have, refuse no value of what goes in. Each system here has as many models as its first number has values; rounded in the
// order the variables were met, most are found none, and each went to the Omega test for half a minute (the raylib session's wall 60). PlantNoInward.
func TestAModelIsFoundFromTheInside(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	chain := func(n int) []*Formula {
		var fs []*Formula
		name := "n"
		divide := func(t Lin, d int64) (q, m Lin) { // t = d·q + m, 0 <= m < d
			q, m = Var("q("+name+")"), Var("r("+name+")")
			fs = append(fs, EqF(t.Add(q, -d).Add(m, -1)), Ge(m), Ge(Const(d-1).Add(m, -1)))
			return q, m
		}
		n0, k := Var("n"), Var("k")
		_, part := divide(n0, 1000)
		x := part.Scale(4096).Add(k, 8) // in 0..4 094 967, and past 2^20
		fs = append(fs, Ge(n0), Ge(Const(1<<40).Add(n0, -1)), Ge(k), Ge(Const(383).Add(k, -1)), Ge(x.Add(Const(1<<20+1), -1)))
		name = "k + r(n)"
		for i := 0; i < n; i++ {
			_, m := divide(x.Scale(1103515245+int64(r.Intn(1000))).Add(Const(int64(r.Intn(100000))), 1), 1<<31)
			name = "r(" + name + ")"
			hi, lo := divide(m, 1024)
			x = hi.Add(lo, 7919)
			name = fmt.Sprintf("q(%s) + 7919·r(%s)", name, name)
		}
		r.Shuffle(len(fs), func(i, j int) { fs[i], fs[j] = fs[j], fs[i] })
		return fs
	}
	var drawn [][]*Formula
	for i := 0; i < 60; i++ {
		drawn = append(drawn, chain(1+r.Intn(3)))
	}
	found := func() (n int) {
		for _, fs := range drawn {
			switch Quick(fs) {
			case Sat:
				n++
			case Unsat:
				t.Fatalf("%v has a model, and is refuted", fs)
			}
		}
		return n
	}
	with := found()
	t.Logf("%d of %d", with, len(drawn))
	if with < 54 {
		t.Errorf("of %d systems with a model, %d are found one", len(drawn), with)
	}
	if !planted.Due(t) {
		return
	}
	PlantNoInward = true
	defer func() { PlantNoInward = false }()
	without := found()
	t.Logf("without: %d", without)
	if without > 30 {
		t.Errorf("without it %d are found one, of %d", without, len(drawn))
	}
}
