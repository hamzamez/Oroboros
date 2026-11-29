package emit

import (
	"fmt"
	"math/big"
	"sort"
	"strings"

	"oroboros/core"
)

// A SEGMENT AT A C CALL IS THE CALL RESTRICTED (ADR 0132, 0084 item 6). b[lo:hi] is
// b's function on [lo, hi), and a C declaration F over a table s has, derived and
// not written, the declaration over (b, lo, hi) in s's place: s is &b[lo], len(s) is
// hi − lo, its domain the segment's, 0 ≤ lo ≤ hi ≤ len b, and F's claims read by the
// restriction. A program writes F(…, b[lo:hi], …); the variant is taken before the
// segment is formed as a table, so nothing is copied.
//
// Restriction at two parameters is restriction twice, F|ᵢ|ⱼ. TWO SEGMENTS OF ONE
// BUFFER are its pullback along the splitting law,
//
//	b ↦ v  ⊣⊢  b[0:m] ↦ v₁ ∗ b[m:n] ↦ v₂,
//
// (x, y) = (b[lo₁:hi₁], b[lo₂:hi₂]): a declaration over one buffer and two ranges,
// its domain their disjointness. So the buffer is lent once, and the rule that a call
// is lent a place once (ADR 0191 item 5) has no exception: x ↦ _ ∗ y ↦ _ is b ↦ _
// split, exactly where the ranges are disjoint. Where neither parameter is written
// the two are reads, any ranges', and no pullback is needed.

// SegmentVariant is a derived declaration: Prim's, its table parameters Index
// restricted, the last two to one buffer where Same.
type SegmentVariant struct {
	Prim    string
	Index   []int
	Same    bool
	Variant string
}

// PlantNoSegmentPair derives no declaration at two parameters, so a second segment
// is copied, or read after its buffer was lent (TestTwoSegmentsOfOneBuffer).
var PlantNoSegmentPair bool

// PlantSegmentsOverlap leaves two segments of one buffer unseparated: RtlCopyMemory
// over ranges that meet is then accepted (TestTwoSegmentsOfOneBuffer).
var PlantSegmentsOverlap bool

// restrictable are the table parameters of a C declaration a segment may take: a
// byte table's address, once among the arguments, whose extent the declaration
// states, by its length among them or in the `where`.
func (tg *Target) restrictable(q Prim) []int {
	var out []int
	for i, a := range q.Args {
		if _, cross, _, ok := tg.CType(a); !ok || cross != "elems" || i >= len(q.Names) || q.Names[i] == "" {
			continue
		}
		addr, measured := 0, mentionsLen(q.Where, q.Names[i])
		if q.CArgs == nil {
			addr = 1
		}
		for _, c := range q.CArgs {
			if c.Kind == CParam && c.I == i {
				addr++
			}
			measured = measured || c.Kind == CLen && c.I == i
		}
		if addr == 1 && measured {
			out = append(out, i)
		}
	}
	return out
}

func mentionsLen(t *core.Term, s string) bool {
	if t == nil {
		return false
	}
	if isApp(t, "len", 1) && t.Kids[1].Kind == core.KName && t.Kids[1].Name == s {
		return true
	}
	for _, k := range t.Kids {
		if mentionsLen(k, s) {
			return true
		}
	}
	return false
}

// restricted is F|ᵢ, F with (s, s#lo, s#hi) in parameter i's place.
func (tg *Target) restricted(q Prim, i int) Prim {
	shift := func(j int) int {
		if j > i {
			return j + 2
		}
		return j
	}
	cargs := q.CArgs
	if cargs == nil {
		for k := range q.Args {
			cargs = append(cargs, CArg{Kind: CParam, I: k})
		}
	}
	v := q
	v.Value = shift(q.Value)
	s := q.Names[i]
	lo, hi := s+"#lo", s+"#hi"
	word := fmt.Sprintf("int 0 %d", tg.Word.Hi)
	v.Args = append(append(append([]string(nil), q.Args[:i+1]...), word, word), q.Args[i+1:]...)
	v.Names = append(append(append([]string(nil), q.Names[:i+1]...), lo, hi), q.Names[i+1:]...)
	v.CArgs = nil
	for _, c := range cargs {
		switch {
		case c.Kind == CParam && c.I == i:
			v.CArgs = append(v.CArgs, CArg{Kind: CElem, I: i, J: i + 1})
		case c.Kind == CLen && c.I == i:
			v.CArgs = append(v.CArgs, CArg{Kind: CDiff, I: i + 2, J: i + 1, K: c.J, Signed: c.Signed})
		case c.Kind == CElem || c.Kind == CDiff:
			v.CArgs = append(v.CArgs, CArg{Kind: c.Kind, I: shift(c.I), J: shift(c.J), K: c.K, Signed: c.Signed})
		default:
			d := c
			d.I = shift(c.I)
			v.CArgs = append(v.CArgs, d)
		}
	}
	remap := func(xs []int) []int {
		var out []int
		for _, x := range xs {
			out = append(out, shift(x))
		}
		return out
	}
	v.InStructs, v.ByValue, v.Outs = remap(q.InStructs), remap(q.ByValue), remap(q.Outs)
	v.InPlace = nil
	for _, ip := range q.InPlace {
		v.InPlace = append(v.InPlace, InPlace{Result: ip.Result, Arg: shift(ip.Arg)})
	}
	diff := core.App(core.Name("-"), core.Name(hi), core.Name(lo))
	formed := core.App(core.Name("if"), core.App(core.Name("<="), core.Int(0), core.Name(lo)),
		core.App(core.Name("if"), core.App(core.Name("<="), core.Name(lo), core.Name(hi)),
			core.App(core.Name("<="), core.Name(hi), core.App(core.Name("len"), core.Name(s))), core.Bool(false)),
		core.Bool(false))
	// THE SEGMENT IS ITS FUNCTION RESTRICTED (ADR 0074): σ = s|[lo, hi), so
	// len σ = hi − lo and σ(e) = s(lo + e), and a claim over σ is one over s
	// by that homomorphism. GetWindowTextA's promise ∀ i < r : σ(i) ≠ 0 is
	// of s(lo + i) (logic3-2026-11-20); a length alone was every claim's
	// before, so the reads were latent.
	if q.Where != nil {
		v.Where = core.App(core.Name("if"), formed, restrictTo(q.Where, s, lo, diff), core.Bool(false))
	} else {
		v.Where = formed
	}
	if q.Ensures != nil {
		v.Ensures = restrictTo(q.Ensures, s, lo, diff)
	}
	// WHAT IS HANDED BACK IS THE WHOLE BUFFER, and F's claims speak of its segment:
	// s' is b'|[lo, hi), so they are read by the same restriction. A lending
	// statement's length is then b's own, by the cancellation len b' − (hi − lo) =
	// len b − (hi − lo) (ADR 0074 item 3), where F's len(s') = len(s) has become
	// hi − lo on both its sides.
	if back := handedBack(q, i); back != "" {
		if v.Ensures != nil && !PlantSegmentBackUnrestricted {
			v.Ensures = restrictTo(v.Ensures, back, lo, diff)
		}
		if q.Kind == "stmt" {
			v.Ensures = conjTerm(v.Ensures, core.App(core.Name("="), core.App(core.Name("len"), core.Name(back)),
				core.App(core.Name("len"), core.Name(s))))
		}
	}
	return v
}

// PlantSegmentBackUnrestricted reads a writer's claims on what it hands back as the
// whole buffer's: ∀ i : s'(i) = t(i) is then of b' from its start, false where lo is
// not 0 (TestTwoSegmentsOfOneBuffer).
var PlantSegmentBackUnrestricted bool

// handedBack is the name a claim gives the buffer parameter i comes back as: the
// result's, or its component's, the k-th buffer among them for the k-th lent.
func handedBack(q Prim, i int) string {
	if !core.IsBuffer(q.Args[i]) {
		return ""
	}
	k := 0
	for _, a := range q.Args[:i] {
		if core.IsBuffer(a) {
			k++
		}
	}
	rs := q.Results
	if len(rs) == 0 && q.Result != "" {
		rs = []string{q.Result}
	}
	for j, r := range rs {
		if !core.IsBuffer(r) {
			continue
		}
		if k == 0 {
			if len(rs) == 1 {
				return core.ResultName
			}
			return core.ResultComponent(j)
		}
		k--
	}
	return ""
}

// together is F|ᵢ|ⱼ pulled back along the splitting of one buffer: the table at
// position of (the read one) is the table at position as (the written one), and the
// two ranges are disjoint, [l₁, h₁) ∩ [l₂, h₂) = ∅: one ends before the other begins,
// or is empty.
func together(q Prim, as, of int) Prim {
	v := q
	drop := func(j int) int {
		switch {
		case j == of:
			j = as
			fallthrough
		default:
			if j > of {
				return j - 1
			}
			return j
		}
	}
	v.Args = append(append([]string(nil), q.Args[:of]...), q.Args[of+1:]...)
	v.Names = append(append([]string(nil), q.Names[:of]...), q.Names[of+1:]...)
	v.CArgs = nil
	for _, c := range q.CArgs {
		d := c
		d.I = drop(c.I)
		if c.Kind == CElem || c.Kind == CDiff {
			d.J = drop(c.J)
		}
		v.CArgs = append(v.CArgs, d)
	}
	remap := func(xs []int) []int {
		var out []int
		for _, x := range xs {
			out = append(out, drop(x))
		}
		return out
	}
	v.InStructs, v.ByValue, v.Outs = remap(q.InStructs), remap(q.ByValue), remap(q.Outs)
	v.Value = drop(q.Value)
	v.InPlace = nil
	for _, ip := range q.InPlace {
		v.InPlace = append(v.InPlace, InPlace{Result: ip.Result, Arg: drop(ip.Arg)})
	}
	x, y := q.Names[as], q.Names[of]
	same := map[string]*core.Term{y: core.Name(x)}
	v.Where = core.Rename2(q.Where, same)
	if q.Ensures != nil {
		v.Ensures = core.Rename2(q.Ensures, same)
	}
	le := func(a, b string) *core.Term { return core.App(core.Name("<="), core.Name(a), core.Name(b)) }
	apart := core.Bool(false)
	for _, c := range []*core.Term{le(y+"#hi", y+"#lo"), le(x+"#hi", x+"#lo"), le(y+"#hi", x+"#lo"), le(x+"#hi", y+"#lo")} {
		apart = core.App(core.Name("if"), c, core.Bool(true), apart)
	}
	if !PlantSegmentsOverlap {
		v.Apart = apart // an obligation of its own, decided beside the `where`
	}
	return v
}

// segmentVariants derives, for each C declaration, its variants: at one table
// parameter, at two, and at two of one buffer where one of them is written.
func (tg *Target) segmentVariants() {
	names := make([]string, 0, len(tg.Prims))
	for n, q := range tg.Prims {
		if q.CSym != "" && !strings.Contains(n, "#") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		q := tg.Prims[n]
		is := tg.restrictable(q)
		if len(is) == 0 || PlantNoSegmentVariant {
			continue
		}
		add := func(v Prim, suffix string, same bool, index ...int) {
			v.Name = n + suffix
			tg.SetPrim(v.Name, v)
			tg.Names = append(tg.Names, v.Name)
			tg.Segments = append(tg.Segments, SegmentVariant{Prim: n, Index: index, Same: same, Variant: v.Name})
			kids := []*core.Term{core.Name("segments"), core.Str(v.Name), core.Bool(same)}
			for _, i := range index {
				kids = append(kids, core.Int(int64(i)))
			}
			if tg.Defs == nil {
				tg.Defs = map[string][]core.Form{}
			}
			mod, local := moduleOf(n), baseOf(n)
			tg.Defs[mod] = append(tg.Defs[mod], core.Form{Kind: "segments", Name: local, Term: &core.Term{Kind: core.KApp, Kids: kids}})
		}
		// a parameter's own length first: the variant every call took before
		// there was a second
		measured := func(i int) bool {
			for _, c := range q.CArgs {
				if c.Kind == CLen && c.I == i {
					return true
				}
			}
			return false
		}
		sort.SliceStable(is, func(a, b int) bool { return measured(is[a]) && !measured(is[b]) })
		for k, i := range is {
			suffix := "#seg"
			if k > 0 {
				suffix = fmt.Sprintf("#seg%d", i)
			}
			add(tg.restricted(q, i), suffix, false, i)
		}
		if PlantNoSegmentPair {
			continue
		}
		for a, i := range is {
			for _, j := range is[a+1:] {
				lo, hi := min(i, j), max(i, j)
				both := tg.restricted(tg.restricted(q, hi), lo)
				add(both, fmt.Sprintf("#seg%d-%d", lo, hi), false, lo, hi)
				wl, wh := core.IsBuffer(q.Args[lo]), core.IsBuffer(q.Args[hi])
				if wl == wh {
					continue // two reads are no split; two writes of one buffer wait for a program
				}
				as, of, w, r := lo, hi+2, lo, hi // the positions after both restrictions
				if wh {
					as, of, w, r = hi+2, lo, hi, lo
				}
				add(together(both, as, of), fmt.Sprintf("#seg%d=%d", lo, hi), true, w, r)
			}
		}
	}
}

// refuseOverlap is the refusal of a call lending two segments of one buffer whose
// disjointness does not follow, in the program's own terms.
func refuseOverlap(name string, p Prim, sub map[string]*core.Term, holds bool) error {
	at := func(x string) string {
		return core.ShowTerm(sub[x]) + "[" + core.ShowTerm(sub[x+"#lo"]) + ":" + core.ShowTerm(sub[x+"#hi"]) + "]"
	}
	base, _, _ := strings.Cut(name, "#seg")
	// the two ranges, by the ends' names the claim reads
	var xs []string
	b := ""
	for _, n := range p.Names {
		if x, ok := strings.CutSuffix(n, "#lo"); ok {
			xs = append(xs, x)
			if sub[x] != nil {
				b = x
			}
		}
	}
	if len(xs) != 2 || b == "" {
		return nil
	}
	for _, x := range xs {
		if sub[x] == nil {
			sub[x] = sub[b]
		}
	}
	why := "does not follow"
	if holds {
		why = "is false"
	}
	lo := func(x string) string { return core.ShowTerm(sub[x+"#lo"]) }
	hi := func(x string) string { return core.ShowTerm(sub[x+"#hi"]) }
	return fmt.Errorf("%s is lent two segments of one buffer, %s and %s, and a call owns what it is lent separately, so "+
		"they must be apart: %s <= %s or %s <= %s, which %s here (ADR 0084 item 6). Guard the call by it, or move the "+
		"elements one by one", core.ShowName(base), at(xs[0]), at(xs[1]), hi(xs[0]), lo(xs[1]), hi(xs[1]), lo(xs[0]), why)
}

// foldSetEnds reads `sup(S)` and `inf(S)` in a host's claims, S a set of integers the
// target names, as the end it is: a C length's `where` states its type's top, and
// SIZE_T's is the data model's, 2⁶⁴ − 1 or 2³² − 1 (ADR 0126), so `len(s) <=
// sup(basetsd.SIZE_T)` is one declaration on both triples.
func (tg *Target) foldSetEnds() {
	var names []string
	for n, p := range tg.Prims {
		if mentionsSetEnd(p.Where) || mentionsSetEnd(p.Ensures) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims[n]
		p.Where, p.Ensures = tg.setEnds(moduleOf(n), p.Where), tg.setEnds(moduleOf(n), p.Ensures)
		tg.SetPrim(n, p)
	}
}

func isSetEnd(t *core.Term) bool {
	return (isApp(t, "sup", 1) || isApp(t, "inf", 1)) && t.Kids[1].Kind == core.KName
}

func mentionsSetEnd(t *core.Term) bool {
	if t == nil {
		return false
	}
	if isSetEnd(t) {
		return true
	}
	for _, k := range t.Kids {
		if mentionsSetEnd(k) {
			return true
		}
	}
	return false
}

func (tg *Target) setEnds(mod string, t *core.Term) *core.Term {
	if !mentionsSetEnd(t) {
		return t
	}
	if isSetEnd(t) {
		if lo, hi, ok := core.IntRangeBig(tg.resolveSet(mod, t.Kids[1].Name)); ok {
			end := hi
			if t.Kids[0].Name == "inf" {
				end = lo
			}
			if end != nil {
				return core.IntLiteral(end.String())
			}
		}
		return t
	}
	out := *t
	out.Kids = make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = tg.setEnds(mod, k)
	}
	return &out
}

// dropWholeTops removes a conjunct `len(s) <= C` every length satisfies, C past the
// word: the top of SIZE_T on x86-64, which states the argument's C type and claims
// nothing. Read after the prototypes, which take the type off it.
func (tg *Target) dropWholeTops() {
	var names []string
	for n, p := range tg.Prims {
		if p.CSym != "" && p.Where != nil {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	top := big.NewInt(tg.Word.Hi)
	for _, n := range names {
		p := tg.Prims[n]
		var kept *core.Term
		changed := false
		for _, c := range conjuncts(p.Where) {
			if isApp(c, "<=", 2) && isApp(c.Kids[1], "len", 1) {
				if v, ok := core.EvalEndpoint(c.Kids[2]); ok && v.Cmp(top) >= 0 {
					changed = true
					continue
				}
			}
			kept = conjTerm(kept, c)
		}
		if changed {
			p.Where = kept
			tg.SetPrim(n, p)
		}
	}
}
