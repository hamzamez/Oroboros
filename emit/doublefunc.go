package emit

import (
	_ "embed"
	"fmt"
	"math/big"
	"math/bits"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// doublePrefix is the module double.oro is read as.
const doublePrefix = "dbl/e."

// digitSet is a digit's set, the unsigned word's.
const digitSet = "int 0 18446744073709551615"

// countSet is a shift's count known at run time, [0, 2·w − 1] at the digit's width w (prepDouble).
const countSet = "count"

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
	// equo~d and equor~d: a quotient by d kept in two digits, any dividend; esgn its sign put back
	"equo":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"equor": {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"esgn":  {[]string{digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"sgn":   {[]string{digitSet, "int 0 9223372036854775807"}, []string{"int -9223372036854775807 9223372036854775807"}},
	"sgnr":  {[]string{digitSet, digitSet}, []string{"int -9223372036854775808 9223372036854775807"}},
	"mods":  {[]string{digitSet, ""}, []string{""}},
	"sread": {[]string{digitSet}, []string{"int -9223372036854775808 9223372036854775807"}},
	"ones":  {nil, []string{digitSet}},
	"divw":  {[]string{digitSet, digitSet, "int 1 18446744073709551615"}, []string{digitSet}},
	"equw":  {[]string{digitSet, digitSet, "int 1 18446744073709551615"}, []string{digitSet, digitSet}},
	"remdw": {[]string{digitSet, digitSet, "int 1 18446744073709551615"}, []string{digitSet}},
	"remw":  {[]string{digitSet, digitSet, "int 1 18446744073709551615"}, []string{digitSet}},
	"eshl":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}}, // eshl~k
	"eshru": {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"eshrs": {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"eor":   {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"eand":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"exor":  {[]string{digitSet, digitSet, digitSet, digitSet}, []string{digitSet, digitSet}},
	"enot":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}},
	"erem":  {[]string{digitSet, digitSet}, []string{digitSet, digitSet}}, // erem~k
	"vshl":  {[]string{digitSet, digitSet, countSet}, []string{digitSet, digitSet}},
	"vshru": {[]string{digitSet, digitSet, countSet}, []string{digitSet, digitSet}},
	"vshrs": {[]string{digitSet, digitSet, countSet}, []string{digitSet, digitSet}},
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

// PlantPairKernelHost multiplies two of the pair's digits as the host's product, as the theory at width 64 does: on JavaScript a
// product of two 32-bit digits passes the word, 2^53, so the decision refuses it (TestThePairIsItsTheory).
var PlantPairKernelHost bool

// DoubleEntry is the theory's operation fn on tgt as an entry point of its module, for the evaluator to stage (step 5(e2)): the
// module resolved, the entry's term (fn η-expanded at its constants, as DoubleFunc has it) and its header, whose parameters'
// sets the staging assumes and whose results' sets it decides as claims, as CheckAgainstSig does on the old path.
func DoubleEntry(tgt *Target, fn string) (*core.Resolved, *core.Term, *core.Sig, error) {
	d, err := prepDouble(tgt, fn)
	if err != nil {
		return nil, nil, nil, err
	}
	r, err := core.LoadResolved(d.forms, core.SearchPath(nil), tgt)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("the double word's theory does not load: %w", err)
	}
	t, err := d.term(r.Defs[doublePrefix+d.fn])
	if err != nil {
		return nil, nil, nil, err
	}
	return r, t, d.sig(t.Params), nil
}

// doublePrep is an instance's text and header, read off its name, before either staging.
type doublePrep struct {
	fn, name string
	forms    []core.Form
	pre      []*core.Term // the constants it is specialized to, in front
	konst    []*core.Term // per digit parameter: its constant, or nil
	params   []string     // the free digits' sets
	results  []string
}

// term is the instance as a function of its free digits: def itself, or λx̄. def pre x̄ with each constant digit in its place.
func (d *doublePrep) term(def *core.Term) (*core.Term, error) {
	if def == nil || def.Kind != core.KFn || len(def.Params) != len(d.pre)+max(len(d.params), len(d.konst)) {
		return nil, fmt.Errorf("the double word's %s is not a function of %d parameter(s)", d.fn, len(d.pre)+len(d.params))
	}
	if len(d.pre) == 0 && d.konst == nil {
		return def, nil
	}
	var xs []string
	app := append([]*core.Term{core.Name(doublePrefix + d.fn)}, d.pre...)
	for i, x := range def.Params[len(d.pre):] {
		if d.konst != nil && d.konst[i] != nil {
			app = append(app, d.konst[i])
			continue
		}
		xs = append(xs, x)
		app = append(app, core.Name(x))
	}
	return core.Fn(xs, &core.Term{Kind: core.KApp, Kids: app}), nil
}

// sig is the instance's header over its parameters' names.
func (d *doublePrep) sig(names []string) *core.Sig {
	sig := &core.Sig{}
	if len(d.results) == 1 {
		sig.Result = d.results[0]
	} else {
		sig.Results = d.results
	}
	for i, p := range names {
		sig.Params = append(sig.Params, core.SigParam{Name: p, Type: d.params[i]})
	}
	// modw(h, r, w) IS x mod w FROM |x|'s REMAINDER r, which is below w: w − r is in [1, w − 1] only under r < w, and its
	// result's set unprovable from the sets alone; the reducer's instance had not decided the result's set, the evaluator's
	// does (reducerdel-2026-12-06). PlantModwUnstated.
	if d.fn == "modw" && len(names) == 3 && !PlantModwUnstated {
		sig.Where = core.App(core.Name("<"), core.Name(names[1]), core.Name(names[2]))
		sig.Written = sig.Where
	}
	return sig
}

// PlantModwUnstated states no r < w on modw (ir's TestTheDoubleWordsTheoryIsTheIntegers).
var PlantModwUnstated bool

func prepDouble(tgt *Target, fn string) (*doublePrep, error) {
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
		if (fn == "divqr" || fn == "remqr" || fn == "equor") && k > 0 {
			pre = append(pre, core.Int(int64(bits.LeadingZeros64(uint64(k))-(64-DigitWidth(tgt)))))
		}
	}
	ty, ok := doubleSigs[fn]
	if !ok {
		return nil, fmt.Errorf("the double word's theory has no %s", fn)
	}
	w := DigitWidth(tgt)
	ty.params, ty.results = mapSets(ty.params, w), mapSets(ty.results, w)
	for i, s := range ty.params {
		if s == countSet {
			ty.params[i] = fmt.Sprintf("int 0 %d", 2*w-1)
		}
	}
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
	// THE THEORY IS THE TARGET'S (theorylibs-research): `dbl/e` in the layer of theories, its parameter, width and kernel, the
	// target's own definitions glued onto it, read by `use` as a program reads a module
	if _, ok := tgt.Defs["dbl/e"]; !ok {
		return nil, fmt.Errorf("target %s holds no double word: it is the layer of theories', `glue theory` (theorylibs-research)", tgt.Name)
	}
	forms, err := core.ReadModule("use dbl/e\n", "double-entry.oro", "dbl/entry")
	if err != nil {
		return nil, fmt.Errorf("the double word's entry does not parse: %w", err)
	}
	name := "dbl-" + fn
	if special {
		name += "~" + kArg
	}
	if masked {
		name += "@" + mask
	}
	return &doublePrep{fn: fn, name: name, forms: forms, pre: pre, konst: konst, params: ty.params, results: ty.results}, nil
}

// doubleFaults is E's text with its planted faults, applied where targets/theory/double.oro is read (loadTargetFile); each edit
// finds its text exactly once, or the theory is refused.
func doubleFaults(src string) (string, error) {
	var missed []string
	once := func(src, old, new string) string {
		if strings.Count(src, old) != 1 {
			missed = append(missed, old)
			return src
		}
		return strings.Replace(src, old, new, 1)
	}
	if PlantDoubleNoCarry {
		src = once(src, "(ah + bh + (s >> width))", "(ah + bh)")
	}
	if PlantRecipOneCorrection {
		src = once(src, "q2 = (q1 + c) mod b\n        r2 = (r1 + (c & n)) mod b", "q2 = q1\n        r2 = r1")
	}
	if len(missed) > 0 {
		return "", fmt.Errorf("a planted fault of the double word does not find its text once in targets/theory/double.oro: %q", missed[0])
	}
	return src, nil
}
