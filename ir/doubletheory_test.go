package ir

import (
	"fmt"
	"math/big"
	"math/rand"
	"path/filepath"
	"testing"

	"oroboros/emit"
)

// runResults runs f and returns every result of its exit.
func runResults(f *Func, args []cval) ([]cval, error) {
	in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}}
	for i, p := range f.Params {
		in.bind(p, args[i])
	}
	var out []cval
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
		out = in.region(f.Body).args
	}()
	return out, err
}

// THE DOUBLE WORD'S THEORY IS ℤ/2^128's (iota-research §3.1): each operation of emit/double.oro, an instance decided under its
// digits' set on each target with the double word, run by the IR's interpreter over ℤ on edge values and random ones, answers what
// ℤ/2^128 answers, the orders by both readings.
func TestTheDoubleWordsTheoryIsTheIntegers(t *testing.T) {
	B := new(big.Int).Lsh(big.NewInt(1), 64)
	M := new(big.Int).Lsh(big.NewInt(1), 128)
	half := new(big.Int).Lsh(big.NewInt(1), 127)
	digits := func(x *big.Int) (h, l *big.Int) {
		x = new(big.Int).Mod(x, M)
		h, l = new(big.Int).QuoRem(x, B, new(big.Int))
		return h, l
	}
	signed := func(x *big.Int) *big.Int { // the signed reading of a residue
		if x.Cmp(half) >= 0 {
			return new(big.Int).Sub(x, M)
		}
		return x
	}
	r := rand.New(rand.NewSource(1))
	var vals []*big.Int
	for _, s := range []string{"0", "1", "18446744073709551615", "18446744073709551616", "170141183460469231731687303715884105727",
		"170141183460469231731687303715884105728", "340282366920938463463374607431768211455"} {
		v, _ := new(big.Int).SetString(s, 10)
		vals = append(vals, v)
	}
	for i := 0; i < 24; i++ {
		vals = append(vals, new(big.Int).Rand(r, M))
	}
	// the planted fault first, on a target of its own (an instance is cached by its target): a sum must come out wrong
	emit.PlantDoubleNoCarry = true
	if tg, err := emit.LoadTarget(filepath.Join("..", "targets", "go")); err != nil {
		t.Fatal(err)
	} else if f, err := doubleCallee(tg, "add"); err != nil {
		t.Fatal(err)
	} else {
		x, _ := new(big.Int).SetString("18446744073709551615", 10)
		xh, xl := digits(x)
		out, _ := runResults(f, []cval{{i: xh}, {i: xl}, {i: big.NewInt(0)}, {i: big.NewInt(1)}})
		if len(out) == 2 && out[0].i != nil && out[0].i.Sign() != 0 {
			t.Error("PlantDoubleNoCarry: the sum carries still, so this test cannot see the fault")
		}
	}
	emit.PlantDoubleNoCarry = false
	for _, target := range []string{"go", "java", "windows"} {
		tg, err := emit.LoadTarget(filepath.Join("..", "targets", target))
		if err != nil {
			t.Fatal(err)
		}
		// a shift and a remainder by 2^k of a natural: ⌊x / 2^k⌋ mod 2^64, x mod 2^k
		for _, fn := range []string{"shrq", "remp", "shrs", "rems"} {
			for _, k := range []int64{1, 40, 63} {
				if fn == "rems" && k == 63 {
					k = 62 // 2^63 is no word: a truncated remainder by it is taken at k <= 62 (expanddouble.go)
				}
				f, err := doubleCallee(tg, fmt.Sprintf("%s~%d", fn, k))
				if err != nil {
					t.Errorf("%s: %s~%d: %v", target, fn, k, err)
					continue
				}
				if target == "windows" {
					continue // decided; U's shifts are LLVM's realized terms there, which the interpreter does not model, and
					// windows keeps E as its own i128
				}
				for _, x := range vals {
					xh, xl := digits(x)
					out, err := runResults(f, []cval{{i: xh}, {i: xl}})
					if err != nil {
						t.Fatalf("%s: %s(%v, %d): %v", target, fn, x, k, err)
					}
					p := new(big.Int).Lsh(big.NewInt(1), uint(k))
					want := new(big.Int).Mod(new(big.Int).Quo(x, p), B)
					switch fn {
					case "remp":
						want = new(big.Int).Mod(x, p)
					case "shrs": // trunc(x / 2^k) of the signed reading, its low digit
						want = new(big.Int).Mod(new(big.Int).Quo(signed(x), p), B)
					case "rems": // the signed reading's truncated remainder, a word
						want = new(big.Int).Rem(signed(x), p)
					}
					if len(out) != 1 || out[0].i == nil || out[0].i.Cmp(want) != 0 {
						t.Fatalf("%s: %s(%v, %d) is %v, want %v", target, fn, x, k, out, want)
					}
				}
			}
		}
		for _, fn := range []string{"add", "sub", "mul", "neg", "ltu", "lts", "eq"} {
			f, err := doubleCallee(tg, fn)
			if err != nil {
				t.Errorf("%s: %s: %v", target, fn, err)
				continue
			}
			for _, x := range vals {
				for _, y := range vals {
					xh, xl := digits(x)
					yh, yl := digits(y)
					args := []cval{{i: xh}, {i: xl}, {i: yh}, {i: yl}}
					if fn == "neg" {
						args = args[:2]
					}
					out, err := runResults(f, args)
					if err != nil {
						t.Fatalf("%s: %s(%v, %v): %v", target, fn, x, y, err)
					}
					var want []cval
					switch fn {
					case "add", "sub", "mul", "neg":
						var z *big.Int
						switch fn {
						case "add":
							z = new(big.Int).Add(x, y)
						case "sub":
							z = new(big.Int).Sub(x, y)
						case "mul":
							z = new(big.Int).Mul(x, y)
						case "neg":
							z = new(big.Int).Neg(x)
						}
						h, l := digits(z)
						want = []cval{{i: h}, {i: l}}
					case "ltu":
						want = []cval{{b: x.Cmp(y) < 0}}
					case "lts":
						want = []cval{{b: signed(x).Cmp(signed(y)) < 0}}
					case "eq":
						want = []cval{{b: x.Cmp(y) == 0}}
					}
					if len(out) != len(want) {
						t.Fatalf("%s: %s answers %d value(s), want %d", target, fn, len(out), len(want))
					}
					for k := range want {
						got, w := out[k], want[k]
						if w.i != nil && (got.i == nil || got.i.Cmp(w.i) != 0) || w.i == nil && got.b != w.b {
							t.Fatalf("%s: %s(%v, %v): result %d is %v, want %v", target, fn, x, y, k, got, w)
						}
					}
					if fn == "neg" {
						break
					}
				}
			}
		}
	}
}
