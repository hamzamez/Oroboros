package ir

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"math/bits"
	"path/filepath"

	"github.com/hamzamez/oroboros/core"
)

// A CLOSED FORMULA OVER FINITE RANGES IS DECIDED BY ITS CASES: ∀ a ∈ 0..100 : ∀ b ∈ 0..100 : ∀ c ∈ 0..100 : op(op(a, b), c) == op(a, op(b, c)) names nothing of the
// program, so it is true or false here, and its 1,030,301 cases are arithmetic on machine integers, a formula compiled once and run. The evaluator staged each case instead, 14 µs
// of one: 15 s for this law, and the step limit at the second such call (theorysets-2026-12-26). It is complete where it answers, for any operation of the logic's, products,
// remainders and choices, of which the prover's procedures have some; what is infinite, or has too many cases, is theirs.

// MostCases is how many cases are run for one formula: 2²⁴, about a third of a second.
const MostCases = 1 << 24

// Closed decides p by its cases: known is false where p speaks of the program or of a set with no end, where a case has no value (a quotient by zero), and where they are too many.
func Closed(p *Prop) (holds, known bool) {
	f := &finite{at: map[string]int{}}
	g := f.prop(p, 1)
	if f.no || g == nil {
		return false, false
	}
	f.env = make([]int64, f.n)
	run := func() (holds, known bool) { r := g(); return r, !f.no }
	if f.most < closedWorth || NoCache || cacheDir() == "" {
		return run()
	}
	// ITS ANSWER IS OF ITS TEXT, as a question of the arithmetic's is (answer.go), and one asked is asked again: a law of a record of functions at every call the record is given to. 2²⁴ cases of a
	// remainder are 5 s, and a program of one tree over 0..255 asked its three laws at each of four calls, 25 s of its 29 (setofvalues-2026-12-30).
	trimOne.Do(trimCache)
	dir, path := closedPath(p)
	if b, ok := answered(dir, path); ok {
		return b == '1', b != '2'
	}
	holds, known = run()
	b := byte('0')
	if holds {
		b = '1'
	}
	if !known {
		b = '2'
	}
	writeEntry(path, []byte{b})
	AnswerStats.Stores.Inc()
	return holds, known
}

// closedWorth is how many cases are run before an answer is looked for: a look is a tenth of a millisecond, and so are some thousand.
const closedWorth = 1 << 14

// PlantClosedKeyNoText keys a formula by how many variables it has (TestAFormulasAnswerIsKept).
var PlantClosedKeyNoText bool

// closedPath is where the answer of a formula of finite ranges is, of this compiler: what runs it is no procedure of presburger's.
func closedPath(p *Prop) (dir, path string) {
	h := sha256.New()
	fmt.Fprintf(h, "closed\x00%s\x00%s\x00%d\x00", exeHash(), core.ActivePlants(), MostCases)
	if !PlantClosedKeyNoText {
		h.Write([]byte(p.Show(func(i int) string { return fmt.Sprintf("arg%d", i) })))
	}
	key := hex.EncodeToString(h.Sum(nil))
	dir = filepath.Join(cacheDir(), exeDir())
	return dir, filepath.Join(dir, key[:2], key)
}

// PlantFiniteModWraps adds the modulus to a remainder that may be near it, as before: 2^62 mod (2^62 + 10000) was a negative number, and a law false of every case was said true
// (TestAFormulaOfFiniteRangesIsItsCases).
var PlantFiniteModWraps bool

// PlantFiniteWraps takes a case whose arithmetic leaves the machine integer for one of value 0 (TestAFormulaOfFiniteRangesIsItsCases).
var PlantFiniteWraps bool

type finite struct {
	at   map[string]int // each variable's place
	n    int
	env  []int64
	no   bool // something has no value here, or no case is run
	ran  int
	most int64 // of the cases its innermost quantifier may run
}

func (f *finite) none() func() bool { f.no = true; return nil }

func (f *finite) prop(p *Prop, cases int64) func() bool {
	if f.no {
		return nil
	}
	switch p.K {
	case PTrue, PFalse:
		b := p.K == PTrue
		return func() bool { return b }
	case PCmp:
		l, r := f.term(p.L, cases), f.term(p.R, cases)
		if l == nil || r == nil {
			return f.none()
		}
		switch p.Rel {
		case "eq":
			return func() bool { return l() == r() }
		case "ne":
			return func() bool { return l() != r() }
		case "lt":
			return func() bool { return l() < r() }
		case "le":
			return func() bool { return l() <= r() }
		case "gt":
			return func() bool { return l() > r() }
		case "ge":
			return func() bool { return l() >= r() }
		}
	case PAnd, POr:
		all := p.K == PAnd
		var gs []func() bool
		for _, q := range p.Subs {
			gs = append(gs, f.prop(q, cases))
		}
		if f.no {
			return nil
		}
		return func() bool {
			for _, g := range gs {
				if g() != all {
					return !all
				}
			}
			return all
		}
	case PNot:
		g := f.prop(p.Subs[0], cases)
		if f.no {
			return nil
		}
		return func() bool { return !g() }
	case PForall, PExists:
		lo, hi, ok := constantEnds(p.Subs[0], p.X)
		width := CasesOf(lo, hi)
		if !ok || width > MostCases || cases*width > MostCases {
			return f.none()
		}
		f.most = max(f.most, cases*max(width, 1))
		k, had := f.n, -1
		if j, ok := f.at[p.X]; ok {
			had = j
		}
		f.n++
		f.at[p.X] = k
		dom, body := f.prop(p.Subs[0], cases*max(width, 1)), f.prop(p.Subs[1], cases*max(width, 1))
		if had >= 0 {
			f.at[p.X] = had
		} else {
			delete(f.at, p.X)
		}
		if f.no {
			return nil
		}
		all := p.K == PForall
		return func() bool {
			for n, v := int64(0), lo; n < width; n, v = n+1, v+1 { // counted by n: v+1 past the last of a word is its first again
				if f.ran++; f.ran > 2*MostCases {
					f.no = true
				}
				if f.no {
					return false
				}
				f.env[k] = v
				if dom() && body() != all {
					return !all
				}
			}
			return all
		}
	}
	return f.none()
}

// term is a term's value at the case: a sum past int64 has none.
func (f *finite) term(e *Expr, cases int64) func() int64 {
	if f.no || e == nil {
		f.no = true
		return nil
	}
	switch e.K {
	case EConst:
		if !e.N.IsInt64() {
			break
		}
		n := e.N.Int64()
		return func() int64 { return n }
	case EVar:
		k, ok := f.at[e.X]
		if !ok {
			break
		}
		return func() int64 { return f.env[k] }
	case EIte:
		c, l, r := f.prop(e.Cond, cases), f.term(e.L, cases), f.term(e.R, cases)
		if f.no {
			return nil
		}
		return func() int64 {
			if c() {
				return l()
			}
			return r()
		}
	case ESym: // a bit operation, which leaves no machine integer
		if e.Spec != nil || len(e.Args) != 2 || !bitwise(e.X) {
			break
		}
		l, r := f.term(e.Args[0], cases), f.term(e.Args[1], cases)
		if f.no {
			return nil
		}
		switch LanguageOp[e.X] {
		case OAnd:
			return func() int64 { return l() & r() }
		case OOr:
			return func() int64 { return l() | r() }
		}
		return func() int64 { return l() ^ r() }
	case EAdd, ESub, EMul, EDiv, ERem, EMod:
		l, r := f.term(e.L, cases), f.term(e.R, cases)
		if f.no {
			return nil
		}
		past := func() int64 { f.no = !PlantFiniteWraps; return 0 }
		switch e.K {
		case EAdd:
			return func() int64 {
				a, b := l(), r()
				if s := a + b; (s > a) == (b > 0) {
					return s
				}
				return past()
			}
		case ESub:
			return func() int64 {
				a, b := l(), r()
				if s := a - b; (s < a) == (b > 0) {
					return s
				}
				return past()
			}
		case EMul:
			return func() int64 {
				a, b := l(), r()
				if hi, _ := bits.Mul64(abs64(a), abs64(b)); hi == 0 && abs64(a)*abs64(b) < 1<<63 {
					return a * b
				}
				return past()
			}
		}
		k := e.K
		return func() int64 {
			a, b := l(), r()
			switch {
			case b == 0 || b == -1 && a == -1<<63 || k == EMod && b < 0:
				return past()
			case k == EDiv:
				return a / b
			case k == ERem:
				return a % b
			}
			if a %= b; PlantFiniteModWraps {
				return (a + b) % b
			} else if a < 0 {
				a += b
			}
			return a
		}
	}
	f.no = true
	return nil
}

func abs64(a int64) uint64 {
	if a < 0 {
		return -uint64(a)
	}
	return uint64(a)
}

// constantEnds are the ends a quantifier's domain gives its variable, both numbers.
func constantEnds(d *Prop, x string) (lo, hi int64, ok bool) {
	ps := []*Prop{d}
	if d.K == PAnd {
		ps = d.Subs
	}
	var hasLo, hasHi bool
	for _, p := range ps {
		if p.K == PFalse {
			return 0, -1, true
		}
		if p.K != PCmp {
			continue
		}
		is := func(e *Expr) bool { return e != nil && e.K == EVar && e.X == x }
		n := func(e *Expr) (int64, bool) {
			if e != nil && e.K == EConst && e.N.IsInt64() && e.N.BitLen() < 62 {
				return e.N.Int64(), true
			}
			return 0, false
		}
		low := func(v int64) {
			if !hasLo || v > lo {
				lo, hasLo = v, true
			}
		}
		high := func(v int64) {
			if !hasHi || v < hi {
				hi, hasHi = v, true
			}
		}
		if v, k := n(p.R); k && is(p.L) {
			switch p.Rel {
			case "le":
				high(v)
			case "lt":
				high(v - 1)
			case "ge":
				low(v)
			case "gt":
				low(v + 1)
			case "eq":
				low(v)
				high(v)
			}
		} else if v, k := n(p.L); k && is(p.R) {
			switch p.Rel {
			case "le":
				low(v)
			case "lt":
				low(v + 1)
			case "ge":
				high(v)
			case "gt":
				high(v - 1)
			case "eq":
				low(v)
				high(v)
			}
		}
	}
	return lo, hi, hasLo && hasHi
}

// CasesOf is how many integers lo..hi holds, 0 where hi is below lo, and the greatest int64 where they are more than one can count. hi - lo is no int64 of itself: of -2^63..2^62 it is below 0, "few cases", and a true claim over
// them had the compiler never end; so had one whose last case is 2^63 - 1, after which the next is the first of the word (PlantCasesWrap).
func CasesOf(lo, hi int64) int64 {
	if PlantCasesWrap {
		return max(hi-lo+1, 0)
	}
	if hi < lo {
		return 0
	}
	if n := uint64(hi) - uint64(lo); n < math.MaxInt64 {
		return int64(n) + 1
	}
	return math.MaxInt64
}

// PlantCasesWrap counts the cases of a range in the word, as it was (TestTheCasesOfARangeAreCounted).
var PlantCasesWrap bool
