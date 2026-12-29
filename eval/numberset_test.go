package eval

import (
	"fmt"
	"math/big"
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A SET OF NUMBERS IS A PART OF ANOTHER WHEN EACH OF ITS NUMBERS IS IN IT (eval/numberset.go): of small sets every number is listed, by the definition of each kind, and looked for in the other.
func TestASetOfNumbersIsInAnother(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	prog := &Program{Resolved: &core.Resolved{}, Target: &emit.Target{}}
	// the numbers of a set, from its definition: n/d, or m·2^e with |m| < 2^p and e from emin - p + 1 to emax - p + 1
	type listed struct {
		ty string
		of map[string]bool
	}
	draw := func() listed {
		lo := r.Intn(13) - 6
		hi := lo + r.Intn(9)
		if r.Intn(4) == 0 {
			hi = lo
		}
		in := func(x *big.Rat) bool {
			return x.Cmp(big.NewRat(int64(lo), 1)) >= 0 && x.Cmp(big.NewRat(int64(hi), 1)) <= 0
		}
		of := map[string]bool{}
		switch r.Intn(3) {
		case 0:
			for n := lo; n <= hi; n++ {
				of[big.NewRat(int64(n), 1).String()] = true
			}
			return listed{fmt.Sprintf("int %d %d", lo, hi), of}
		case 1:
			d := []int{1, 2, 3, 4, 6, 8, 10, 12, 16, 64}[r.Intn(10)]
			for n := lo * d; n <= hi*d; n++ {
				of[big.NewRat(int64(n), int64(d)).String()] = true
			}
			return listed{core.GridType(big.NewInt(int64(d)), big.NewInt(int64(lo)), big.NewInt(int64(hi))), of}
		}
		p, emin := 1+r.Intn(4), -r.Intn(4)
		emax := emin + r.Intn(5)
		whole, least, most := r.Intn(3) == 0, new(big.Rat), new(big.Rat)
		for m := -(1<<p - 1); m < 1<<p; m++ {
			for e := emin - p + 1; e <= emax-p+1; e++ {
				x := new(big.Rat).SetInt64(int64(m))
				for k := e; k > 0; k-- {
					x.Mul(x, big.NewRat(2, 1))
				}
				for k := e; k < 0; k++ {
					x.Mul(x, big.NewRat(1, 2))
				}
				if whole || in(x) {
					if len(of) == 0 || x.Cmp(least) < 0 {
						least = x
					}
					if len(of) == 0 || x.Cmp(most) > 0 {
						most = x
					}
					of[x.String()] = true
				}
			}
		}
		if len(of) == 0 {
			return listed{}
		}
		return listed{core.FloatType(core.Grid{Kind: 'f', P: p, Emin: emin, Emax: emax}, least, most), of}
	}
	wrong := func() (bad string, yes, no, unknown int) {
		for range 60000 {
			a, b := draw(), draw()
			if a.ty == "" || b.ty == "" {
				continue
			}
			want := true
			for x := range a.of {
				want = want && b.of[x]
			}
			is, known := prog.included(a.ty, b.ty)
			switch {
			case !known:
				unknown++
			case is != want:
				bad = fmt.Sprintf("%s ⊆ %s is %v, and answered %v", core.ShowSet(a.ty), core.ShowSet(b.ty), want, is)
			case is:
				yes++
			default:
				no++
			}
		}
		return
	}
	bad, yes, no, unknown := wrong()
	if bad != "" {
		t.Error(bad)
	}
	if yes < 1000 || no < 1000 || unknown*50 > yes+no {
		t.Errorf("%d are parts, %d are not and %d are not known: too few of one, or too many not known", yes, no, unknown)
	}
	t.Logf("%d are parts, %d are not, %d are not known", yes, no, unknown)
	for _, c := range []struct {
		s, t string
		want bool
	}{
		{"int", core.NumType, true}, {core.NumType, "int", false}, {core.F64Name, core.NumType, true}, {"int", core.F64Name, false}, {core.F64Name, "int", false},
		{"int 0 9007199254740992", core.F64Name, true}, {"int 0 9007199254740994", core.F64Name, false}, {"int 9007199254740994 9007199254740994", core.F64Name, true},
		{"fixed 100 0 1", core.F64Name, false}, {"fixed 100 0 1", "float 24 -126 127", false}, {"float 24 -126 127", core.F64Name, true}, {core.F64Name, "float 24 -126 127", false},
		{"int 0 9", "string", false}, {"bool", core.NumType, false},
	} {
		if is, known := prog.included(c.s, c.t); !known || is != c.want {
			t.Errorf("%s ⊆ %s: %v, known %v", core.ShowSet(c.s), core.ShowSet(c.t), is, known)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantIntsNoNumbers = true
	defer func() { PlantIntsNoNumbers = false }()
	if bad, _, _, _ := wrong(); bad == "" {
		t.Error("integers taken for no numbers: nothing is answered wrong")
	}
}
