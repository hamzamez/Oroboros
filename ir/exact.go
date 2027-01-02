package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// EVERY INTEGER IS THE INTEGER IT IS (sets-are-claims-research §3, the design
// A; hamza 2026-11-21: "A an intermediate outside E yes", "report is enough").
//
// ρ(v) is the cheapest representation whose domain holds v's proven fact, over
// the chain each target provides: the signed word S, the unsigned word U, the
// double word E (ADR 0149), and ℤ, the rung. A declared set is a claim and
// chooses nothing, so an operation is never refused for its size: what lies
// in none of S, U and E is held exactly, and reported. The demand is
//
//	D_A = { v | v a language operation's result, fact(v) ⊄ S, fact(v) ⊄ U,
//	        v ∉ E's selection }
//
// E's selection being the double word's greatest fixed point (SelectDouble),
// which takes only an intermediate read back into a word: a·b in E whose one
// use is a·b·c past E is not E's, and the rung's own closure takes it with
// its use. The rung then holds the least set of values meeting D_A and every
// other demand (big.go's solve). A refusal is left only where a value must
// enter a bounded set, a sink: a table's index or element, a host's word, an
// entry point's word, a claim; the rung refuses there, as it did.
//
// D_A is empty for every program whose operations the decision proves in a
// word or E, so no program accepted before changes; it is non-empty exactly
// where the decision refused for size.

// WordsOnly is `-words`: no operation is held in ℤ by its size, and one the
// machine's words and E do not hold is refused, as before A. An option for a
// program that must allocate nothing.
var WordsOnly bool

// PlantTaintIgnored demands a value in ℤ though it flows into a sink: under
// -checked a product stored into a table is then refused at the store, not
// trapped where it leaves the word (TestAnIntermediatePastEIsTheIntegersOwn).
var PlantTaintIgnored bool

// PlantTaintThroughAWord taints what a value proven in a word is made of: a·b·c % 7 returned as a word is then refused, though the rung computes it (TestTheResidueOfAnIntegerIsAWord,
// TestAnIntermediatePastEIsTheIntegersOwn).
var PlantTaintThroughAWord bool

// PlantPairSinks keeps a host's any and a result declared in U sinks on a
// target whose U is a pair: a division of a value of U printed is then refused
// again (TestAPairLeavesForTheIntegers).
var PlantPairSinks bool

// atAny says a host's parameter takes a value of any kind.
func atAny(p emit.Prim, j int) bool {
	return j < len(p.Args) && (anySet(p.Args[j]) || p.Kind == "stmt" && p.Args[j] == "")
}

func anySet(ty string) bool { return ty == "any" || ty == "Any" }

// listsOfAny are the table literals that are the list of a variadic call at the host's any and nothing else, `console.log("at", x)`: each entry is an argument of the call, and stands where one of any
// kind does. Said by the use, since a list's type is its first entry's until the types are final. PlantListOfAnyApart.
func listsOfAny(tg *emit.Target, f *Func) map[V]bool {
	lists := map[V]bool{}
	if PlantListOfAnyApart {
		return lists
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OArray && len(s.Res) == 1 {
				lists[s.Res[0]] = true
			}
		}
	})
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			delete(lists, pi.Of)
		}
		for _, a := range r.Args {
			delete(lists, a)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for j, a := range s.Args {
				if s.Op == OCall {
					if p := tg.Prims.At(s.Name); p.Variadic && j == len(p.Args)-1 && anySet(ElemOf(tg, p.Args[j])) {
						continue
					}
				}
				delete(lists, a)
			}
		}
	})
	return lists
}

// PlantListOfAnyApart has a value of U in a list of any kind be no argument at any, so it is refused or written as its digits (TestAPairLeavesForTheIntegers).
var PlantListOfAnyApart bool

// PlantExactDemandOff leaves D_A empty: a product of three words past E is
// then refused again (TestAnIntermediatePastEIsTheIntegersOwn).
var PlantExactDemandOff bool

// exactDemand is D_A of the decided f and its report: the operations past
// every word, and those of U the pair does not compute, each counted with the
// first of them as the program wrote them.
//
// ON A TARGET WHOSE U IS A PAIR (JavaScript's, ADR 0151), U holds a value only
// where the pair covers its uses: D_A takes PairsLeaving too, a value of U the
// pair cannot compute with, and the rung's closure the rest.
func exactDemand(tg *emit.Target, f *Func, sig *core.Sig) (map[V]bool, exactReport) {
	var rep exactReport
	if WordsOnly || PlantExactDemandOff || !tg.HoldsZ() {
		return nil, rep
	}
	fs := f.facts
	if len(fs) != f.NV() {
		return nil, rep
	}
	sLo, sHi := ei(tg.Word.Lo), ei(tg.Word.Hi)
	leaving, ops := PairsLeaving(tg, f, sig)
	inU := func(v V, x iv) bool {
		return (tg.Word.Unsigned || tg.Word.Pair && !leaving[v]) && x.within(ei(0), u64Max)
	}
	var e, taint map[V]bool
	out := map[V]bool{}
	inOrder(f, func(s *Stmt) {
		if len(s.Res) != 1 || s.Name != "" || s.Mode == MWrap || s.Mode == MWrapPair || !langOp(s) {
			return
		}
		if !(s.Op.IsArith() || s.Op.IsBit()) {
			return
		}
		v := s.Res[0]
		x := fs[v].v
		// A DIVISION OF WHAT NO WORD HOLDS BY AN UNSIGNED WORD, where the double word has none (its divisor is a constant, or its quotient a word): exact, and its answer, proven in a
		// word, comes back into it. `a % y` at a below 2^128 and y below 2^64 was refused, held in two words that agree on no order (u128lang-2026-12-13). PlantDivisorPastTheWord.
		if (s.Op == ODiv || s.Op == ORem || s.Op == OMod) && len(s.Args) == 2 && !x.bot && !PlantDivisorPastTheWord {
			a, b := fs[s.Args[0]].v, fs[s.Args[1]].v
			words := func(y iv) bool { return y.within(sLo, sHi) || y.within(ei(0), u64Max) }
			if !a.bot && !words(a) && b.within(ei(0), u64Max) && !b.within(sLo, sHi) && !x.within(sLo, sHi) {
				if e == nil {
					e = predictedDoubles(tg, f)
				}
				if !e[v] && !(e[s.Args[0]] && dividesByWord(tg, fs, s)) {
					out[v] = true
				}
				return
			}
		}
		if x.bot || x.within(sLo, sHi) || inU(v, x) {
			return
		}
		ofU := leaving[v] && x.within(ei(0), u64Max)
		if e == nil && !ofU { // E's selection, on a clone: nothing marked
			e = predictedDoubles(tg, f)
		}
		if !ofU && e[v] {
			return
		}
		if taint == nil {
			taint = tainted(tg, f, sig)
		}
		if taint[v] && !PlantTaintIgnored {
			return // it would carry ℤ into a sink: a word, refused or trapped
		}
		out[v] = true
		// EACH OPERATION BY ITS SOURCE, as J writes it: the application it lowers,
		// or, derived by a rewrite (Of), its own kind in the application it was
		// derived from, so two from one rounding are told apart
		short := func(t string) string {
			if len(t) > 48 {
				return strings.ToValidUTF8(t[:45], "") + "..." // no half of a letter
			}
			return t
		}
		src := s.Op.String()
		switch {
		case s.Src != nil:
			src = short(core.ShowTerm(s.Src))
		case s.Of != nil:
			src = s.Op.String() + " in " + short(core.ShowTerm(s.Of))
		}
		if ofU {
			rep.pair.add(src, whereOf(f, s))
		} else {
			rep.past.add(src, whereOf(f, s))
		}
	})
	// A RESULT DECLARED `Int` IS ℤ's (ADR 0147 item 3), and a yield between the two words asks for it as one past both does: the rung meets the demand where it runs (big.go, collect), and where the target holds ℤ by its
	// own numerals it runs for a demand alone. `(Int) { a + c }` in [1, 2⁶³ + 2⁴⁰) was refused on windows, and accepted with 2⁶⁴ added to it, or with `x ∈ Int` said first (ring-2026-12-14). PlantResultIntIsTheWord.
	if !tg.HasBig() && !PlantResultIntIsTheWord {
		for j := range f.Results {
			if !resultIsZ(sig, j) {
				continue
			}
			for _, args := range ownExits(f.Body, TYield) {
				if j < len(args) && isInt(f.Types[args[j]]) {
					if x := fs[args[j]].v; !x.bot && !x.within(sLo, sHi) && x.within(ep{}, u64Max) {
						out[args[j]] = true
					}
				}
			}
		}
	}
	// AN OPERATION THE PAIR HAS NOT whose value is a word's, or a truth value: computed in ℤ, and back (big.go, offPair)
	for v := range ops {
		if f.Types[v] == "bool" || !fs[v].v.bot && fs[v].v.within(sLo, sHi) {
			out[v] = true
		}
	}
	// THE PAIRS' JOINS: a loop's variable of U the pair cannot divide is
	// demanded as a value, not counted as an operation
	for v := range leaving {
		if out[v] || fs[v].v.bot || fs[v].v.within(sLo, sHi) {
			continue
		}
		if taint == nil {
			taint = tainted(tg, f, sig)
		}
		if !taint[v] || PlantTaintIgnored {
			out[v] = true
		}
	}
	// A CONSTANT OUTSIDE S is supply (integers.md §1a, ADR 0156), held exactly
	// whatever reads it, a sink refusing it since no word holds it; on a target
	// whose U is a pair, a constant of U is the pair's where the pair computes
	// its uses, as every value of U is (ADR 0151), its two digits. Only a word
	// narrower than int64 meets one (JavaScript's); with no rung run there, it
	// reached the host as a Number.
	if !PlantConstantInTheWord {
		var other map[V]bool
		if tg.Word.Pair {
			other = constUsesOutsideThePair(f)
		}
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op != OConst || s.Lit == nil || s.Lit.Kind != core.KInt || len(s.Res) != 1 {
					continue
				}
				v := s.Res[0]
				x := fs[v].v
				// a constant of U is the unsigned word's where the target has one
				// (ADR 0033), and the pair's where its uses are the pair's (ADR 0151)
				inU := x.within(ei(0), u64Max)
				pair := tg.Word.Pair && !leaving[v] && !other[v] && inU
				if !x.within(sLo, sHi) && !pair && !(tg.Word.Unsigned && inU) {
					out[v] = true
				}
			}
		})
	}
	if len(out) == 0 {
		return nil, rep
	}
	return out, rep
}

// digitQuotient is the two-digit lemma at s's operands: the quotient of the one by the other is a digit (interval.go's numeralQuotient).
func digitQuotient(tg *emit.Target, f *Func, fs []fact, s *Stmt) bool {
	if s.Digit {
		return true
	}
	a := newIntervals(tg, f)
	a.fs = fs
	_, ok := a.numeralQuotient(s.Args[0], s.Args[1])
	return ok
}

// PlantDivisorPastTheWord leaves such a division to the words (TestAnExactValueComesBackIntoTheUnsignedWord).
var PlantDivisorPastTheWord bool

// constUsesOutsideThePair are the values some use of which the pair does not
// compute as an operation of U: a call's argument (a host's, `decimal`'s, a
// print's), where a value typed as a word is the host's Number; a table's
// element, whose storage is the word, a Number (a literal [2⁶³ − 1] printed
// 2⁶³ at HEAD: the table, a sink, now refuses it); an index; the function's own
// result. An operation, a comparison or a join is the pair's (ADR 0151); a
// constant of U read only so is its two digits.
func constUsesOutsideThePair(f *Func) map[V]bool {
	other := map[V]bool{}
	var walk func(r *Region, top bool)
	walk = func(r *Region, top bool) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch {
			case s.Name == "" && (s.Op.IsArith() || s.Op.IsBit() || s.Op.IsCmp()):
			case s.Op == OIf || s.Op == OLoop || s.Op == OThe:
			default:
				for _, a := range s.Args {
					other[a] = true
				}
			}
			for _, sub := range s.Sub {
				walk(sub, false)
			}
		}
		if top && r.T == TYield {
			for _, a := range r.Args {
				other[a] = true
			}
		}
		if r.T == TBranch {
			walk(r.Then, top)
			walk(r.Else, top)
		}
	}
	walk(f.Body, true)
	return other
}

// exactReport is D_A's operations: past every word and the double word, and
// of U where the pair does not compute them.
type exactReport struct{ past, pair opList }

// opList is the operations held exactly, each as written and at its line: the whole list, so
// the report is D_A itself and not a sample of it (hamza, "report is enough"). One said of a line twice,
// as what a library's loop is written out at each of its calls, is said once, with how often.
type opList struct {
	n    int
	seen []heldOp
}

type heldOp struct {
	src, at string
	n       int
}

func (l *opList) add(src, at string) {
	l.n++
	if !PlantReportRepeats {
		for i := range l.seen {
			if x := &l.seen[i]; x.src == src && x.at == at {
				x.n++
				return
			}
		}
	}
	if !PlantReportFirstFour || len(l.seen) < 4 {
		l.seen = append(l.seen, heldOp{src, at, 1})
	}
}

// PlantReportRepeats says one operation as often as it stands, as before: 179 times "mul; add" (TestTheReportSaysWhere).
var PlantReportRepeats bool

// whereOf is the line of the program s was staged at, "" where it is not known.
func whereOf(f *Func, s *Stmt) string {
	if s.Line <= 0 || PlantReportNowhere {
		return ""
	}
	return core.Where(s.Line, f.Name)
}

// PlantReportNowhere names an operation without its line (TestTheReportSaysWhere).
var PlantReportNowhere bool

// PlantReportFirstFour keeps the first four, as before: a fifth operation is
// then missing from the report (TestTheReportNamesEveryOperation).
var PlantReportFirstFour bool

// String is the operations by the lines they stand on, in the order the first of each line came: `line 9: at + i; n + 1; line 8: at + n`.
func (l opList) String() string {
	var out []string
	said, n := map[string]bool{}, 0
	for _, x := range l.seen {
		if said[x.at] {
			continue
		}
		said[x.at] = true
		first := true
		for _, y := range l.seen {
			if y.at != x.at {
				continue
			}
			s := y.src
			if y.n > 1 {
				s += fmt.Sprintf(" (%d times)", y.n)
			}
			if first && y.at != "" {
				s = y.at + ": " + s
			}
			first, n, out = false, n+y.n, append(out, s)
		}
	}
	if l.n > n {
		out = append(out, "…")
	}
	return strings.Join(out, "; ")
}

// exactNotes is the report of D_A: how many operations the machine's readings
// do not hold, computed as the integers they are, and each of them; on a
// target whose U is a pair, those of U it holds exactly for want of the pair's
// operation, a separate line, since they are not past the words.
func exactNotes(name string, r exactReport) []string {
	var out []string
	if r.past.n > 0 {
		out = append(out, fmt.Sprintf("%s: %d operation(s) past every word and the double word, held exactly: %s",
			name, r.past.n, r.past))
	}
	if r.pair.n > 0 {
		out = append(out, fmt.Sprintf("%s: %d operation(s) of the unsigned word that its pair does not compute, "+
			"held exactly: %s", name, r.pair.n, r.pair))
	}
	return out
}

// tainted is the set of values that must stay words because holding them
// exactly would carry ℤ into a sink (sets-are-claims-research §3): a value is
// tainted when a sink uses it, and when it is an operand of an operation, or
// an input of a join, whose result is tainted, since the rung's closure makes
// an operation over an exact operand exact. The least fixed point. A tainted
// value past the words is refused for its size, or trapped under -checked,
// where the operation leaves the word, as before A.
//
// A use takes ℤ when it is the language's arithmetic, bit operation or
// comparison; a host's parameter declared above the word, or `decimal`; a join
// (an `if`'s result, a loop's variable or result), its own uses followed; or a
// result declared ℤ. Every other use is a sink.
func tainted(tg *emit.Target, f *Func, sig *core.Sig) map[V]bool {
	fs := f.facts
	bigType := func(ty string) bool { return ty == core.BigType || tg.ValueType(ty) == core.BigType }
	// ON A TARGET WHOSE U IS A PAIR, ℤ leaves for two positions as U does (ADR
	// 0151): a host's parameter of any type, where a value of U is its decimal
	// string in either representation (`pair-box`, `big-box`), and a result
	// declared in U, which is the host's BigInt in either (`pair-bigint`)
	inU := func(v V) bool { return tg.Word.Pair && !PlantPairSinks && fs[v].v.within(ei(0), u64Max) }
	_, back := tg.Prims.Get(rowConv[[2]int{rowZ, rowU}])
	inWord := func(v V) bool {
		x := fs[v].v
		return !x.bot && (x.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) || tg.Word.Unsigned && (back || !tg.HasBig()) && x.within(ep{}, u64Max))
	}
	// recv is each join's receiver for an input: the value it flows into
	recv := map[V][]V{}
	join := func(in []V, out V) {
		for _, a := range in {
			recv[a] = append(recv[a], out)
		}
	}
	lists := listsOfAny(tg, f)
	var operands [][2][]V // an operation's operands and its one result
	sink := map[V]bool{}
	// A TABLE'S ELEMENT IS A NODE (ztable.go): what is stored joins it, and it joins what
	// is read, so a store into a class nothing fixes is no sink
	tables := tableClasses(tg, f, sig)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if e, put, read := tables.elements(s); e >= 0 {
				join(put, e)
				if read >= 0 {
					join([]V{e}, read)
				}
				switch s.Op {
				case OSet, OIndex, OInsert, ORead:
					sink[s.Args[1]] = true
				case OTabulate:
					for _, a := range s.Args {
						sink[a] = true
					}
				}
				continue
			}
			switch {
			case len(s.Res) == 1 && s.Name == "" && (s.Op.IsArith() || s.Op.IsBit()):
				// THE RUNG'S CLOSURE, as solve has it: an operation is exact where an operand is. But WHAT IS PROVEN IN A WORD COMES BACK INTO ONE, whatever made it (big.go's retractions, onto either
				// word), so no sink it reaches is given ℤ, and what it is made of may be. Once a list of operations, a remainder and a bit operation inside S: a mask's result was no word's where it
				// was the unsigned one's, and v mod 2^64 of an integer of any size was refused (ringdouble-2026-12-14).
				args := s.Args
				if inWord(s.Res[0]) && !PlantTaintThroughAWord {
					args = nil
				}
				operands = append(operands, [2][]V{args, {s.Res[0]}})
			case s.Op.IsCmp() && s.Name == "":
				// a comparison of exact values is exact's; its result a boolean
			case isTableDiagonal(tg, s):
				// Δ is of one table and another, whatever holds them: no sink
			case s.Op == OCall:
				p := tg.Prims.At(s.Name)
				for j, a := range s.Args {
					if !(s.Name == "decimal" || j < len(p.Args) && bigType(p.Args[j]) || atAny(p, j) && inU(a)) {
						sink[a] = true
					}
				}
			case s.Op == OArray && lists[s.Res[0]]:
				for _, a := range s.Args {
					if !inU(a) {
						sink[a] = true
					}
				}
			case s.Op == OIf && len(s.Sub) == 2:
				for j, v := range s.Res {
					for _, sub := range s.Sub {
						for _, args := range ownExits(sub, TYield) {
							if j < len(args) {
								join([]V{args[j]}, v)
							}
						}
					}
				}
				if len(s.Args) > 0 {
					sink[s.Args[0]] = true // a condition is a boolean
				}
			case s.Op == OLoop && len(s.Sub) == 1:
				body := s.Sub[0]
				for j, p := range body.Params {
					if j < len(s.Args) {
						join([]V{s.Args[j]}, p)
					}
					for _, args := range ownExits(body, TContinue) {
						if j < len(args) {
							join([]V{args[j]}, p)
						}
					}
				}
				for j, v := range s.Res {
					for _, args := range ownExits(body, TBreak) {
						if j < len(args) {
							join([]V{args[j]}, v)
						}
					}
				}
			case s.Op == OThe:
				if len(s.Args) == 1 && len(s.Res) == 1 {
					join(s.Args, s.Res[0])
				}
			default:
				for _, a := range s.Args {
					sink[a] = true // a table's index or element, a length, a store, …
				}
			}
		}
		if r.T == TBranch {
			sink[r.Cond] = true
		}
	})
	// THE FUNCTION'S RESULTS: a word's, a sink; ℤ's, not
	for _, args := range ownExits(f.Body, TYield) {
		for j, a := range args {
			ty := ""
			if j < len(f.Results) {
				ty = f.Results[j]
			}
			if !(resultIsZ(sig, j) || bigType(ty) || tg.ValueType(ty) == core.U64Type && inU(a)) {
				sink[a] = true
			}
		}
	}
	// A π IS ITS SOURCE, the same value renamed on an arm: tainted together,
	// inside the fixed point, so a chain of πs and what each source feeds are
	// followed (at(q, k + 1)'s index reads the guard's π of k + 1)
	var pis [][2]V
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			if narrows(tg, f, fs, pi) && !PlantTaintThroughATest {
				continue // a name its test put in the word is one, whatever holds its source (ADR 0234)
			}
			pis = append(pis, [2]V{pi.V, pi.Of})
		}
	})
	// THE LEAST FIXED POINT, backward: a tainted result taints its operands, a
	// tainted receiver its inputs
	t := map[V]bool{}
	for v := range sink {
		t[v] = true
	}
	for changed := true; changed; {
		changed = false
		for _, o := range operands {
			if t[o[1][0]] {
				for _, a := range o[0] {
					if !t[a] {
						t[a], changed = true, true
					}
				}
			}
		}
		for a, outs := range recv {
			if t[a] {
				continue
			}
			for _, out := range outs {
				if t[out] {
					t[a], changed = true, true
					break
				}
			}
		}
		for _, pi := range pis {
			if t[pi[0]] != t[pi[1]] {
				t[pi[0]], t[pi[1]], changed = true, true, true
			}
		}
	}
	return t
}

// PlantTaintThroughATest carries a use as a word back through the test that made the name one: `y = n * n * n; if y >= 0 && y < 10 { t[y] }` is then refused
// (TestATestNarrowsHowAValueIsHeld).
var PlantTaintThroughATest bool
