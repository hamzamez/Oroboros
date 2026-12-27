package ir

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// LEGALITY PER INSTANCE, REPRESENTATION PER SHAPE (factor-research.md). The evaluator stages an entry with every call of a
// definition inlined, as a block between two marks, and legality is decided on it whole (Legal): every operation under its own
// instance's facts, the claims, termination. What the representation passes then choose is a function of a statement and the facts
// of what it reads, and each is sound under facts that contain the true ones (§2), so a definition's body passed once, under the
// hull of its calls' facts, computes at each call what its inlined instance computed after the passes. The evaluator then stages
// the entry again with each such definition kept as a function at that hull (KeepDefinition), its calls calls of it.
//
// A block's first mark carries its call's arguments for this (BlockCall), and its Type their kinds, one letter an argument: 'i' an
// integer, 't' a table of integers. A mark of a block whose call is not of these carries none. The marks' arguments are dropped
// (StripBlockArgs) before anything that prints reads them.

// ArgFact is what the decision knows of one argument of a block's call: an integer's interval, or a table's elements'.
type ArgFact struct {
	Table  bool
	Lo, Hi *big.Int // nil where unbounded or unknown
	Bottom bool     // the call is in code the decision proved dead
}

// BlockCall is one call of a definition, as the decision left it: the definition, its arguments' kinds and facts, its results'
// (none where its block's value is not of integers and truth values, or the block does not end), and the definition whose body
// it is in ("" for the entry's own).
type BlockCall struct {
	// Kinds are its arguments' shapes as the evaluator staged them, Sorts their sorts by f's types: 'i' an integer, 'b' a truth value,
	// 't' a table of integers
	Def, Kinds, Sorts, In, ResKinds string
	Args, Res                       []ArgFact
	// Node is the call's application in the program's text, whose every instance is this call or another of the same node
	Node int
	// ChosenBy says its value is a truth value something reads: 𝔹 = 1 + 1 is a sum, and its only use is to be chosen by, here or
	// wherever it is yielded to, a case of a case, which fuses inlined (the outliner's chosenAfter, treeshape-2026-12-03) and a
	// call would materialize; one nothing reads (`win/print`'s, ignored) is no case
	ChosenBy bool
}

// BlockCalls are the calls of definitions f's marks carry, with their arguments' facts, in f's order.
func BlockCalls(tg *emit.Target, f *Func) []BlockCall {
	fs := f.facts
	if len(fs) != f.NV() {
		fs = analyse(tg, f)
	}
	// what something but a mark reads: a statement's operands, a π's sources, a region's yield and condition
	read := map[V]bool{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			read[pi.Of] = true
			if pi.Other >= 0 {
				read[pi.Other] = true
			}
		}
		for _, v := range r.Args {
			read[v] = true
		}
		if r.T == TBranch {
			read[r.Cond] = true
		}
		for i := range r.Stmts {
			if s := &r.Stmts[i]; !IsBlockMark(s) {
				for _, v := range s.Args {
					read[v] = true
				}
			}
		}
	})
	facts := func(vs []V, kinds string) ([]ArgFact, string, bool) {
		var out []ArgFact
		sorts := ""
		for j, a := range vs {
			if int(a) >= len(fs) || j >= len(kinds) || int(a) >= len(f.Types) {
				return nil, "", false
			}
			x := fs[a]
			af := ArgFact{Table: kinds[j] == 't'}
			switch ty := f.Types[a]; {
			case af.Table && isInt(ElemOf(tg, unbuffer(ty))):
				sorts += "t"
			case !af.Table && isInt(ty):
				sorts += "i"
			case !af.Table && ty == "bool":
				sorts += "b"
			default:
				return nil, "", false
			}
			v := x.v
			if af.Table {
				v = ivTop
				if x.hasEl {
					v = x.el
				}
			}
			if v.bot {
				af.Bottom = true
			} else {
				if !v.nlo {
					af.Lo = v.lo.big()
				}
				if !v.phi {
					af.Hi = v.hi.big()
				}
			}
			out = append(out, af)
		}
		return out, sorts, true
	}
	type open struct {
		def string
		at  int // its index in out
	}
	var out []BlockCall
	var walk func(r *Region, in []open)
	walk = func(r *Region, in []open) {
		if r == nil {
			return
		}
		stack := append([]open(nil), in...)
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if IsBlockMark(s) {
				if s.Name == BlockPrefix {
					if len(stack) > len(in) {
						top := stack[len(stack)-1]
						if s.Type != "" {
							if res, sorts, ok := facts(s.Args, s.Type); ok {
								out[top.at].Res, out[top.at].ResKinds = res, sorts
							}
							if s.Type == "v" && len(s.Args) == 1 && int(s.Args[0]) < len(f.Types) && f.Types[s.Args[0]] == "bool" {
								out[top.at].ChosenBy = read[s.Args[0]]
							}
						}
						stack = stack[:len(stack)-1]
					}
					continue
				}
				def := strings.TrimPrefix(s.Name, BlockPrefix)
				c := BlockCall{Def: def, Kinds: s.Type, Node: s.Node}
				if len(stack) > 0 {
					c.In = stack[len(stack)-1].def
				}
				if args, sorts, ok := facts(s.Args, s.Type); ok {
					c.Args, c.Sorts = args, sorts
				} else {
					c.Kinds = ""
				}
				out = append(out, c)
				stack = append(stack, open{def, len(out) - 1})
				continue
			}
			for _, sub := range s.Sub {
				walk(sub, stack)
			}
		}
		walk(r.Then, stack)
		walk(r.Else, stack)
	}
	walk(f.Body, nil)
	return out
}

// CallFacts decides f, a copy of an entry as staged whose marks carry their calls' arguments, for BlockCalls and OpNodes to read:
// the entry itself is decided without them, as it is compiled, since an argument a mark reads is a use every pass would see.
func CallFacts(tg *emit.Target, f *Func, checked bool) error {
	if _, err := SelectNumbers(tg, f); err != nil {
		return err
	}
	f.remember()
	Decide(tg, f, checked)
	return nil
}

// StripBlockArgsIn is StripBlockArgs on a region and those inside it.
func StripBlockArgsIn(r *Region) {
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; IsBlockMark(s) {
				s.Args, s.Type = nil, ""
			}
		}
	})
}

// CloneRegion is a deep copy of r.
func CloneRegion(r *Region) *Region { return cloneRegion(r) }

// KeepDefinition takes a definition staged as a function at the hull of its calls through the decision and the representations,
// and makes it a program function its callers call (ADR 0113's kept function, factor-research §3). It answers what its
// representations' terms add to its legality, counted once; an error is P4's: the definition stays inlined.
func KeepDefinition(tg *emit.Target, f *Func, sig *core.Sig, all []*core.Sig, small int, note func(Note)) (*Func, Legality, error) {
	// ONE CLASS (factor-research §2): a value the hull's facts put above the words, which no call's did, would be held wider than
	// any call holds it; the definition is inlined, decided before its representations are paid for. The rung running over it is
	// no such choice: a term naming the rung (a dead arm's `decimal`) does in the program decided inlined too.
	name := f.Name
	f, first, leg, err := CompleteGuarded(tg, f, sig, all, false, note, func(first *Legality) error {
		if first.Exact && !PlantShapeOneClassOff {
			return fmt.Errorf("%s: holds an operation in ℤ at the hull of its calls", name)
		}
		return nil
	})
	if err != nil {
		return nil, Legality{}, err
	}
	// WHAT ITS PASSES LEAVE UNPROVEN IS P4's: a term ι chose under the hull was decided nowhere else, and an operation the program
	// folded at a call, its operands known there, is one here; the definition is inlined (factor-research §2)
	if err := leg.Refusal(f.Name, tg); err != nil {
		return nil, Legality{}, err
	}
	if err := leg.SizeRefusal(f.Name, tg); err != nil {
		return nil, Legality{}, err
	}
	if err := CheckBornIn(tg, f); err != nil {
		return nil, Legality{}, err
	}
	SelectShifts(tg, f)
	if small > 0 {
		if err := Final(tg, f); err != nil {
			return nil, Legality{}, err
		}
	}
	calleeMu.Lock()
	regOf(tg).callees[calleeKey{f.Name, false}] = f
	calleeMu.Unlock()
	registerProgramFunc(tg, f)
	return f, leg.Added(first), nil
}

// ForgetDefinition removes a kept definition, of a compile that falls back to inlining it.
func ForgetDefinition(tg *emit.Target, name string) {
	calleeMu.Lock()
	delete(regOf(tg).callees, calleeKey{name, false})
	calleeMu.Unlock()
	tg.DeletePrim(name)
	reg := regOf(tg)
	var keep []*Func
	for _, g := range reg.blocked {
		if g.Name != name {
			keep = append(keep, g)
		}
	}
	reg.blocked = keep
}

// PlantShapeOneClassOff keeps a definition whose hull holds a value above the words: a call whose own facts held it in the word is
// then computed in arbitrary precision (factor-research §2).
var PlantShapeOneClassOff bool

// countedOp says s is an operation the decision counts, as Decide reads one.
func countedOp(s *Stmt) bool {
	return len(s.Res) == 1 && s.Name == "" && (s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == OPow || s.Op == ONeg ||
		s.Op == ODiv || s.Op.IsBit())
}

// OpNodes reads, of f decided, the applications of the program's text its operations are instances of: in those whose instance
// was proven inside the signed word, out those whose instance was not (held in the double word, the unsigned word, or past both).
func OpNodes(tg *emit.Target, f *Func, in, out map[int]bool) {
	fs := f.facts
	if len(fs) != f.NV() {
		fs = analyse(tg, f)
	}
	wLo, wHi := ei(tg.Word.Lo), ei(tg.Word.Hi)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if !countedOp(s) || s.Node == 0 {
				continue
			}
			if v := fs[s.Res[0]].v; s.Mode == MExact && (v.bot || v.within(wLo, wHi)) {
				in[s.Node] = true
			} else {
				out[s.Node] = true
			}
		}
	})
}

// WHAT THE PROVER SAID OF AN OPERATION IS SAID AGAIN (arms-2026-12-26). An operation that only the prover puts in a word was asked of it in the program inlined and again in the program staged
// again, 4.5 seconds each in a program over files. It says a word and not the hull of what the instances were proven to be: an instance that was a constant is no operation of the program, so no
// hull has it, and it is known of one only that it is in the signed word, and whether it is below 0 (Below).

// Said is, by application, what the prover was asked of its instances.
type Said map[int]said

type said struct {
	asked bool // of one instance
	wide  bool // one instance is not in the signed word
	past  bool // or not below 2^64
	below bool // or may be below 0
}

// Read adds what the prover was asked of the operations of f, decided.
func (a Said) Read(tg *emit.Target, f *Func) {
	var fs []fact
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if !countedOp(s) || s.Node == 0 {
				continue
			}
			if fs == nil {
				if fs = f.facts; len(fs) != f.NV() {
					fs = analyse(tg, f)
				}
			}
			x, v := a[s.Node], fs[s.Res[0]].v
			x.asked = x.asked || s.Lemma
			x.wide = x.wide || !v.bot && !v.within(ei(tg.Word.Lo), ei(tg.Word.Hi))
			x.past = x.past || !v.bot && (v.phi || u64Max.lt(v.hi))
			x.below = x.below || !v.bot && (v.nlo || v.lo.sign() < 0)
			a[s.Node] = x
		}
	})
}

// Below says an instance of application n was a constant below 0.
func (a Said) Below(n int) {
	if PlantBelowUnsaid {
		return
	}
	x := a[n]
	x.below = true
	a[n] = x
}

// PlantBelowUnsaid forgets that an instance was a constant below 0 (TestAnInstanceBelowZeroIsInNoUnsignedWord).
var PlantBelowUnsaid bool

// SayAgain says of each operation of f, staged again, the word that every instance of its application was proven to be in, where the prover was asked: the signed one, or the unsigned. Of one of
// folded nothing: an instance of it was a constant no word holds. It is how many.
func SayAgain(tg *emit.Target, f *Func, a Said, folded map[int]bool) (n int) {
	if PlantAskedAgain {
		return 0
	}
	signed := rangeText(iv{lo: ei(tg.Word.Lo), hi: ei(tg.Word.Hi)})
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if !countedOp(s) || s.Node == 0 || s.Lemma || s.Mode == MTrap || !a[s.Node].asked {
				continue
			}
			switch {
			case folded[s.Node]:
				continue
			case !a[s.Node].wide && a[s.Node].below:
				s.Lemma, s.Type = true, signed
			case !a[s.Node].wide:
				s.Lemma, s.Type = true, rangeText(iv{hi: ei(tg.Word.Hi)})
			case tg.Word.Unsigned && !a[s.Node].past && !a[s.Node].below:
				s.Lemma, s.Type = true, rangeText(iv{hi: u64Max})
			default:
				continue
			}
			n++
		}
	})
	return n
}

// PlantAskedAgain asks the prover again of the program staged again, a measure's: the answers are the same (TestAFitIsAskedOnce).
var PlantAskedAgain bool

// HoldNodes marks proven each operation of f that is an instance of an application of proven: the program staged again computes
// what it computed inlined (factor-research §2), where every instance of it was proven inside the signed word.
func HoldNodes(f *Func, proven map[int]bool) {
	if PlantFactoredOpsUnheld {
		return
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; countedOp(s) && proven[s.Node] {
				s.Held = true
			}
		}
	})
}

// PlantFactoredOpsUnheld decides every operation of the program staged again anew: one an instance of which was proven only through
// a relation the hull forgets is then not proven, and the program falls back to inlining.
var PlantFactoredOpsUnheld bool

// UnprovenOps says f's counted operations its facts leave outside the word: for a trace.
func UnprovenOps(tg *emit.Target, f *Func) []string {
	fs := f.facts
	if len(fs) != f.NV() {
		fs = analyse(tg, f)
	}
	wLo, wHi := ei(tg.Word.Lo), ei(tg.Word.Hi)
	var out []string
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if countedOp(s) && !s.Held && !fs[s.Res[0]].v.within(wLo, wHi) {
				out = append(out, fmt.Sprintf("%v node %d fromTerm %v mode %v realized %v src %v of %v", s.Op, s.Node, s.FromTerm, s.Mode, s.Realized, s.Src, s.Of))
			}
		}
	})
	return out
}

// Copy is a copy of f that shares nothing with it: Clone's, and the maps a pass writes in place (exactDemand, marks, same, …), so a
// pass run on the copy leaves f as it was.
func (f *Func) Copy() *Func {
	g := f.Clone()
	g.facts = append([]fact(nil), f.facts...)
	g.exactDemand = copyMap(f.exactDemand)
	g.keyStride, g.rows = copyMap(f.keyStride), copyMap(f.rows)
	g.exactResults = copyMap(f.exactResults)
	g.same = copyMap(f.same)
	g.predictedE = copyMap(f.predictedE)
	g.origin = append([]V(nil), f.origin...)
	g.ResultTok = append([]V(nil), f.ResultTok...)
	if f.marks != nil {
		g.marks = map[*core.Term][]V{}
		for k, v := range f.marks {
			g.marks[k] = append([]V(nil), v...)
		}
	}
	if f.elemMarks != nil {
		g.elemMarks = map[*core.Term][]V{}
		for k, v := range f.elemMarks {
			g.elemMarks[k] = append([]V(nil), v...)
		}
	}
	return g
}
