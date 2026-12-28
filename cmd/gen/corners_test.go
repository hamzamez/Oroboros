package gen

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/ir/java"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// A TARGET'S ROWS AT THEIR CORNERS (ADR 0294 step 2, middle-research §7). A row is a host term for an operation of ℤ on a set of operands, chosen where the operands' facts lie in that set, and its one law is that the host's
// answer, read back, is ℤ's. It is wrong, when it is, at an end: of the set it was chosen on, of the word it is computed in, of a digit it is cut into. So each operation is an entry point of one program, on every pair of
// sets a representation is of and every set a realization declares, one value short of it and one past it, and the program is run on the host at the ends of each and beside them, and beside ±2³², ±2⁵³ and ±2⁶³ inside.
//
// NOTHING IS LISTED TWICE: what each target realizes is read off the target, and a realization no row of the run chose is a failure (rowsAsked), so a row added to a target is asked or the test says it is not.
//
// ON WINDOWS an instruction's flag is a premise nothing asks: outside it the result is poison, which a run may hide. So the printed text is linked with each flag replaced by the question (askFlags).

// cornerSet is an interval of ℤ an operand is from, and the values asked in it.
type cornerSet struct {
	lo, hi *big.Int
	at     []*big.Int
}

func p2(k uint) *big.Int                { return new(big.Int).Lsh(big.NewInt(1), k) }
func plus(x *big.Int, n int64) *big.Int { return new(big.Int).Add(x, big.NewInt(n)) }
func minus(x *big.Int) *big.Int         { return new(big.Int).Neg(x) }

func setOf(lo, hi *big.Int) *cornerSet {
	s := &cornerSet{lo: lo, hi: hi}
	add := func(x *big.Int) {
		if x.Cmp(lo) >= 0 && x.Cmp(hi) <= 0 && !slices.ContainsFunc(s.at, func(y *big.Int) bool { return x.Cmp(y) == 0 }) {
			s.at = append(s.at, x)
		}
	}
	for _, x := range []*big.Int{lo, plus(lo, 1), plus(hi, -1), hi, big.NewInt(0), big.NewInt(1), big.NewInt(-1)} {
		add(x)
	}
	for _, k := range []uint{32, 53, 63, 64} {
		for _, x := range []*big.Int{plus(p2(k), -1), p2(k), minus(p2(k)), plus(minus(p2(k)), -1)} {
			add(x)
		}
	}
	return s
}

func small(lo, hi int64) *cornerSet { return setOf(big.NewInt(lo), big.NewInt(hi)) }

func (s *cornerSet) String() string { return s.lo.String() + ".." + s.hi.String() }

// inWord says a C program can hand it over in one integer, which an entry point on windows asks (finding 113).
func (s *cornerSet) inWord() bool {
	return s.lo.IsInt64() && s.hi.IsInt64() || s.lo.Sign() >= 0 && s.hi.BitLen() <= 64
}

// digits is how many words an operand past C's is handed over in, the low ones base 2⁶⁴; every set past the word here is whole in them.
func (s *cornerSet) digits() int {
	if s.inWord() {
		return 1
	}
	n := 1
	for lo, hi := s.lo, s.hi; !(lo.IsInt64() && hi.IsInt64() || lo.Sign() >= 0 && hi.BitLen() <= 64); n++ {
		lo, hi = new(big.Int).Rsh(lo, 64), new(big.Int).Rsh(hi, 64)
	}
	return n
}

// cornerRow is an entry point: a term of x and y, the sets they are from, and what it means.
type cornerRow struct {
	term string
	x, y *cornerSet // y nil where the term is of x alone
	val  func(x, y *big.Int) *big.Int
	// set is the answer's, where the header says one
	set string
	// long says an answer is past the words: on windows a numeral, whose library a program has once
	long bool
	// defs are the definitions its term calls
	defs string
}

func (r cornerRow) operands() []*cornerSet {
	if r.y == nil {
		return []*cornerSet{r.x}
	}
	return []*cornerSet{r.x, r.y}
}

// wide says an operand is past every word of the target.
func (h cornerHost) wide(r cornerRow) bool {
	return slices.ContainsFunc(r.operands(), func(s *cornerSet) bool {
		return !s.inWord() || h.target == "browser" && (s.lo.CmpAbs(p2(53)) >= 0 || s.hi.Cmp(p2(53)) >= 0)
	})
}

// text is the row's definition; in words, each operand past C's as its digits.
func (r cornerRow) text(name string, words bool) string {
	var params, binds []string
	for i, s := range r.operands() {
		v := "xy"[i : i+1]
		n := 1
		if words {
			n = s.digits()
		}
		if n == 1 {
			params = append(params, v+" ∈ "+s.String())
			continue
		}
		sh := uint(64 * (n - 1))
		params = append(params, fmt.Sprintf("%s%d ∈ %s..%s", v, n-1, new(big.Int).Rsh(s.lo, sh), new(big.Int).Rsh(s.hi, sh)))
		sum := fmt.Sprintf("%s%d * 2^%d", v, n-1, sh)
		for k := n - 2; k >= 0; k-- {
			params = append(params, fmt.Sprintf("%s%d ∈ 0..2^64-1", v, k))
			sum += fmt.Sprintf(" + %s%d", v, k)
			if k > 0 {
				sum += fmt.Sprintf(" * 2^%d", 64*k)
			}
		}
		binds = append(binds, v+" = "+sum+"; ")
	}
	set := r.set
	if set == "" {
		set = "Int"
	}
	return fmt.Sprintf("export fn %s(%s) (%s) { %s%s }", name, strings.Join(params, ", "), set, strings.Join(binds, ""), r.term)
}

// other is the second operand's values, one that is nothing where there is none.
func (r cornerRow) other() []*big.Int {
	if r.y == nil {
		return []*big.Int{nil}
	}
	return r.y.at
}

type cornerOp struct {
	name string
	val  func(x, y *big.Int) *big.Int
}

func bigOp(f func(z, x, y *big.Int) *big.Int) func(x, y *big.Int) *big.Int {
	return func(x, y *big.Int) *big.Int { return f(new(big.Int), x, y) }
}

var (
	ringOps  = []cornerOp{{"+", bigOp((*big.Int).Add)}, {"-", bigOp((*big.Int).Sub)}, {"*", bigOp((*big.Int).Mul)}, {"&", bigOp((*big.Int).And)}, {"|", bigOp((*big.Int).Or)}, {"⊕", bigOp((*big.Int).Xor)}}
	divOps   = []cornerOp{{"/", bigOp((*big.Int).Quo)}, {"%", bigOp((*big.Int).Rem)}, {"mod", bigOp((*big.Int).Mod)}}
	shiftOps = []cornerOp{{"<<", func(x, k *big.Int) *big.Int { return new(big.Int).Lsh(x, uint(k.Uint64())) }},
		{">>", func(x, k *big.Int) *big.Int {
			if k.Cmp(big.NewInt(1000)) > 0 {
				k = big.NewInt(1000)
			}
			return new(big.Int).Rsh(x, uint(k.Uint64()))
		}}}
)

// compared is the six comparisons of x and y in one number.
const compared = "(if x < y { 1 } else { 0 }) + (if x <= y { 2 } else { 0 }) + (if x == y { 4 } else { 0 }) + (if x != y { 8 } else { 0 }) + (if x >= y { 16 } else { 0 }) + (if x > y { 32 } else { 0 })"

func comparedIs(x, y *big.Int) *big.Int {
	return big.NewInt([]int64{1 + 2 + 8, 2 + 4 + 16, 8 + 16 + 32}[x.Cmp(y)+1])
}

// declaredSets are the sets a target's realizations of the integer operations declare for their operands, each with the one a value short of it and the one a value past it at each end.
func declaredSets(tg *emit.Target) []*cornerSet {
	seen := map[string]bool{}
	var out []*cornerSet
	add := func(lo, hi *big.Int) {
		if lo.Cmp(hi) < 0 && !seen[lo.String()+hi.String()] {
			seen[lo.String()+hi.String()] = true
			out = append(out, setOf(lo, hi))
		}
	}
	for _, op := range []string{"+", "-", "*", "/", "%", "mod", "&", "|", "⊕", "~", "<<", ">>", "<", "="} {
		names, _, _ := tg.RealizedNames(op)
		for _, n := range names {
			p, ok := tg.Prims.Get(n)
			if !ok {
				continue
			}
			for _, a := range append([]string{p.Result}, p.Args...) {
				lo, hi, ok := core.IntRangeBig(a)
				if !ok || hi.BitLen() < 31 { // a count's set is among the counts
					continue
				}
				add(lo, hi)
				add(lo, plus(hi, 1))
				add(lo, plus(hi, -1))
				if lo.Sign() < 0 {
					add(plus(lo, -1), hi)
				}
			}
		}
	}
	return out
}

// cornerRows are a target's rows. words is a target whose entry points take C's integers, on which a row past the word costs a library of numerals: there each operation has a few.
func cornerRows(tg *emit.Target, words bool) []cornerRow {
	var rows []cornerRow
	seen := map[string]bool{}
	add := func(term string, x, y *cornerSet, val func(x, y *big.Int) *big.Int) {
		if key := term + " " + fmt.Sprint(x, y); !seen[key] {
			seen[key] = true
			rows = append(rows, cornerRow{term: term, x: x, y: y, val: val})
		}
	}
	word := []*cornerSet{small(-1<<31, 1<<31-1), small(0, 1<<32-1), small(0, 1<<53-1), small(-1<<63, 1<<63-1), setOf(big.NewInt(0), plus(p2(64), -1)), small(0, 1<<63-1)}
	for _, s := range declaredSets(tg) {
		if !slices.ContainsFunc(word, func(w *cornerSet) bool { return w.String() == s.String() }) && (!words || s.inWord()) {
			word = append(word, s)
		}
	}
	wide := []*cornerSet{setOf(minus(p2(100)), plus(p2(100), -1)), setOf(big.NewInt(0), plus(p2(128), -1)), setOf(minus(p2(190)), plus(p2(190), -1))}
	var pairs [][2]*cornerSet
	for i, x := range word {
		for j, y := range word {
			if i < 6 && j < 6 || i == j { // the representations' with each other, a declared one with itself and with the word
				pairs = append(pairs, [2]*cornerSet{x, y})
			} else if i == 3 || j == 3 {
				pairs = append(pairs, [2]*cornerSet{x, y})
			}
		}
	}
	for i, w := range wide {
		if words {
			if i == 0 {
				pairs = append(pairs, [2]*cornerSet{w, word[3]}, [2]*cornerSet{word[4], w})
			}
			continue
		}
		for _, s := range append(slices.Clone(word[:6]), wide...) {
			pairs = append(pairs, [2]*cornerSet{w, s})
			if s.inWord() {
				pairs = append(pairs, [2]*cornerSet{s, w})
			}
		}
	}
	// the operands' own corners
	for _, p := range pairs {
		x, y := p[0], p[1]
		for _, o := range ringOps {
			add("x "+o.name+" y", x, y, o.val)
		}
		add(compared, x, y, comparedIs)
		if y.hi.Sign() > 0 {
			least := big.NewInt(1)
			if words && !y.inWord() {
				least = p2(64) // its digits say it is not 0
			}
			for _, o := range divOps {
				add("x "+o.name+" y", x, setOf(least, y.hi), o.val)
			}
		}
		if y.lo.Sign() < 0 {
			for _, o := range divOps[:2] {
				add("x "+o.name+" y", x, setOf(y.lo, big.NewInt(-1)), o.val)
			}
		}
	}
	each := slices.Clone(word)
	if words {
		each = append(each, wide[0])
	} else {
		each = append(each, wide...)
	}
	for _, x := range each {
		add("-x", x, nil, func(x, _ *big.Int) *big.Int { return minus(x) })
		add("~x", x, nil, func(x, _ *big.Int) *big.Int { return new(big.Int).Not(x) })
		add("x * x", x, nil, func(x, _ *big.Int) *big.Int { return new(big.Int).Mul(x, x) })
		counts := []*cornerSet{small(0, 31), small(0, 32), small(0, 63), small(0, 64), small(31, 33), small(63, 65), small(0, 200)}
		for i, k := range counts {
			if !words || x.inWord() && (i == 0 || i == 3) || i == 6 && x == word[3] {
				add("x << y", x, k, shiftOps[0].val)
			}
			if !words || i%3 == 0 || x.inWord() {
				add("x >> y", x, k, shiftOps[1].val)
			}
		}
		for _, k := range []*cornerSet{small(0, 1<<31), small(0, 1<<32), small(0, 1<<40), setOf(big.NewInt(0), big.NewInt(tg.Word.Hi)), small(126, 128)} {
			if !words || x.inWord() {
				for _, w := range []int64{31, 32, 33, 63, 64, 65} { // a count's own corners are the widths a value is held in
					if v := big.NewInt(w); v.Cmp(k.lo) > 0 && !slices.ContainsFunc(k.at, func(x *big.Int) bool { return x.Cmp(v) == 0 }) && v.Cmp(k.hi) < 0 {
						k.at = append(k.at, v)
					}
				}
				add("x >> y", x, k, shiftOps[1].val)
			}
		}
	}
	// the result's corners: a sum, a difference, a product and a shift whose greatest or least is each side of a word's end
	for _, k := range []uint{31, 32, 53, 62, 63, 64} {
		half, zero := p2(k-1), big.NewInt(0)
		up, down := setOf(zero, half), setOf(minus(half), zero)
		add("x + y", up, up, ringOps[0].val)
		add("x + y", up, setOf(zero, plus(half, -1)), ringOps[0].val)
		add("x + y", down, down, ringOps[0].val)
		add("x + y", down, setOf(plus(minus(half), -1), zero), ringOps[0].val)
		add("x - y", down, up, ringOps[1].val)
		add("x - y", up, setOf(plus(minus(half), 1), zero), ringOps[1].val)
		// two sets that meet at one value, or leave one between them: the difference is −1, 0 or 1 at the least
		at := setOf(p2(k), plus(p2(k), 5))
		for _, d := range []int64{-1, 0, 1} {
			if k < 64 || d < 0 {
				add("x - y", at, setOf(zero, plus(p2(k), d)), ringOps[1].val)
				add("y - x", at, setOf(zero, plus(p2(k), d)), func(x, y *big.Int) *big.Int { return new(big.Int).Sub(y, x) })
			}
		}
		a := k / 2
		add("x * y", setOf(zero, p2(a)), setOf(zero, p2(k-a)), ringOps[2].val)
		add("x * y", setOf(zero, p2(a)), setOf(zero, plus(p2(k-a), -1)), ringOps[2].val)
		add("x * y", setOf(minus(p2(a)), p2(a)), setOf(minus(p2(k-a)), p2(k-a)), ringOps[2].val)
		add("x << y", setOf(zero, plus(p2(a), -1)), small(0, int64(k-a)), shiftOps[0].val)
		add("x << y", setOf(minus(p2(a)), p2(a)), small(0, int64(k-a)), shiftOps[0].val)
	}
	// one operand a number of the program's
	numbers := []*big.Int{big.NewInt(3), big.NewInt(8), big.NewInt(-1), big.NewInt(-3), big.NewInt(-8), p2(31), p2(32), plus(p2(53), 1), p2(62), plus(p2(63), -1), p2(63), plus(p2(63), 1), plus(p2(64), -1), p2(64), minus(p2(63)), plus(minus(p2(63)), -1),
		p2(113), plus(p2(113), 1), plus(p2(127), -1), p2(127), plus(p2(128), -1), p2(200)}
	some := []*cornerSet{word[1], word[3], word[4], wide[0]}
	if words {
		some = []*cornerSet{word[3], word[4], word[5]}
	}
	for _, c := range numbers {
		if words && c.BitLen() > 64 && c.Cmp(p2(127)) != 0 {
			continue
		}
		lit := "(" + c.String() + ")"
		for _, x := range some {
			for _, o := range append(slices.Clone(ringOps), divOps...) {
				if o.name == "/" || o.name == "%" || o.name == "mod" {
					if o.name == "mod" && c.Sign() < 0 || words && !setOf(c, c).inWord() {
						continue // by what is past the words a quotient is a numeral's, which costs its library
					}
				}
				add("x "+o.name+" "+lit, x, nil, func(x, _ *big.Int) *big.Int { return o.val(x, c) })
			}
			add(lit+" - x", x, nil, func(x, _ *big.Int) *big.Int { return new(big.Int).Sub(c, x) })
			add(strings.ReplaceAll(compared, "y", lit), x, nil, func(x, _ *big.Int) *big.Int { return comparedIs(x, c) })
		}
	}
	// one in an operation of two words, of which the higher is read
	for _, c := range []*big.Int{p2(63), plus(p2(64), -1), minus(p2(63)), plus(p2(64), 1), plus(p2(127), 1)} {
		for _, x := range some[1:3] {
			for i, o := range ringOps {
				add(fmt.Sprintf("((x * y %s (%s)) mod 2^128) >> 64", o.name, c), x, word[4], func(x, y *big.Int) *big.Int {
					z := o.val(new(big.Int).Mul(x, y), c)
					return z.Rsh(z.Mod(z, p2(128)), 64)
				})
				if i == 2 {
					break
				}
			}
		}
	}
	// a number of the program's shifted
	for _, c := range []*big.Int{big.NewInt(1), big.NewInt(-1), big.NewInt(1000), p2(31), plus(p2(32), -1), p2(62), plus(p2(63), -1), minus(p2(63)), p2(63), plus(p2(64), -1)} {
		lit := "(" + c.String() + ")"
		for _, k := range []*cornerSet{small(0, 30), small(0, 31), small(0, 32), small(0, 62), small(0, 63), small(31, 65)} {
			if !words || c.BitLen()+int(k.hi.Int64()) <= 64 {
				add(lit+" << x", k, nil, func(k, _ *big.Int) *big.Int { return shiftOps[0].val(c, k) })
			}
			add(lit+" >> x", k, nil, func(k, _ *big.Int) *big.Int { return shiftOps[1].val(c, k) })
		}
	}
	// under `mod 2ⁿ`, where an operation is computed in a residue and only the last is read (ADR 0082, 0257)
	under := [][2]*cornerSet{{word[3], word[3]}, {word[4], word[4]}, {word[1], word[4]}, {wide[0], word[1]}, {wide[0], wide[0]}}
	if words {
		under = under[:4]
	}
	for _, k := range []uint{1, 30, 31, 32, 33, 53, 63, 64, 65, 128, 130} {
		if words && (k > 65 || k == 30 || k == 33 || k == 53) {
			continue
		}
		m := p2(k)
		mod := func(z *big.Int) *big.Int { return new(big.Int).Mod(z, m) }
		for _, p := range under {
			for _, o := range ringOps {
				add(fmt.Sprintf("(x %s y) mod 2^%d", o.name, k), p[0], p[1], func(x, y *big.Int) *big.Int { return mod(o.val(x, y)) })
			}
			add(fmt.Sprintf("((x * y) mod 2^64 * x) mod 2^%d", k), p[0], p[1], func(x, y *big.Int) *big.Int {
				z := new(big.Int).Mul(x, y)
				return mod(z.Mul(z.Mod(z, p2(64)), x))
			})
			add(fmt.Sprintf("(~x + (y << 7)) mod 2^%d", k), p[0], p[1], func(x, y *big.Int) *big.Int {
				z := new(big.Int).Not(x)
				return mod(z.Add(z, new(big.Int).Lsh(y, 7)))
			})
		}
		add(fmt.Sprintf("(2^64 * x) mod 2^%d", k), word[4], nil, func(x, _ *big.Int) *big.Int { return mod(new(big.Int).Lsh(x, 64)) })
		add(fmt.Sprintf("(x << y) mod 2^%d", k), word[4], small(0, 64), func(x, y *big.Int) *big.Int { return mod(new(big.Int).Lsh(x, uint(y.Uint64()))) })
	}
	// a term of numbers alone under one, beside what varies: it is folded to its residue, a number of any size
	for _, l := range []*big.Int{plus(p2(35), 7), plus(p2(49), 1), plus(p2(62), 5), plus(p2(66), -1)} { // times 2⁶⁴, about each end of a digit base 10¹⁵ and of the word
		for _, k := range []uint{64, 128, 130} {
			v := new(big.Int).Mod(new(big.Int).Lsh(l, 64), p2(k))
			v.Mod(v.Rsh(v, 50), p2(33))
			add(fmt.Sprintf("((if x > 7 { (2^64 * %s) mod 2^%d } else { x }) >> 50) mod 2^33", l, k), word[4], nil, func(x, _ *big.Int) *big.Int {
				if x.Cmp(big.NewInt(7)) > 0 {
					return v
				}
				return new(big.Int)
			})
		}
	}
	// each comparison alone, which the six together are not: one is known where another holds
	for i, c := range []string{"<", "<=", "==", "!=", ">=", ">"} {
		for j, x := range each {
			for _, y := range []*cornerSet{x, each[(j+3)%len(each)]} {
				add("if x "+c+" y { 1 } else { 0 }", x, y, func(x, y *big.Int) *big.Int {
					return new(big.Int).And(new(big.Int).Rsh(comparedIs(x, y), uint(i)), big.NewInt(1))
				})
			}
		}
	}
	// a variant's slot its tag does not select holds its type's zero, which crosses to a function kept as one: a table's is the empty table (Theorem R)
	const first = "fn first(o ∈ Option(Array(0..255))) (Int) { case o { 'some(p) -> if len(p) > 0 { 100 + p[0] } else { 1 }; 'none -> 0 } }\n"
	add("(if x > 4 { first('some(array { x, 2 })) } else { first('none) }) + first(if x > 7 { 'some(array { 9, x, 3 }) } else { 'none })", small(0, 9), nil, func(x, _ *big.Int) *big.Int {
		v := x.Int64()
		return big.NewInt(map[bool]int64{true: 100 + v}[v > 4] + map[bool]int64{true: 109}[v > 7])
	})
	rows[len(rows)-1].defs = first
	// and one that is owned beside them is copied, whose storage is used again by a table as long as theirs: it is as long as the copy (PlantZeroCopiedLong)
	add(slotReused, small(0, 9), nil, func(x, _ *big.Int) *big.Int {
		v, h, s := x.Int64(), int64(0), int64(0)
		if v > 7 {
			h = v
		}
		for i := range int64(200000) {
			s = (s + (h+i*v)%256*((h+(199999-i)*v)%256)) % 1000003
		}
		return big.NewInt(s)
	})
	rows[len(rows)-1].defs = "fn again200(o ∈ Option(Array(0..255)), a ∈ 0..9) (Int) {\n    h = case o { 'some(p) -> p[0]; 'none -> 0 }\n    var t := array { 0 : k ∈ 0..199999 }\n" +
		"    loop i = 0 { i >= 200000 -> (); else -> { t[i] := (h + i * a) mod 256; again(i + 1) } }\n    loop i = 0, s = 0 { i >= 200000 -> s; else -> again(i + 1, (s + t[i] * t[199999 - i]) mod 1000003) }\n}\n"
	// AN ANSWER OF THE UNSIGNED WORD is an integer of any size where the header says no more, so its operations are asked where it says the set
	kept := rows[:0:0]
	for _, r := range rows {
		lo, hi := r.val(r.x.lo, r.other()[0]), r.val(r.x.lo, r.other()[0])
		for _, x := range r.x.at {
			for _, y := range r.other() {
				v := r.val(x, y)
				if v.Cmp(lo) < 0 {
					lo = v
				}
				if v.Cmp(hi) > 0 {
					hi = v
				}
			}
		}
		// a numeral costs a windows program its library, so there the answers past the words are of a few operands: those of a word whole, and those where what is asked is the answer's own end
		r.long = !(lo.IsInt64() && hi.IsInt64())
		if whole := func(s *cornerSet) bool {
			return s == nil || s == word[3] || s == word[4] || !s.inWord() || s.hi.Cmp(big.NewInt(200)) == 0
		}; !words || !r.long || whole(r.x) && whole(r.y) && !strings.Contains(r.term, "(") || !r.x.inWord() && strings.HasPrefix(r.term, "((x * y) mod 2^64 * x)") {
			kept = append(kept, r)
		}
		if lo.Sign() >= 0 && hi.BitLen() == 64 {
			r.set, r.long = "0..2^64-1", false
			kept = append(kept, r)
		}
	}
	rows = kept
	return rows
}

// rowsNotAsked are a target's realizations of the integer operations no corner chooses, each with what asks it.
var rowsNotAsked = map[string]string{
	"windows llvm.ne": "≠ is ¬ ∘ =, a choice with its arms changed over (ADR 0224)",
	"browser big-box": "a number's text (decimal)",
}

// rowsAsked says which of a target's realizations of an integer operation the text of the compiled rows holds none of: a later one is named by `via`, the first where it is the host's own is the operation with nothing said, a
// residue's is `wrap`, and the unsigned word's and the rung's are calls.
func rowsAsked(tg *emit.Target, text string) (missing []string) {
	ops := map[string]string{"+": "add", "-": "sub", "*": "mul", "/": "div", "%": "rem", "&": "and", "|": "or", "⊕": "xor", "~": "not", "<<": "shl", ">>": "shr", "mod": "mod", "=": "eq", "!=": "ne", "<": "lt", "<=": "le", ">": "gt", ">=": "ge"}
	var names []string
	for op := range tg.Realized {
		names = append(names, op)
	}
	sort.Strings(names)
	for _, op := range names {
		list, _, _ := tg.RealizedNames(op)
		if word, ok := ops[op]; ok {
			for i, n := range list {
				p, ok := tg.Prims.Get(n)
				if !ok || tg.IsDefinition(n) || slices.ContainsFunc(p.Args, func(a string) bool { return tg.ValueType(a) != "int" }) {
					continue // a term of the target's is its operations, each asked where it stands; and F64's
				}
				if !(i == 0 && regexp.MustCompile(`\(`+word+` (exact |double )?%`).MatchString(text)) && !strings.Contains(text, "via "+n+" ") {
					missing = append(missing, n)
				}
			}
			continue
		}
		if strings.HasPrefix(op, "u64") || strings.HasPrefix(op, "big") && !strings.HasSuffix(op, "!") && !strings.HasPrefix(op, "big-fit") {
			if len(list) > 0 && !tg.IsDefinition(list[0]) && !strings.Contains(text, "(call "+op+" ") && !strings.Contains(text, `(call "`+op+`" `) {
				missing = append(missing, op)
			}
		}
	}
	return missing
}

// cornerUnit is some of the rows compiled: a program of n entry points costs the compiler n² (emit.BigHull reads every signature at each), so they are many programs and one run.
type cornerUnit struct {
	name, code, ir string
	rows           []cornerRow
	fs             []*ir.Func
}

// cornerHost is a target, how its rows are compiled, and how a file of them is run: it answers with a line for each row, its unit, its number and its results in the order of its operands' corners.
type cornerHost struct {
	target string
	words  bool // its entry points take C's integers
	needs  []string
	run    func(t *testing.T, dir string, us []cornerUnit) string
}

func tool(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	out, err := ran(dir, name, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func ran(dir, name string, args ...string) (string, error) {
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Minute)
	defer stop()
	c := exec.CommandContext(ctx, name, args...)
	c.Dir = dir
	var out, errs bytes.Buffer
	c.Stdout, c.Stderr = &out, &errs
	if err := c.Run(); err != nil {
		return out.String(), fmt.Errorf("%s: %v\n%.2000s", filepath.Base(name), err, errs.String())
	}
	return out.String(), nil
}

// answers runs the rows' program. One that does not build, or stops, has not given the answers it did not come to, and those are wrong.
func answers(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	out, err := ran(dir, name, args...)
	if err != nil {
		t.Log(err)
	}
	return out
}

func put(t *testing.T, dir, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// tables names each list of values once: the text a language writes it with, given its element's type.
type tables struct {
	names map[string]string
	text  strings.Builder
	write func(name, ty string, xs []*big.Int) string
}

func (ts *tables) of(ty string, s *cornerSet) string {
	key := ty + fmt.Sprint(s.at)
	if n, ok := ts.names[key]; ok {
		return n
	}
	n := fmt.Sprintf("a%d", len(ts.names))
	ts.names[key] = n
	ts.text.WriteString(ts.write(n, ty, s.at))
	return n
}

func joined(xs []*big.Int, each func(x *big.Int) string) string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = each(x)
	}
	return strings.Join(out, ", ")
}

func rowsOnGo(t *testing.T, dir string, us []cornerUnit) string {
	files := []string{"run", "main.go"}
	ts := &tables{names: map[string]string{}, write: func(name, ty string, xs []*big.Int) string {
		if ty == "*big.Int" {
			return fmt.Sprintf("var %s = bigs(%s)\n", name, joined(xs, func(x *big.Int) string { return `"` + x.String() + `"` }))
		}
		return fmt.Sprintf("var %s = []%s{%s}\n", name, ty, joined(xs, (*big.Int).String))
	}}
	var b, m strings.Builder
	sig := regexp.MustCompile(`(?m)^func (\w+R\d+)\(v0(?: ([\w*.]+))?(?:, v1 ([\w*.]+))?\)`)
	for _, u := range us {
		put(t, dir, u.name+".go", u.code)
		files = append(files, u.name+".go")
		at := sig.FindAllStringSubmatch(u.code, -1)
		if len(at) != len(u.rows) {
			t.Fatalf("%d rows and %d functions", len(u.rows), len(at))
		}
		for i, r := range u.rows {
			f, tx, ty := at[i][1], at[i][2], at[i][3]
			if tx == "" { // `v0, v1 int`
				tx = ty
			}
			if r.y == nil {
				fmt.Fprintf(&b, "func t%s() { for _, x := range %s { say(%s(x)) } }\n", f, ts.of(tx, r.x), f)
			} else {
				fmt.Fprintf(&b, "func t%s() { for _, x := range %s { for _, y := range %s { say(%s(x, y)) } } }\n", f, ts.of(tx, r.x), ts.of(ty, r.y), f)
			}
			fmt.Fprintf(&m, "row(\"%s.%d\"); t%s()\n", u.name, i, f)
		}
	}
	put(t, dir, "main.go", `package main

import ("bufio"; "fmt"; "math/big"; "os"; "strconv")

var w = bufio.NewWriterSize(os.Stdout, 1<<16)

func row(i string) { w.WriteString("\n" + i) }
func say(v any) {
	w.WriteByte(' ')
	switch v := v.(type) {
	case int: w.WriteString(strconv.Itoa(v))
	case uint64: w.WriteString(strconv.FormatUint(v, 10))
	case *big.Int: w.WriteString(v.String())
	default: fmt.Fprint(w, v)
	}
}
func bigs(xs ...string) (out []*big.Int) {
	for _, x := range xs { v, _ := new(big.Int).SetString(x, 10); out = append(out, v) }
	return
}
`+ts.text.String()+b.String()+"func main() {\n"+m.String()+"w.Flush()\n}\n")
	return answers(t, dir, "go", files...)
}

func rowsOnJava(t *testing.T, dir string, us []cornerUnit) string {
	ts := &tables{names: map[string]string{}, write: func(name, ty string, xs []*big.Int) string {
		if strings.HasSuffix(ty, "BigInteger") {
			return fmt.Sprintf("static java.math.BigInteger[] %s = bigs(%s);\n", name, joined(xs, func(x *big.Int) string { return `"` + x.String() + `"` }))
		}
		return fmt.Sprintf("static %s[] %s = {%s};\n", ty, name, joined(xs, func(x *big.Int) string {
			if ty == "long" {
				return fmt.Sprintf("0x%xL", new(big.Int).And(x, plus(p2(64), -1)))
			}
			return x.String()
		}))
	}}
	sig := regexp.MustCompile(`(?m)^\tpublic static ([\w.]+) (\w+R\d+)\(([\w.]+) v0(?:, ([\w.]+) v1)?\)`)
	files := []string{"-nowarn", "Main.java"}
	var b, m strings.Builder
	for _, u := range us {
		put(t, dir, "R"+u.name+".java", regexp.MustCompile(`public final class [\w.]+`).ReplaceAllString(u.code, "public final class R"+u.name))
		files = append(files, "R"+u.name+".java")
		at := sig.FindAllStringSubmatch(u.code, -1)
		if len(at) != len(u.rows) {
			t.Fatalf("%d rows and %d methods", len(u.rows), len(at))
		}
		for i, r := range u.rows {
			f, tx, ty := at[i][2], at[i][3], at[i][4]
			if r.y == nil {
				fmt.Fprintf(&b, "static void t%s() { for (var x : %s) say(R%s.%s(x)); }\n", f, ts.of(tx, r.x), u.name, f)
			} else {
				fmt.Fprintf(&b, "static void t%s() { for (var x : %s) for (var y : %s) say(R%s.%s(x, y)); }\n", f, ts.of(tx, r.x), ts.of(ty, r.y), u.name, f)
			}
			fmt.Fprintf(&b, "static void s%s() { w.append(\"\\n%s.%d\"); t%s(); }\n", f, u.name, i, f)
		}
		fmt.Fprintf(&b, "static void u%s() {\n", u.name)
		for i := range u.rows {
			fmt.Fprintf(&b, "s%s();\n", at[i][2])
		}
		b.WriteString("}\n")
		fmt.Fprintf(&m, "u%s();\n", u.name)
	}
	put(t, dir, "Main.java", `public class Main {
static StringBuilder w = new StringBuilder();
static void say(Object v) { w.append(' ').append(v); }
static java.math.BigInteger[] bigs(String... xs) {
	var out = new java.math.BigInteger[xs.length];
	for (int i = 0; i < xs.length; i++) out[i] = new java.math.BigInteger(xs[i]);
	return out;
}
`+ts.text.String()+b.String()+"public static void main(String[] a) {\n"+m.String()+"System.out.print(w);\n}\n}\n")
	tool(t, dir, "javac", files...)
	return answers(t, dir, "java", "-XX:TieredStopAtLevel=1", "Main")
}

// rowsOnNode asks of each value that it is of the representation the text says, and no −0, which is no integer.
func rowsOnNode(t *testing.T, dir string, us []cornerUnit) string {
	ts := &tables{names: map[string]string{}, write: func(name, ty string, xs []*big.Int) string {
		return fmt.Sprintf("const %s = [%s];\n", name, joined(xs, func(x *big.Int) string { return x.String() + ty }))
	}}
	n := func(s *cornerSet) string {
		if s.lo.Cmp(minus(p2(53))) > 0 && s.hi.Cmp(p2(53)) < 0 {
			return ""
		}
		return "n"
	}
	var b, head strings.Builder
	for _, u := range us {
		put(t, dir, u.name+".mjs", u.code)
		fmt.Fprintf(&head, "import * as %s from './%s.mjs';\n", u.name, u.name)
		at := regexp.MustCompile(`(?m)^export function (\w+R\d+)\(`).FindAllStringSubmatch(u.code, -1)
		if len(at) != len(u.rows) {
			t.Fatalf("%d rows and %d functions", len(u.rows), len(at))
		}
		for i, r := range u.rows {
			say := "whole"
			if u.fs[i].Results[0] == core.BigType {
				say = "long"
			}
			fmt.Fprintf(&b, "w.push('\\n%s.%d');\n", u.name, i)
			if r.y == nil {
				fmt.Fprintf(&b, "for (const x of %s) %s(%s.%s(x));\n", ts.of(n(r.x), r.x), say, u.name, at[i][1])
			} else {
				fmt.Fprintf(&b, "for (const x of %s) for (const y of %s) %s(%s.%s(x, y));\n", ts.of(n(r.x), r.x), ts.of(n(r.y), r.y), say, u.name, at[i][1])
			}
		}
	}
	put(t, dir, "main.mjs", head.String()+`
const w = [];
const whole = v => w.push(typeof v !== 'number' ? 'not_a_number:' + v : Object.is(v, -0) ? '-0' : Number.isSafeInteger(v) ? '' + v : 'not_safe:' + v);
const long = v => w.push(typeof v !== 'bigint' ? 'not_a_bigint:' + v : '' + v);
`+ts.text.String()+b.String()+"process.stdout.write(w.join(' '));\n")
	return answers(t, dir, "node", "main.mjs")
}

var (
	flagged  = regexp.MustCompile(`^(\s*)(%[\w.]+) = (add|sub|mul|shl)( nuw)?( nsw)? (i\d+) ([^ ,]+), ([^ ,]+)(.*)$`)
	named    = regexp.MustCompile(`%[\w.]+`)
	defines  = regexp.MustCompile(`^\s*(%[\w.]+) = (\w+)`)
	choice   = regexp.MustCompile(`^\s*(%[\w.]+) = select i1 ([^ ,]+), \S+ ([^ ,]+), \S+ ([^ ,]+)$`)
	samesign = regexp.MustCompile(`^(\s*)(%[\w.]+) = icmp samesign (\w+) (i\d+) ([^ ,]+), ([^ ,]+)(.*)$`)
	shifted  = regexp.MustCompile(`^(\s*)(%[\w.]+) = (lshr|ashr) (i\d+) ([^ ,]+), ([^ ,]+)(.*)$`)
)

// nonnull and ranged are what a function says of a parameter, outside which it is poison.
var (
	nonnull = regexp.MustCompile(`ptr nonnull [^%,]*(%[\w.]+)`)
	ranged  = regexp.MustCompile(`(i\d+) range\(i\d+ (-?\d+), (-?\d+)\) (%[\w.]+)`)
)

// pure are the instructions that make of none none, and are not told of it.
var pure = map[string]bool{"add": true, "sub": true, "mul": true, "shl": true, "lshr": true, "ashr": true, "and": true, "or": true, "xor": true, "icmp": true,
	"zext": true, "sext": true, "trunc": true, "bitcast": true, "getelementptr": true, "insertvalue": true, "extractvalue": true}

// askFlags is the text of a module with each premise of an instruction made a question: `nuw` and `nsw` of a sum, a difference, a product and a shift, a shift's count below its width, and samesign. The instruction is left with no
// flag, and where a premise is false the driver is told the line.
func askFlags(ll string) (string, int) {
	var out strings.Builder
	asked, decl, params := 0, map[string]bool{}, ""
	poison := map[string]string{} // the values that may be none, each with the bit that says so
	for i, line := range strings.Split(ll, "\n") {
		n := 0
		tell := func(cond string) { fmt.Fprintf(&out, "  call void @corner_flag(i1 %s, i32 %d)\n", cond, i+1) }
		tmp := func(f string, as ...any) string {
			n++
			v := fmt.Sprintf("%%corner.%d.%d", i, n)
			fmt.Fprintf(&out, "  %s = %s\n", v, fmt.Sprintf(f, as...))
			return v
		}
		// ask is that v is none where cond holds, told where v is read and not here
		ask := func(v, cond string) {
			asked++
			if was := poison[v]; was != "" {
				cond = tmp("or i1 %s, %s", was, cond)
			}
			poison[v] = cond
		}
		if strings.HasPrefix(line, "define ") {
			params = line
			clear(poison)
			out.WriteString(line + "\n")
			continue
		}
		if params != "" { // what is said of its parameters, at a function's first instruction
			if strings.HasSuffix(line, ":") {
				out.WriteString(line + "\n")
				continue
			}
			for _, m := range nonnull.FindAllStringSubmatch(params, -1) {
				tell(tmp("icmp eq ptr %s, null", m[1]))
				asked++
			}
			for _, m := range ranged.FindAllStringSubmatch(params, -1) { // lo ≤ v < hi on the circle of the width
				ty, v := m[1], m[4]
				asked++
				tell(tmp("icmp uge %s %s, %s", ty, tmp("sub %s %s, %s", ty, v, m[2]), tmp("sub %s %s, %s", ty, m[3], m[2])))
			}
			params = ""
		}
		// WHAT IS MADE OF NONE IS NONE, and a choice is none where what it chooses is (LangRef, poison values): an arm that is computed and not taken says nothing. Whatever else reads
		// one is told: a store, an answer, a branch, a call, a division
		if m := choice.FindStringSubmatch(line); m != nil {
			or := func(v string) string { return cmp.Or(poison[v], "false") }
			if poison[m[2]]+poison[m[3]]+poison[m[4]] != "" {
				poison[m[1]] = tmp("or i1 %s, %s", or(m[2]), tmp("select i1 %s, i1 %s, i1 %s", m[2], or(m[3]), or(m[4])))
			}
		} else {
			d := defines.FindStringSubmatch(line)
			makes := d != nil && pure[d[2]]
			for _, v := range named.FindAllString(line, -1) {
				switch {
				case poison[v] == "" || d != nil && v == d[1]:
				case makes:
					if poison[d[1]] == "" {
						poison[d[1]] = poison[v]
					} else {
						poison[d[1]] = tmp("or i1 %s, %s", poison[d[1]], poison[v])
					}
				default:
					tell(poison[v])
				}
			}
		}
		if m := flagged.FindStringSubmatch(line); m != nil {
			op, nuw, nsw, ty, a, b := m[3], m[4] != "", m[5] != "", m[6], m[7], m[8]
			fmt.Fprintf(&out, "%s%s = %s %s %s, %s%s\n", m[1], m[2], op, ty, a, b, m[9])
			if op == "shl" {
				ask(m[2], tmp("icmp uge %s %s, %s", ty, b, ty[1:]))
				if nuw {
					ask(m[2], tmp("icmp ne %s %s, %s", ty, tmp("lshr %s %s, %s", ty, m[2], b), a))
				}
				if nsw {
					ask(m[2], tmp("icmp ne %s %s, %s", ty, tmp("ashr %s %s, %s", ty, m[2], b), a))
				}
				continue
			}
			for _, k := range []struct {
				on   bool
				sign string
			}{{nuw, "u"}, {nsw, "s"}} {
				if k.on {
					f := fmt.Sprintf("@llvm.%s%s.with.overflow.%s", k.sign, op, ty)
					decl[fmt.Sprintf("declare {%s, i1} %s(%s, %s)", ty, f, ty, ty)] = true
					ask(m[2], tmp("extractvalue {%s, i1} %s, 1", ty, tmp("call {%s, i1} %s(%s %s, %s %s)", ty, f, ty, a, ty, b)))
				}
			}
			continue
		}
		if m := samesign.FindStringSubmatch(line); m != nil {
			fmt.Fprintf(&out, "%s%s = icmp %s %s %s, %s%s\n", m[1], m[2], m[3], m[4], m[5], m[6], m[7])
			ask(m[2], tmp("icmp slt %s %s, 0", m[4], tmp("xor %s %s, %s", m[4], m[5], m[6])))
			continue
		}
		out.WriteString(line + "\n")
		if m := shifted.FindStringSubmatch(line); m != nil {
			ask(m[2], tmp("icmp uge %s %s, %s", m[4], m[6], m[4][1:]))
		}
	}
	for d := range decl {
		if !strings.Contains(ll, d[strings.Index(d, "@"):strings.Index(d, "(")+1]) {
			out.WriteString(d + "\n")
		}
	}
	out.WriteString("declare void @corner_flag(i1, i32)\n")
	return out.String(), asked
}

func llvmTool(name string) string {
	at := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", name+".exe")
	if _, err := os.Stat(at); err != nil {
		return name
	}
	return at
}

// rowsOnWindows links the rows, their flags asked, with a driver in C. A number past the word comes back a numeral: its length, its digits base 2⁶⁴, and 2m + s of its m digits and its sign, whose shape is asked too.
func rowsOnWindows(t *testing.T, dir string, us []cornerUnit) string {
	names := map[string]bool{}
	var objs []string
	for _, u := range us {
		asked, n := askFlags(u.code)
		if n == 0 {
			t.Fatal("no premise of an instruction is asked")
		}
		put(t, dir, u.name+".ll", asked)
		objs = append(objs, u.name+".ll")
		for _, m := range regexp.MustCompile(`(?m)^declare dllimport .*? @(\w+)\(`).FindAllStringSubmatch(u.code, -1) {
			names[m[1]] = true
		}
	}
	ts := &tables{names: map[string]string{}, write: func(name, n string, xs []*big.Int) string {
		return fmt.Sprintf("static const u64 %s[][%s] = {%s};\n", name, n, joined(xs, func(x *big.Int) string {
			var ds []string
			for k := int(n[0]-'0') - 1; k >= 0; k-- {
				ds = append(ds, fmt.Sprintf("0x%xULL", new(big.Int).And(new(big.Int).Rsh(x, uint(64*k)), plus(p2(64), -1))))
			}
			return "{" + strings.Join(ds, ", ") + "}"
		}))
	}}
	var b, m strings.Builder
	for _, u := range us {
		for i, r := range u.rows {
			name := strings.TrimPrefix(llvm.Name(u.fs[i].Name), "@")
			numeral := strings.HasPrefix(u.fs[i].Results[0], "array")
			ret, say := "u64", "word"
			if numeral {
				ret, say = "const u64 *", "numeral"
			}
			var params, args, loops []string
			for j, s := range r.operands() {
				v, d := "xy"[j:j+1], s.digits()
				a := ts.of(fmt.Sprint(d), s)
				loops = append(loops, fmt.Sprintf("for (int %s = 0; %s < sizeof %s / sizeof *%s; %s++)", v, v, a, a, v))
				for k := range d {
					params, args = append(params, "u64"), append(args, fmt.Sprintf("%s[%s][%d]", a, v, k))
				}
			}
			fmt.Fprintf(&b, "%s %s(%s);\nstatic void t%s(void) { %s %s(%s(%s)); }\n", ret, name, strings.Join(params, ", "), name, strings.Join(loops, " "), say, name, strings.Join(args, ", "))
			fmt.Fprintf(&m, "row(\"%s.%d\"); t%s();\n", u.name, i, name)
		}
	}
	return driveWindows(t, dir, objs, names, `static int flag;
void corner_flag(_Bool bad, int line) { if (bad && !flag) flag = line; }
static void said(void) { if (flag) { put('!'); int f = flag; char d[12]; int n = 0; do d[n++] = '0' + f % 10; while (f /= 10); while (n) put(d[--n]); flag = 0; } }
static void row(const char *s) { put('\n'); while (*s) put(*s++); flush(); }
static void word(u64 v) { put(' '); hex(v, 0); said(); }
static void numeral(const u64 *p) {
	u64 h = p[p[0]], m = h >> 1;
	put(' ');
	if (m >= p[0] || m && !p[m] || !m && h & 1) { put('?'); hex(h, 0); return; }
	put(h & 1 ? '-' : '+');
	if (!m) put('0');
	for (u64 i = m; i > 0; i--) hex(p[i], i < m);
	said();
}
`+ts.text.String()+b.String(), m.String())
}

// driveWindows links the modules in objs with a driver in C, whose main is body, and runs it. names are the kernel32 functions the modules call besides the driver's.
func driveWindows(t *testing.T, dir string, objs []string, names map[string]bool, decls, body string) string {
	for _, n := range []string{"GetStdHandle", "WriteFile", "ExitProcess", "HeapAlloc", "HeapFree", "GetProcessHeap"} {
		names[n] = true
	}
	def := "LIBRARY kernel32.dll\nEXPORTS\n"
	for n := range names {
		def += n + "\n"
	}
	put(t, dir, "k.def", def)
	put(t, dir, "main.c", `typedef unsigned long long u64;
__declspec(dllimport) void *GetStdHandle(unsigned);
__declspec(dllimport) int WriteFile(void *, const void *, unsigned, unsigned *, void *);
__declspec(dllimport) void ExitProcess(unsigned);
static char buf[1 << 16];
static int used;
static void flush(void) { unsigned n; WriteFile(GetStdHandle(-11), buf, used, &n, 0); used = 0; }
static void put(char c) { if (used == sizeof buf) flush(); buf[used++] = c; }
static void hex(u64 v, int all) { for (int k = 60; k >= 0; k -= 4) if (all || k == 0 || v >> k) put("0123456789abcdef"[v >> k & 15]); }
int _fltused;
__attribute__((naked)) void __chkstk(void) { __asm__("ret"); } // the whole stack is committed
`+decls+"void start(void) {\n"+body+"flush(); ExitProcess(0);\n}\n")
	tool(t, dir, llvmTool("llvm-dlltool"), "-m", "i386:x86-64", "-d", "k.def", "-l", "k.lib")
	link := []string{"/subsystem:console", "/entry:start", "/nodefaultlib", "/stack:4194304,4194304", "/out:rows.exe", "k.lib"}
	for _, f := range append([]string{"main.c"}, objs...) {
		link = append(link, f+".obj")
		tool(t, dir, llvmTool("clang"), "--target=x86_64-pc-windows-msvc", "-O0", "-ffreestanding", "-Wno-override-module", "-c", f, "-o", f+".obj")
	}
	tool(t, dir, llvmTool("lld-link"), link...)
	return answers(t, dir, filepath.Join(dir, "rows.exe"))
}

// read is a result as the host wrote it: on windows its bits, read as the fact says.
func (h cornerHost) read(s, result string, want *big.Int) string {
	if _, hi, ok := core.IntRangeBig(result); h.target == "java" && (result == core.U64Type || ok && !hi.IsInt64()) { // the unsigned word is a long's 64 bits
		if v, ok := new(big.Int).SetString(s, 10); ok && v.Sign() < 0 {
			return v.Add(v, p2(64)).String()
		}
	}
	if !h.words || s == "" {
		return s
	}
	v, bad, _ := strings.Cut(s, "!")
	z, ok := new(big.Int).SetString(strings.TrimPrefix(v, "+"), 16)
	if !ok {
		return s
	}
	// a word's bits are the signed word's, or where the answer is past it the unsigned word's (the export says so to its caller)
	if !strings.HasPrefix(result, "array") && z.BitLen() == 64 && want.Sign() < 0 {
		z.Sub(z, p2(64))
	}
	if bad != "" {
		return z.String() + ", and a flag of line " + bad + " of its text is false"
	}
	return z.String()
}

var cornerHosts = []cornerHost{
	{"go", false, []string{"go"}, rowsOnGo},
	{"java", false, []string{"javac", "java"}, rowsOnJava},
	{"browser", false, []string{"node"}, rowsOnNode},
	{"windows", true, []string{llvmTool("clang"), llvmTool("lld-link"), llvmTool("llvm-dlltool")}, rowsOnWindows},
}

// twoWords says the signed word beside the unsigned: a quotient or a remainder of one by the other, which a target of two words has no row for and refuses (ADR 0026, 0033).
func twoWords(op string, x, y *cornerSet) bool {
	past := func(s *cornerSet) bool { return s.inWord() && !s.hi.IsInt64() }
	below := func(s *cornerSet) bool { return s.lo.Sign() < 0 && s.lo.IsInt64() && s.hi.IsInt64() }
	// a quotient past both words is the rung's, which holds every operand
	held := func() bool { return new(big.Int).Quo(x.hi, y.hi).CmpAbs(p2(63)) <= 0 }
	switch op {
	case "/":
		return past(y) && below(x) || past(x) && below(y) && held()
	case "%":
		return past(y) && (below(x) || x.lo.Sign() < 0 && y.lo.Cmp(y.hi) == 0) || past(x) && below(y)
	case "mod":
		return past(y) && x.hi.IsInt64()
	}
	return false
}

// unit compiles rows as one program.
func (h cornerHost) unit(dir, name string, rows []cornerRow) (u cornerUnit, err error) {
	var src strings.Builder
	for i, r := range rows {
		if !strings.Contains(src.String(), r.defs) {
			src.WriteString(r.defs)
		}
		src.WriteString(r.text(fmt.Sprintf("r%03d", i), h.words) + "\n") // written as they are ordered
	}
	// A PROGRAM'S ONE SET ABOVE THE WORD is the hull of what its headers say, and a value past it a crash (ADR 0029): one entry says a set no row here leaves
	if !h.words && slices.ContainsFunc(rows, h.wide) {
		src.WriteString("export fn zz(x ∈ -2^700..2^700) (Int) { x }\n")
	}
	file := func(ext string) string { return filepath.Join(dir, name+"."+ext) }
	if err = os.WriteFile(file("oro"), []byte(src.String()), 0o644); err != nil {
		return
	}
	o := Options{Targets: "../../targets", Path: "../../lib", Src: file("oro"), Target: h.target, Out: file("out"), IR: file("ir"), Name: name, Package: "main", PackageSaid: h.target == "go"}
	if err = compile(o, func() {}); err != nil {
		return
	}
	u = cornerUnit{name: name, rows: rows}
	for ext, to := range map[string]*string{"out": &u.code, "ir": &u.ir} {
		b, err := os.ReadFile(file(ext))
		if err != nil {
			return u, err
		}
		*to = string(b)
	}
	p, err := ir.Read(u.ir)
	if err != nil {
		return u, err
	}
	for _, f := range p.Funcs { // the rows', and not a library's
		if strings.HasPrefix(f.Name, name+"-r") {
			u.fs = append(u.fs, f)
		}
	}
	if len(u.fs) != len(rows) {
		return u, fmt.Errorf("%d rows and %d functions", len(rows), len(u.fs))
	}
	return u, nil
}

// askRows compiles rows for a host, runs them together, and gives what is wrong, a line for each row that is, with the canonical text of what was compiled.
func (h cornerHost) askRows(t *testing.T, rows []cornerRow) (wrong []string, text string, asked int) {
	t.Helper()
	dir := t.TempDir()
	rows = slices.DeleteFunc(slices.Clone(rows), func(r cornerRow) bool {
		y, f := r.y, strings.Fields(r.term)
		if y == nil && len(f) == 3 && strings.HasPrefix(f[2], "(") {
			c, _ := new(big.Int).SetString(strings.Trim(f[2], "()"), 10)
			y = setOf(c, c)
		}
		return h.target != "browser" && y != nil && len(f) == 3 && twoWords(f[1], r.x, y)
	})
	slices.SortStableFunc(rows, func(a, b cornerRow) int { // those of the words alone in programs of their own, where no header says a set above the word
		w := map[bool]int{true: 1}
		return w[h.words && a.long || !h.words && h.wide(a)] - w[h.words && b.long || !h.words && h.wide(b)]
	})
	const most = 160
	us := make([]cornerUnit, (len(rows)+most-1)/most)
	errs := make([]error, len(us))
	var wg sync.WaitGroup
	free := make(chan bool, 3)
	for i := range us {
		wg.Add(1)
		go func() {
			defer wg.Done()
			free <- true
			us[i], errs[i] = h.unit(dir, fmt.Sprintf("c%d", i), rows[i*most:min(len(rows), (i+1)*most)])
			<-free
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			said := err.Error()
			if m := regexp.MustCompile(`\br(\d+): `).FindStringSubmatch(said); m != nil {
				k, _ := strconv.Atoi(m[1])
				said = rows[i*most+k].text("r"+m[1], h.words) + "\n" + said
			}
			wrong = append(wrong, fmt.Sprintf("%s: %.900s", h.target, said))
		}
	}
	if wrong != nil {
		return
	}
	got := map[string][]string{}
	for _, l := range strings.Split(h.run(t, dir, us), "\n") {
		if w := strings.Fields(l); len(w) > 0 {
			got[w[0]] = w[1:]
		}
	}
	for _, u := range us {
		text += u.ir
		for i, r := range u.rows {
			ys := r.other()
			g := got[fmt.Sprintf("%s.%d", u.name, i)]
			if len(g) != len(r.x.at)*len(ys) {
				wrong = append(wrong, fmt.Sprintf("%s: %s: %d answers of %d", h.target, r.text("f", h.words), len(g), len(r.x.at)*len(ys)))
				continue
			}
			bad, first := 0, ""
			for j, x := range r.x.at {
				for k, y := range ys {
					asked++
					want := r.val(x, y)
					if a := h.read(g[j*len(ys)+k], u.fs[i].Results[0], want); a != want.String() {
						if bad++; bad == 1 {
							first = fmt.Sprintf("at x = %s, y = %v it is %s, and is said to be %s", x, y, want, a)
						}
					}
				}
			}
			if bad > 0 {
				wrong = append(wrong, fmt.Sprintf("%s: %s: %d of %d answers, %s", h.target, r.text("f", h.words), bad, len(g), first))
			}
		}
	}
	return wrong, text, asked
}

func (h cornerHost) there(t *testing.T) bool {
	for _, n := range h.needs {
		if _, err := exec.LookPath(n); err != nil {
			t.Logf("%s: no %s", h.target, n)
			return false
		}
	}
	return true
}

func TestEachRowHoldsAtItsCorners(t *testing.T) {
	planted.Beside(t)
	for _, h := range cornerHosts {
		if !h.there(t) {
			continue
		}
		t.Run(h.target, func(t *testing.T) {
			tg, err := emit.LoadTargetLayers(h.target, []string{"../../targets"}, []string{"../../lib"})
			if err != nil {
				t.Fatal(err)
			}
			rows := cornerRows(tg, h.words)
			wrong, text, asked := h.askRows(t, rows)
			for i, w := range wrong {
				if i == 12 {
					t.Errorf("and %d more", len(wrong)-i)
					break
				}
				t.Error(w)
			}
			missing := rowsAsked(tg, text)
			for _, n := range missing {
				if rowsNotAsked[h.target+" "+n] == "" {
					t.Errorf("%s: no row chooses %s: give it operands that do", h.target, n)
				}
			}
			for n := range rowsNotAsked {
				if g, name, _ := strings.Cut(n, " "); g == h.target && !slices.Contains(missing, name) {
					t.Errorf("%s is said not to be asked, and is", n)
				}
			}
			t.Logf("%d rows, %d answers", len(rows), asked)
		})
	}
}

// slotReused gives a function a table of 200,000 or none, and the function makes one as long.
const slotReused = "again200(if x > 7 { 'some(array { (k + x) mod 256 : k ∈ 0..199999 }) } else { 'none }, x)"

// EACH WRONG ANSWER OF THIS KIND, PLANTED AGAIN, IS FOUND BY A ROW and by no program made for it: the rows are the test's own, chosen by their terms and sets.
func TestARowFindsTheWrongAnswers(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		what  string
		plant *bool
		host  int
		terms []string // of the rows asked, each with its sets where it says them
	}{
		{"a table's zero is null (2026-12-16)", &llvm.PlantZeroTableNull, 3, []string{"(if x > 4 { first"}},
		{"an empty slot's copy is as long as the arm's that chose it (2026-12-25)", &ir.PlantZeroCopiedLong, 3, []string{slotReused}},
		{"a literal past 2^63 is negative in two words", &llvm.PlantWideLiteralSigned, 3, []string{"((x * y + (18446744073709551615)) mod 2^128) >> 64", "((x * y * (9223372036854775808)) mod 2^128) >> 64"}},
		{"a residue of an integer past 2^53 is rounded (2026-12-20)", &ir.PlantWrapMadeExact, 2, []string{"(x | y) mod 2^30", "((x * y) mod 2^64 * x) mod 2^32"}},
		{"a constant past two digits is cut", &ir.PlantConstantInTwoDigits, 3, []string{"((if x > 7 { (2^64 * 73786976294838206463) mod 2^130 } else { x }) >> 50) mod 2^33"}},
		{"a shift has its count's width", &java.PlantShiftByItsCount, 1, []string{"x >> y"}},
		{"a subtraction's ends are compared as doubles (2026-12-25)", &llvm.PlantNuwByDoubles, 3, []string{"x - y ∈ 4611686018427387904..4611686018427387909"}},
		{"a wrapping operation of two words keeps its flag", &llvm.PlantResidueFlagged, 3, []string{"((x * y) mod 2^64 * x) mod 2^65"}},
		{"an entry's unsigned word is read signed in two words", &java.PlantEntryWordSigned, 1, []string{"x + y", "x * y"}},
		{"a constant is converted as it is written, which Go refuses", &golang.PlantConstantConvertedExactly, 0, []string{"x - (-1)", "x - (-3)"}},
		{"a shifted literal is Java's int", &java.PlantShiftedLiteralAnInt, 1, []string{"(1) << x", "(2147483647) << x", "(18446744073709551615) >> x"}},
	} {
		h := cornerHosts[c.host]
		if !h.there(t) {
			continue
		}
		tg, err := emit.LoadTargetLayers(h.target, []string{"../../targets"}, []string{"../../lib"})
		if err != nil {
			t.Fatal(err)
		}
		rows := slices.DeleteFunc(cornerRows(tg, h.words), func(r cornerRow) bool {
			return !slices.ContainsFunc(c.terms, func(s string) bool {
				return s == r.term || s == r.term+" ∈ "+r.x.String() || strings.HasPrefix(s, "(if x > 4") && r.defs != ""
			})
		})
		rows = rows[:min(len(rows), 160)]
		*c.plant = true
		wrong, _, asked := h.askRows(t, rows)
		*c.plant = false
		if len(wrong) == 0 {
			t.Errorf("planted, %s: %d answers of %d rows and none is wrong", c.what, asked, len(rows))
			continue
		}
		t.Logf("planted, %s: %d of %d rows, as %s", c.what, len(wrong), len(rows), wrong[0])
	}
}
