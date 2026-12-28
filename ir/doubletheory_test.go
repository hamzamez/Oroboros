package ir

import (
	"fmt"
	"math/big"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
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
	// and the two-digit lemma reading the digits' composition: without it the division by a word is undecided
	PlantQuotientNoCompose = true
	if tg, err := emit.LoadTarget(filepath.Join("..", "targets", "go")); err != nil {
		t.Fatal(err)
	} else if _, err := doubleCallee(tg, "divw"); err == nil {
		t.Error("PlantQuotientNoCompose: divw decided still, so this test cannot see the lemma's reading")
	}
	PlantQuotientNoCompose = false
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
		// the magnitude, and the 2-by-1 division with what puts a sign back: |x| of the signed reading as a residue; ⌊x / d⌋ and
		// x mod d of a natural x whose high digit is below d; −q where the high digit is negative; x mod d from |x|'s remainder
		if f, err := doubleCallee(tg, "abs"); err != nil {
			t.Errorf("%s: abs: %v", target, err)
		} else if target != "windows" {
			for _, x := range vals {
				xh, xl := digits(x)
				out, err := runResults(f, []cval{{i: xh}, {i: xl}})
				h, l := digits(new(big.Int).Abs(signed(x)))
				if err != nil || len(out) != 2 || out[0].i.Cmp(h) != 0 || out[1].i.Cmp(l) != 0 {
					t.Fatalf("%s: abs(%v) is %v (%v), want %v %v", target, x, out, err, h, l)
				}
			}
		}
		for _, d := range []int64{3, 7, 1000000007, 1<<62 - 1} {
			D := big.NewInt(d)
			for _, fn := range []string{"divq", "remq", "mods"} {
				f, err := doubleCallee(tg, fmt.Sprintf("%s~%d", fn, d))
				if err != nil {
					t.Errorf("%s: %s~%d: %v", target, fn, d, err)
					continue
				}
				if target == "windows" {
					continue
				}
				for _, x := range vals {
					xh, xl := digits(x)
					h := new(big.Int).Mod(xh, D) // the high digit below d
					n := new(big.Int).Add(new(big.Int).Mul(h, B), xl)
					var args []cval
					var want *big.Int
					switch fn {
					case "divq":
						args, want = []cval{{i: h}, {i: xl}}, new(big.Int).Quo(n, D)
					case "remq":
						args, want = []cval{{i: h}, {i: xl}}, new(big.Int).Rem(n, D)
					case "mods": // a magnitude's remainder r, the sign the high digit's
						r := new(big.Int).Mod(xl, D)
						args, want = []cval{{i: xh}, {i: r}}, r
						if signed(x).Sign() < 0 {
							want = new(big.Int).Mod(new(big.Int).Neg(r), D)
						}
					}
					out, err := runResults(f, args)
					if err != nil || len(out) != 1 || out[0].i == nil || out[0].i.Cmp(want) != 0 {
						t.Fatalf("%s: %s~%d(%v) is %v (%v), want %v", target, fn, d, args, out, err, want)
					}
				}
			}
		}
		// a quotient kept in two digits, of any dividend, by the kernel's division and by the reciprocal; the sign put back on two digits
		for _, d := range []int64{1, 3, 7, 1000000007, 1<<62 - 1} {
			for _, fn := range []string{"equo", "equor"} {
				f, err := doubleCallee(tg, fmt.Sprintf("%s~%d", fn, d))
				if err != nil {
					t.Errorf("%s: %s~%d: %v", target, fn, d, err)
					continue
				}
				if target == "windows" {
					continue
				}
				for _, x := range vals {
					xh, xl := digits(x)
					h, l := digits(new(big.Int).Quo(x, big.NewInt(d)))
					out, err := runResults(f, []cval{{i: xh}, {i: xl}})
					if err != nil || len(out) != 2 || out[0].i.Cmp(h) != 0 || out[1].i.Cmp(l) != 0 {
						t.Fatalf("%s: %s~%d(%v) is %v (%v), want %v %v", target, fn, d, x, out, err, h, l)
					}
				}
			}
		}
		if f, err := doubleCallee(tg, "esgn"); err != nil {
			t.Errorf("%s: esgn: %v", target, err)
		} else if target != "windows" {
			for _, x := range vals {
				qh, ql := digits(x)
				for _, high := range []*big.Int{big.NewInt(0), new(big.Int).Sub(B, big.NewInt(1))} {
					h, l := qh, ql
					if high.Sign() > 0 {
						h, l = digits(new(big.Int).Mod(new(big.Int).Neg(x), new(big.Int).Mul(B, B)))
					}
					out, err := runResults(f, []cval{{i: high}, {i: qh}, {i: ql}})
					if err != nil || len(out) != 2 || out[0].i.Cmp(h) != 0 || out[1].i.Cmp(l) != 0 {
						t.Fatalf("%s: esgn(%v, %v) is %v (%v), want %v %v", target, high, x, out, err, h, l)
					}
				}
			}
		}
		// a digit read signed
		if f, err := doubleCallee(tg, "sread"); err != nil {
			t.Errorf("%s: sread: %v", target, err)
		} else if target != "windows" {
			for _, x := range vals {
				_, xl := digits(x)
				want := new(big.Int).Set(xl)
				if xl.Cmp(new(big.Int).Lsh(big.NewInt(1), 63)) >= 0 {
					want.Sub(want, B)
				}
				out, err := runResults(f, []cval{{i: xl}})
				if err != nil || len(out) != 1 || out[0].i == nil || out[0].i.Cmp(want) != 0 {
					t.Fatalf("%s: sread(%v) is %v (%v), want %v", target, xl, out[0].i, err, want)
				}
			}
		}
		// the 2-by-1 division by a run-time word w (eshapes-research §2): ⌊x / w⌋ and x mod w of x = h·B + l with h < w, and a
		// signed x's remainder from its magnitude's, r < w its header's `where` (reducerdel-2026-12-06): stated nowhere, w − r's
		// set is unprovable and the evaluator refuses the instance (emit.PlantModwUnstated, below)
		r2 := rand.New(rand.NewSource(2))
		for _, fn := range []string{"divw", "remw", "modw"} {
			f, err := doubleCallee(tg, fn)
			if err != nil {
				t.Errorf("%s: %s: %v", target, fn, err)
				continue
			}
			if target == "windows" {
				continue
			}
			for _, x := range vals {
				xh, xl := digits(x)
				top := B
				if fn == "modw" {
					top = new(big.Int).Lsh(big.NewInt(1), 63)
				}
				w := new(big.Int).Add(new(big.Int).Rand(r2, new(big.Int).Sub(top, big.NewInt(1))), big.NewInt(1))
				h := new(big.Int).Mod(xh, w) // the high digit below w
				n := new(big.Int).Add(new(big.Int).Mul(h, B), xl)
				var args []cval
				var want *big.Int
				switch fn {
				case "divw":
					args, want = []cval{{i: h}, {i: xl}, {i: w}}, new(big.Int).Quo(n, w)
				case "remw":
					args, want = []cval{{i: h}, {i: xl}, {i: w}}, new(big.Int).Rem(n, w)
				case "modw":
					r := new(big.Int).Mod(xl, w)
					args, want = []cval{{i: xh}, {i: r}, {i: w}}, r
					if signed(x).Sign() < 0 {
						want = new(big.Int).Mod(new(big.Int).Neg(r), w)
					}
				}
				out, err := runResults(f, args)
				if err != nil || len(out) != 1 || out[0].i == nil || out[0].i.Cmp(want) != 0 {
					t.Fatalf("%s: %s(%v) is %v (%v), want %v", target, fn, args, out, err, want)
				}
			}
		}
		// the short division by a run-time word, of any natural x
		for _, fn := range []string{"equw", "remdw"} {
			f, err := doubleCallee(tg, fn)
			if err != nil {
				t.Errorf("%s: %s: %v", target, fn, err)
				continue
			}
			if target == "windows" {
				continue
			}
			for i, x := range vals {
				xh, xl := digits(x)
				w := new(big.Int).Add(new(big.Int).Rand(r2, new(big.Int).Sub(B, big.NewInt(1))), big.NewInt(1))
				if i%2 == 0 {
					w = big.NewInt(1 + r2.Int63n(9))
				}
				qh, ql := digits(new(big.Int).Quo(x, w))
				want := []*big.Int{qh, ql}
				if fn == "remdw" {
					want = []*big.Int{new(big.Int).Rem(x, w)}
				}
				out, err := runResults(f, []cval{{i: xh}, {i: xl}, {i: w}})
				if err != nil || len(out) != len(want) {
					t.Fatalf("%s: %s(%v, %v): %v, %v", target, fn, x, w, out, err)
				}
				for j := range want {
					if out[j].i.Cmp(want[j]) != 0 {
						t.Fatalf("%s: %s(%v, %v) is %v, want %v", target, fn, x, w, out, want)
					}
				}
			}
		}
		// shifts kept in E, x·2^k and ⌊x / 2^k⌋ of each reading, as residues, and the 2-adic or (eshapes-research §3)
		for _, k := range []int64{1, 40, 63, 64, 100, 127} {
			for _, fn := range []string{"eshl", "eshru", "eshrs"} {
				f, err := doubleCallee(tg, fmt.Sprintf("%s~%d", fn, k))
				if err != nil {
					t.Errorf("%s: %s~%d: %v", target, fn, k, err)
					continue
				}
				if target == "windows" {
					continue
				}
				for _, x := range vals {
					xh, xl := digits(x)
					var z *big.Int
					switch fn {
					case "eshl":
						z = new(big.Int).Lsh(x, uint(k))
					case "eshru":
						z = new(big.Int).Rsh(new(big.Int).Mod(x, M), uint(k))
					case "eshrs":
						z = new(big.Int).Rsh(signed(x), uint(k)) // math/big's Rsh floors
					}
					h, l := digits(z)
					out, err := runResults(f, []cval{{i: xh}, {i: xl}})
					if err != nil || len(out) != 2 || out[0].i.Cmp(h) != 0 || out[1].i.Cmp(l) != 0 {
						t.Fatalf("%s: %s~%d(%v) is %v (%v), want %v %v", target, fn, k, x, out, err, h, l)
					}
				}
			}
		}
		if f, err := doubleCallee(tg, "eor"); err != nil {
			t.Errorf("%s: eor: %v", target, err)
		} else if target != "windows" {
			for i, x := range vals {
				y := vals[(i*7+3)%len(vals)]
				xh, xl := digits(x)
				yh, yl := digits(y)
				h, l := digits(new(big.Int).Or(new(big.Int).Mod(x, M), new(big.Int).Mod(y, M)))
				out, err := runResults(f, []cval{{i: xh}, {i: xl}, {i: yh}, {i: yl}})
				if err != nil || len(out) != 2 || out[0].i.Cmp(h) != 0 || out[1].i.Cmp(l) != 0 {
					t.Fatalf("%s: eor(%v, %v) is %v (%v), want %v %v", target, x, y, out, err, h, l)
				}
			}
		}
		if f, err := doubleCallee(tg, "sgn"); err != nil {
			t.Errorf("%s: sgn: %v", target, err)
		} else if target != "windows" {
			for _, x := range vals {
				xh, xl := digits(x)
				q := new(big.Int).Rsh(xl, 1) // a magnitude below 2^63
				want := q
				if signed(x).Sign() < 0 {
					want = new(big.Int).Neg(q)
				}
				out, err := runResults(f, []cval{{i: xh}, {i: q}})
				if err != nil || len(out) != 1 || out[0].i == nil || out[0].i.Cmp(want) != 0 {
					t.Fatalf("%s: sgn(%v, %v) is %v (%v), want %v", target, xh, q, out, err, want)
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

// MODW OWES r < w (reducerdel-2026-12-06): x mod w from |x|'s remainder r is w − r where x < 0, in its result's set only under
// r < w. The reducer's instance had not decided the result's set, the evaluator's does: with the `where` planted away
// (emit.PlantModwUnstated) the instance is refused.
func TestModwOwesItsRemainderBelowW(t *testing.T) {
	emit.PlantModwUnstated = true
	defer func() { emit.PlantModwUnstated = false }()
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"}) // the instances are memoized by the target
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doubleCallee(tg, "modw"); err == nil || !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("modw with no r < w: want its result's set unproven, got %v", err)
	}
}
