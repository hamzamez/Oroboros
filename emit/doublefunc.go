package emit

import (
	_ "embed"
	"fmt"
	"math/big"
	"math/bits"
	"strconv"
	"strings"

	"oroboros/core"
)

// E, THE DOUBLE WORD, AS A THEORY (iota-research §3.1): its operations over two digits of the unsigned word, written in the
// language (double.oro), each instance checked once as a theory, as K(ℕ*)'s are (ADR 0035).
//
//go:embed double.oro
var doubleSrc string

// doublePrefix is the module double.oro is read as.
const doublePrefix = "dbl/e."

// digitSet is a digit's set, the unsigned word's.
const digitSet = "int 0 18446744073709551615"

// doubleSigs are the theory's operations: each digit parameter's set and the results.
var doubleSigs = map[string]struct{ params, results []string }{
	"add":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"sub":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"mul":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"neg":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"ltu":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{"bool"}},
	"lts":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{"bool"}},
	"eq":   {[]string{digitSet, digitSet, digitSet, digitSet}, []string{"bool"}},
	"leu":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{"bool"}},
	"ne":   {[]string{digitSet, digitSet, digitSet, digitSet}, []string{"bool"}},
	"shrq": {[]string{digitSet, digitSet}, []string{digitSet}}, // shrq~k, k its constant first parameter
	"remp": {[]string{digitSet, digitSet}, []string{digitSet}},
	"shrs": {[]string{digitSet, digitSet}, []string{digitSet}},
	"rems": {[]string{digitSet, digitSet}, []string{"int -9223372036854775808 9223372036854775807"}},
	"abs":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	// divq~d, remq~d and mods~d: the high digit, and mods' remainder, in [0, d − 1] (bySpecial)
	"divq": {[]string{"", digitSet}, []string{digitSet}},
	"remq": {[]string{"", digitSet}, []string{""}},
	// divqr~d and remqr~d: the same, by d's reciprocal; the instance's second constant, s, is d's leading zeros (doubleFunc)
	"divqr": {[]string{"", digitSet}, []string{digitSet}},
	"remqr": {[]string{"", digitSet}, []string{""}},
	"sgn":   {[]string{digitSet, "int 0 9223372036854775807"}, []string{"int -9223372036854775807 9223372036854775807"}},
	"sgnr":  {[]string{digitSet, digitSet}, []string{"int -9223372036854775808 9223372036854775807"}},
	"mods":  {[]string{digitSet, ""}, []string{""}},
	"sread": {[]string{digitSet}, []string{"int -9223372036854775808 9223372036854775807"}},
	"ones":  {nil, []string{digitSet}},
	"divw":  {[]string{digitSet, digitSet, "int 1 18446744073709551615"}, []string{digitSet}},
	"remw":  {[]string{digitSet, digitSet, "int 1 18446744073709551615"}, []string{digitSet}},
	"eshl":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}}, // eshl~k
	"eshru": {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"eshrs": {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"eor":   {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"eand":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"exor":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"enot":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"erem":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}}, // erem~k
	"modw":  {[]string{digitSet, "int 0 9223372036854775806", "int 1 9223372036854775807"}, []string{"int 0 9223372036854775806"}},
}

// DigitWidth is the width of the theory's digit on tgt, its parameter: the unsigned word's 64 where the target holds it as one
// word (E over U), the browser's 32 where it holds U itself as a pair of digits (ADR 0151), the theory then U's own.
func DigitWidth(tgt *Target) int {
	if tgt.Word.Pair {
		return 32
	}
	return 64
}

// atWidth is a set of the theory's signature, written at width 64, at width w: each bound near 2^64 or ±2^63 moved by the same
// distance from 2^w or ±2^(w−1), so a digit's set, a signed digit's and a magnitude's below the top keep their place.
func atWidth(set string, w int) string {
	if w == 64 {
		return set
	}
	two64, two63 := new(big.Int).Lsh(big.NewInt(1), 64), new(big.Int).Lsh(big.NewInt(1), 63)
	tw, tw1 := new(big.Int).Lsh(big.NewInt(1), uint(w)), new(big.Int).Lsh(big.NewInt(1), uint(w-1))
	near := big.NewInt(16)
	fs := strings.Fields(set)
	for i, f := range fs {
		x, ok := new(big.Int).SetString(f, 10)
		if !ok {
			continue
		}
		ax := new(big.Int).Abs(x)
		for _, top := range []struct{ from, to *big.Int }{{two64, tw}, {two63, tw1}} {
			d := new(big.Int).Sub(top.from, ax)
			if d.Sign() >= 0 && d.Cmp(near) <= 0 {
				y := new(big.Int).Sub(top.to, d)
				if x.Sign() < 0 {
					y.Neg(y)
				}
				fs[i] = y.String()
				break
			}
		}
	}
	return strings.Join(fs, " ")
}

// mapSets is sets at width w.
func mapSets(sets []string, w int) []string {
	out := make([]string, len(sets))
	for i, s := range sets {
		out[i] = atWidth(s, w)
	}
	return out
}

// bySpecial fills a signature's sets that depend on the instance's constant d: the high digit below d, a remainder in [0, d − 1].
func bySpecial(sets []string, d int64) []string {
	out := append([]string(nil), sets...)
	for i, s := range out {
		if s == "" {
			out[i] = fmt.Sprintf("int 0 %d", d-1)
		}
	}
	return out
}

// PlantDoubleConstUnowed takes a constant digit without its parameter's set: a constant outside its digit's set
// (TestADoubleWordInstanceAtAConstantOwesItsSet): remq~7 at 9 would break the kernel's precondition h < d.
var PlantDoubleConstUnowed bool

// PlantRecipOneCorrection drops the reciprocal division's first correction, r > q0 (TestTheDivisionByAnInvariantIsItsReciprocal):
// where the estimate is one too large, the remainder wraps below 0 and the quotient comes out wrong.
var PlantRecipOneCorrection bool

// PlantDoubleNoCarry drops the theory's carry out of a sum's low digit: TestTheDoubleWordsTheoryIsTheIntegers must see a wrong sum.
var PlantDoubleNoCarry bool

type doubleKey struct{ fn string }

// PlantPairKernelHost multiplies two of the pair's digits as the host's product, as the theory at width 64 does: on JavaScript a
// product of two 32-bit digits passes the word, 2^53, so the decision refuses it (TestThePairIsItsTheory).
var PlantPairKernelHost bool

// DoubleFunc is the theory's operation fn on tgt, checked once: its term and signature. fn~k is fn specialized to its first
// parameter k, a constant at every site (shrq~40).
func DoubleFunc(tgt *Target, fn string) (*LimbInstance, error) {
	key := doubleKey{fn}
	if v, ok := tgt.Cache().Load(key); ok {
		if err, bad := v.(error); bad {
			return nil, err
		}
		return v.(*LimbInstance), nil
	}
	inst, err := doubleFunc(tgt, fn)
	if err != nil {
		tgt.Cache().Store(key, err)
		return nil, err
	}
	tgt.Cache().Store(key, inst)
	return inst, nil
}

func doubleFunc(tgt *Target, fn string) (*LimbInstance, error) {
	whole := fn
	fn, mask, masked := strings.Cut(fn, "@")
	fn, kArg, special := strings.Cut(fn, "~")
	var pre []*core.Term
	if special {
		k, err := strconv.ParseInt(kArg, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("the double word's %s~%s: %v", fn, kArg, err)
		}
		pre = append(pre, core.Int(k))
		// A NORMALIZED DIVISOR'S SHIFT, s = clz(d), the instance's second constant: no operation of the language counts a
		// word's leading zeros, and s is a constant wherever d is
		if (fn == "divqr" || fn == "remqr") && k > 0 {
			pre = append(pre, core.Int(int64(bits.LeadingZeros64(uint64(k))-(64-DigitWidth(tgt)))))
		}
	}
	ty, ok := doubleSigs[fn]
	if !ok {
		return nil, fmt.Errorf("the double word's theory has no %s", fn)
	}
	w := DigitWidth(tgt)
	ty.params, ty.results = mapSets(ty.params, w), mapSets(ty.results, w)
	if special {
		if d := pre[0].Int; d > 0 {
			ty.params, ty.results = bySpecial(ty.params, d), bySpecial(ty.results, d)
		}
	}
	for _, s := range append(append([]string(nil), ty.params...), ty.results...) {
		if s == "" {
			return nil, fmt.Errorf("the double word's %s needs its constant, %s~d", fn, fn)
		}
	}
	// A CONSTANT DIGIT IS STATIC (fn@x_x_0_0): the instance at it is fn partially evaluated, λ(the others). fn … c …, which the
	// reducer folds exactly (ADR 0156); the constant is owed in its parameter's set, which the instance no longer assumes
	var konst []*core.Term // per digit parameter: its constant, or nil
	if masked {
		parts := strings.Split(mask, "_")
		if len(parts) != len(ty.params) {
			return nil, fmt.Errorf("the double word's %s: %d positions for %d digits", whole, len(parts), len(ty.params))
		}
		konst = make([]*core.Term, len(parts))
		var free []string
		for i, part := range parts {
			if part == "x" {
				free = append(free, ty.params[i])
				continue
			}
			c, err := strconv.ParseInt(part, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("the double word's %s: %v", whole, err)
			}
			if lo, hi, ok := core.IntRangeBig(ty.params[i]); !PlantDoubleConstUnowed && (!ok || big.NewInt(c).Cmp(lo) < 0 || big.NewInt(c).Cmp(hi) > 0) {
				return nil, fmt.Errorf("the double word's %s: the constant %d is not in its digit's set, %s", whole, c, ty.params[i])
			}
			konst[i] = core.Int(c)
		}
		ty.params = free
	}
	fail := func(err error) error { return fmt.Errorf("the double word's %s does not check: %w", fn, err) }
	src := doubleSrc
	// THE INSTANCE AT THE TARGET'S DIGIT: the theory's parameter, its width, and whether the host multiplies two digits into two
	if w != 64 {
		src = strings.Replace(src, "\nwidth = 64\n", fmt.Sprintf("\nwidth = %d\n", w), 1)
		if !PlantPairKernelHost {
			src = strings.Replace(src, "\nkernel = true\n", "\nkernel = false\n", 1)
		}
	}
	if PlantDoubleNoCarry {
		src = strings.Replace(src, "(ah + bh + (s >> width))", "(ah + bh)", 1)
	}
	if PlantRecipOneCorrection {
		src = strings.Replace(src, "q2 = (q1 + c) mod b\n    r2 = (r1 + (c & n)) mod b", "q2 = q1\n    r2 = r1", 1)
	}
	forms, err := core.ReadModule(src, "emit/double.oro", "dbl/e")
	if err != nil {
		return nil, fmt.Errorf("the double word's theory does not parse: %w", err)
	}
	prog, _, err := core.Load(forms)
	if err != nil {
		return nil, fmt.Errorf("the double word's theory does not load: %w", err)
	}
	env, err := tgt.Env(prog)
	if err != nil {
		return nil, fmt.Errorf("the double word's theory does not cover on %s: %w", tgt.Name, err)
	}
	def, ok := prog.Defs[doublePrefix+fn]
	if !ok || def.Kind != core.KFn || len(def.Params) != len(pre)+max(len(ty.params), len(konst)) {
		return nil, fmt.Errorf("the double word's %s is not a function of %d parameter(s)", fn, len(pre)+len(ty.params))
	}
	// THE SPECIALIZATION IS AN η-EXPANSION, λx̄. f pre x̄, normalized, as K(ℕ*)'s is (libFunc), a constant digit in its place
	t := def
	if len(pre) > 0 || konst != nil {
		var xs []string
		app := append([]*core.Term{core.Name(doublePrefix + fn)}, pre...)
		for i, x := range def.Params[len(pre):] {
			if konst != nil && konst[i] != nil {
				app = append(app, konst[i])
				continue
			}
			xs = append(xs, x)
			app = append(app, core.Name(x))
		}
		t = core.Fn(xs, &core.Term{Kind: core.KApp, Kids: app})
	}
	nf, err := core.Normalize(t, env, core.DefaultFuel)
	if err != nil {
		return nil, fail(err)
	}
	sig := &core.Sig{}
	if len(ty.results) == 1 {
		sig.Result = ty.results[0]
	} else {
		sig.Results = ty.results
	}
	for i, p := range nf.Params {
		sig.Params = append(sig.Params, core.SigParam{Name: p, Type: ty.params[i]})
	}
	name := "dbl-" + fn
	if special {
		name += "~" + kArg
	}
	if masked {
		name += "@" + mask
	}
	if err := Check(tgt, name, nf); err != nil {
		return nil, fail(err)
	}
	if err := CheckAgainstSig(tgt, name, sig, nf); err != nil {
		return nil, fail(err)
	}
	return &LimbInstance{Name: fn, Term: nf, Sig: sig}, nil
}
