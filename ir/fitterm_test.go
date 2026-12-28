package ir

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// fitHost is the stated meaning of the hosts' bignum operations the fits'
// terms call (targets/*/bigint.oro): each host's own sign, length and shift,
// and its overflow into ∅.
func fitHost(name string, args []cval) ([]cval, bool) {
	abs := func(x *big.Int) *big.Int { return new(big.Int).Abs(x) }
	switch name {
	case "go.big-sign", "java.big-signum":
		return []cval{{i: big.NewInt(int64(args[0].i.Sign()))}}, true
	case "go.big-bitlen":
		return []cval{{i: big.NewInt(int64(abs(args[0].i).BitLen()))}}, true // math/big: the magnitude's
	case "java.big-bitlength":
		// ⌈log₂(x < 0 ? −x : x + 1)⌉, the two's complement length
		x := args[0].i
		if x.Sign() < 0 {
			x = new(big.Int).Sub(new(big.Int).Neg(x), big.NewInt(1))
		}
		return []cval{{i: big.NewInt(int64(x.BitLen()))}}, true
	case "java.big-lowest-set-bit":
		if args[0].i.Sign() == 0 {
			return []cval{{i: big.NewInt(-1)}}, true
		}
		return []cval{{i: big.NewInt(int64(abs(args[0].i).TrailingZeroBits()))}}, true
	case "js.big-shr":
		return []cval{{i: new(big.Int).Rsh(args[0].i, uint(args[1].i.Int64()))}}, true // floors, as BigInt's >>
	case "js.big-abs":
		return []cval{{i: abs(args[0].i)}}, true
	case "js.big-is-zero":
		return []cval{{b: args[0].i.Sign() == 0}}, true
	case "go.bignum-overflow", "java.bignum-overflow", "js.bignum-overflow":
		panic(errTrap)
	}
	return nil, false
}

func runFit(f *Func, args []cval) (cval, error) {
	in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, host: fitHost}
	for i, p := range f.Params {
		in.bind(p, args[i])
	}
	var out cval
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				if e, ok := r.(error); ok {
					err = e
					return
				}
				err = fmt.Errorf("%v", r)
			}
		}()
		if ex := in.region(f.Body); len(ex.args) > 0 {
			out = ex.args[0]
		}
	}()
	return out, err
}

// A FIT IS THE PARTIAL IDENTITY (templates-research §2): fit_k = id on
// [0, 2ᵏ), fit_signed_k = id on (−2ᵏ, 2ᵏ), ⊥ elsewhere, and trap_if = 0 on {0},
// ⊥ elsewhere. Each host's term (lang.big_fit, over its own sign, length or
// shift) is run on values around ±2ᵏ and must be exactly that. THE PLANTED
// FAULT, at each fit: its declared form printed for its checked one, the
// identity, which returns a value outside the set (realize.go's
// PlantCallCheckUnread, seen by cmd/build's TestAFitsCheckIsItsMeaning).
func TestAFitIsThePartialIdentity(t *testing.T) {
	t.Parallel()
	one := big.NewInt(1)
	pow := func(k int64) *big.Int { return new(big.Int).Lsh(one, uint(k)) }
	for _, host := range []string{"go", "js", "java"} {
		tg, err := emit.LoadTargetLayers(host, []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			name string
			in   func(x *big.Int, k int64) bool
		}{
			{"big-fit", func(x *big.Int, k int64) bool { return x.Sign() >= 0 && x.Cmp(pow(k)) < 0 }},
			{"big-fit-signed", func(x *big.Int, k int64) bool { return new(big.Int).Abs(x).Cmp(pow(k)) < 0 }},
		} {
			def := tg.Prims.At(c.name).Checked
			if !tg.IsDefinition(def) {
				t.Errorf("%s: %s's checked form %q is no term", host, c.name, def)
				continue
			}
			inst, err := Instance(tg, def)
			if err != nil {
				t.Errorf("%s: %s: %v", host, def, err)
				continue
			}
			for _, k := range []int64{0, 1, 5, 63, 64, 200} {
				for _, d := range []int64{-1, 0, 1} {
					for _, sign := range []int64{1, -1} {
						for _, x := range []*big.Int{new(big.Int).Add(pow(k), big.NewInt(d)), big.NewInt(d), pow(k + 5)} {
							x = new(big.Int).Mul(x, big.NewInt(sign))
							got, err := runFit(inst, []cval{{i: x}, {i: big.NewInt(k)}})
							switch want := c.in(x, k); {
							case want && (err != nil || got.i == nil || got.i.Cmp(x) != 0):
								t.Errorf("%s: %s(%s, %d) is %s, the term gave %v, %v", host, c.name, x, k, x, got.i, err)
							case !want && err != errTrap:
								t.Errorf("%s: %s(%s, %d) is outside the set, the term gave %v, %v", host, c.name, x, k, got.i, err)
							}
						}
					}
				}
			}
		}
		inst, err := Instance(tg, tg.Prims.At("trap-if").Checked)
		if err != nil {
			t.Errorf("%s: trap-if: %v", host, err)
			continue
		}
		for _, a := range []int64{-5, -1, 0, 1, 7} {
			got, err := runFit(inst, []cval{{i: big.NewInt(a)}})
			if a == 0 && (err != nil || got.i == nil || got.i.Sign() != 0) || a != 0 && err != errTrap {
				t.Errorf("%s: trap-if(%d): %v, %v", host, a, got.i, err)
			}
		}
	}
}

// WHAT TWO WORDS HOLD IS ASKED OF WHAT IS KNOWN (fit.go): no loop's invariants are searched for a question whose answer would save a word, the most a question costs, where the double word's selection takes the value; where it does not, they are.
func TestAQuestionOfTwoWordsIsNotSearchedFor(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	searched := func(ty string) int {
		p, err := Read(`(ir 1 (target windows) (stage A) (ops const add mul div lt loop yield break continue branch)
  (func f (params (%0 (int 0 4294967295)) (%1 (int 0 9))) (results int)
    (region (val (%2 int) (const 0))
      (val (%3 int) (loop (init %2) (region (params (%4 int)) (val (%5 bool) (lt %4 %1))
        (branch %5 (region (val (%6 int) (const 1)) (val (%7 int) (add %4 %6)) (continue %7)) (region (break %4))))))
      (val (%8 ` + ty + `) (mul %0 %0)) (val (%9 int) (mul %8 %3)) (val (%10 int) (const 4611686018427387904)) (val (%11 int) (div %9 %10)) (yield %11))))`)
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		Decide(tg, f, false)
		was := Searches.Get()
		AskFits(tg, f, nil)
		return Searches.Get() - was
	}
	if n := searched("int"); n != 0 {
		t.Errorf("a product of two words in two words: %d searches", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantEveryQuestionSought = true
	n := searched("int")
	PlantEveryQuestionSought = false
	if n == 0 {
		t.Error("with every question searched for, none is")
	}
}
