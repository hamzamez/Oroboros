package ir

import (
	"encoding/binary"
	"fmt"
	"hash/maphash"
	"math/big"
	"sync"

	"oroboros/core"
	"oroboros/emit"
)

// AN ANALYSIS IS A FUNCTION OF ITS FUNCTION (docs/rendercost-research.md,
// proposal C; analysismemo-2026-11-28).
//
// The interval analysis of f on target T, with the planted faults π on, is
// A(T, f, π) = (the facts by value, the loops' trip bounds and halting): it reads
// f's parameters, types and body and T's declarations, and nothing else of f
// (not its cached facts). The passes after the decision each analyse afresh, and
// one render build made 22 analyses, 4 of them of a function already analysed,
// identical, 9.2 s of the build's 31: a pass that changed nothing was followed by
// an analysis of the same function. So A is tabulated: keyed on its argument,
// the answer recorded, a repeated argument answered from the record.
//
// THE KEY. f by a structural hash with no depth limit: every field of every
// region, π-parameter and statement, a literal by its printed form, a
// statement's source by its head, the one part of it a pass reads (langOp, the
// decision's report); TestTheAnalysisKeyHashesEveryField counts the structs'
// fields, so a field added later is hashed or the test fails. T by its version
// (emit.Target.Version), a number no other target of the process and no other
// state of this one has: every write of a declaration takes a fresh one. The
// first committed key held T's address and its number of declarations, and both
// premises were false (analysismemofix-2026-11-28): an address is reused after a
// collection, and Keep overwrites and replaces declarations at the same count,
// so a callee's bound was answered from before its replacement
// (TestACalleesPostconditionReplacedIsSeen). BigRepr, the one field a build sets
// after the load, by its value. π by its canonical name. 128 bits, maphash under
// two independent seeds.
//
// THE ANSWER is the facts by value number, the trip bounds and the halting by
// each loop's position in a preorder walk: a pass may rebuild a region with the
// same content, so a loop is found again by its position, not its pointer. The
// table keeps the last few answers, since an answer is the size of the function.

// PlantAnalysisMemoOff analyses every function afresh.
var PlantAnalysisMemoOff bool

// PlantAnalysisMemoChecked analyses afresh at a hit too and counts an answer that
// differs (TestTheAnalysisMemoChangesNoFact).
var PlantAnalysisMemoChecked bool

// PlantAnalysisKeyNoBody keys a function by its name, parameters and results
// alone, neither its types nor its body: a pass that rewrites the function is
// then answered with the analysis before it (TestTheAnalysisMemoChangesNoFact).
// Two finer plants were tried and change no answer on the corpus, so neither is a
// witness: the statements' modes (the decision's exact and checked enter no
// fact; the fusion's wrap modes are another pass's), and the body alone (a pass
// that rewrites the body adds values, so the types already differ).
var PlantAnalysisKeyNoBody bool

// PlantAnalysisKeyOneVersion keys every state of every target alike: a callee's
// postcondition replaced is then not seen (TestACalleesPostconditionReplacedIsSeen).
var PlantAnalysisKeyOneVersion bool

// AnalysisVersionLog, set by a test, is called with every analysis's target
// (cmd/build's TestAVersionIsOneValueOfItsTargetWhichIsFreed).
var AnalysisVersionLog func(tg *emit.Target)

// analysisMemoOn turns the memo on. It is off in the compiler until a check from
// scratch has passed with the version in its key (analysismemofix-2026-11-28);
// its witnesses turn it on.
var analysisMemoOn bool

const analysisMemoKeep = 6

// analysisMemoMinValues is the size below which a function is analysed with no
// memo: a hit saves P(hit)·T(analysis) and a key costs a hash linear in the
// function, while the analysis grows faster than the function through its loop
// nests. Measured with the digest still in the key: dot on Go 162 ms without the
// memo and 275 with it; at 2000 freq lost its gain (6.4 s → 5.3 with the memo at
// 500, 6.3 at 2000).
const analysisMemoMinValues = 500

type analysisAnswer struct {
	key   [2]uint64
	fs    []fact
	trips map[int]*big.Int
	halts map[int]bool
}

var (
	analysisMu       sync.Mutex
	analysisAnswers  []analysisAnswer // the most recent last
	analysisSeeds    = [2]maphash.Seed{maphash.MakeSeed(), maphash.MakeSeed()}
	analysisHits     int
	analysisMismatch int
)

// loopsOf is f's loop statements in a preorder walk.
func loopsOf(f *Func) []*Stmt {
	var out []*Stmt
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == OLoop {
				out = append(out, &r.Stmts[i])
			}
		}
	})
	return out
}

type irHash struct {
	h   maphash.Hash
	buf [8]byte
}

func (x *irHash) u(v uint64) {
	binary.LittleEndian.PutUint64(x.buf[:], v)
	x.h.Write(x.buf[:])
}
func (x *irHash) s(v string) { x.h.WriteString(v); x.h.WriteByte(0) }
func (x *irHash) b(v bool) {
	if v {
		x.h.WriteByte(1)
	} else {
		x.h.WriteByte(0)
	}
}
func (x *irHash) vs(vs []V) {
	x.u(uint64(len(vs)))
	for _, v := range vs {
		x.u(uint64(v))
	}
}
func (x *irHash) term(t *core.Term) {
	if t == nil {
		x.s("∅")
		return
	}
	x.s(t.String())
}

// head is a source term's operation, the part of it a pass reads.
func (x *irHash) head(t *core.Term) {
	switch {
	case t == nil:
		x.s("∅")
	case t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName:
		x.s(t.Kids[0].Name)
	default:
		x.u(uint64(t.Kind))
	}
}

func (x *irHash) region(r *Region) {
	if r == nil {
		x.s("nil")
		return
	}
	x.vs(r.Params)
	x.u(uint64(len(r.Pis)))
	for _, p := range r.Pis {
		x.u(uint64(p.V))
		x.u(uint64(p.Of))
		x.u(uint64(p.Other))
		x.s(p.Rel)
		x.b(p.Len)
	}
	x.u(uint64(len(r.Stmts)))
	for i := range r.Stmts {
		x.stmt(&r.Stmts[i])
	}
	x.u(uint64(r.T))
	x.vs(r.Args)
	x.u(uint64(r.Cond))
	x.region(r.Then)
	x.region(r.Else)
}

func (x *irHash) stmt(s *Stmt) {
	x.u(uint64(s.Op))
	x.u(uint64(s.Mode))
	x.s(s.Name)
	x.term(s.Lit)
	x.s(s.Type)
	x.vs(s.Args)
	x.vs(s.Res)
	x.u(uint64(len(s.Sub)))
	for _, sub := range s.Sub {
		x.region(sub)
	}
	x.b(s.Scoped)
	x.s(s.Via)
	x.b(s.Realized)
	x.b(s.FromTerm)
	x.b(s.Held)
	x.b(s.Lemma)
	x.b(s.Digit)
	x.vs(s.Store)
	x.u(uint64(s.RawW))
	x.head(s.Src)
	x.head(s.Of)
	x.b(s.Claim != nil) // a claim's formula, which the decision reads
	if c := s.Claim; c != nil {
		x.s(c.P.Show(func(i int) string { return fmt.Sprint(i) }))
		x.s(c.Of)
		x.s(c.What)
		x.b(c.Assumed)
		x.b(c.Asked)
		x.s(c.Say)
		x.s(c.False)
		x.s(c.SayPart)
		x.s(c.FalsePart)
		for _, s := range c.Parts {
			x.s(s)
		}
	}
}

// analysisKey is A's argument hashed.
func analysisKey(tg *emit.Target, f *Func) [2]uint64 {
	var k [2]uint64
	plants := core.ActivePlants()
	for i, seed := range analysisSeeds {
		var x irHash
		x.h.SetSeed(seed)
		x.s(tg.Name)
		if !PlantAnalysisKeyOneVersion {
			x.u(uint64(tg.Version()))
		}
		x.s(tg.BigRepr)
		x.s(plants)
		x.s(f.Name)
		x.vs(f.Params)
		x.u(uint64(len(f.Results)))
		for _, r := range f.Results {
			x.s(r)
		}
		if !PlantAnalysisKeyNoBody {
			x.u(uint64(len(f.Types)))
			for _, t := range f.Types {
				x.s(t)
			}
			x.region(f.Body)
		}
		k[i] = x.h.Sum64()
	}
	return k
}

// runAnalysis is f's interval analysis, from the table where its argument is
// recorded: the analysis as newIntervals prepares it, its facts, trips and
// halting as region(f.Body) leaves them.
func runAnalysis(tg *emit.Target, f *Func) *intervals {
	a := newIntervals(tg, f)
	if AnalysisVersionLog != nil {
		AnalysisVersionLog(tg)
	}
	if !analysisMemoOn || PlantAnalysisMemoOff || f.NV() < analysisMemoMinValues || !tg.Sealed() {
		a.region(f.Body) // the memo off, a small function, or a target built by hand
		return a
	}
	k := analysisKey(tg, f)
	analysisMu.Lock()
	var hit *analysisAnswer
	for i := range analysisAnswers {
		if analysisAnswers[i].key == k {
			hit = &analysisAnswers[i]
		}
	}
	analysisMu.Unlock()
	loops := loopsOf(f)
	if hit != nil {
		analysisMu.Lock()
		analysisHits++
		analysisMu.Unlock()
		if PlantAnalysisMemoChecked {
			a.region(f.Body)
			if !sameAnswer(a, loops, hit) {
				analysisMu.Lock()
				analysisMismatch++
				analysisMu.Unlock()
			}
			return a
		}
		copy(a.fs, hit.fs)
		for i, s := range loops {
			if n, ok := hit.trips[i]; ok {
				a.trips[s] = n
			}
			if h, ok := hit.halts[i]; ok {
				a.halts[s] = h
			}
		}
		return a
	}
	a.region(f.Body)
	ans := analysisAnswer{key: k, fs: append([]fact(nil), a.fs...), trips: map[int]*big.Int{}, halts: map[int]bool{}}
	for i, s := range loops {
		if n, ok := a.trips[s]; ok {
			ans.trips[i] = n
		}
		if h, ok := a.halts[s]; ok {
			ans.halts[i] = h
		}
	}
	analysisMu.Lock()
	analysisAnswers = append(analysisAnswers, ans)
	if len(analysisAnswers) > analysisMemoKeep {
		analysisAnswers = analysisAnswers[len(analysisAnswers)-analysisMemoKeep:]
	}
	analysisMu.Unlock()
	return a
}

// sameAnswer is whether an analysis computed afresh answers as the record does.
func sameAnswer(a *intervals, loops []*Stmt, rec *analysisAnswer) bool {
	if len(a.fs) != len(rec.fs) {
		return false
	}
	for i := range a.fs {
		if a.fs[i] != rec.fs[i] {
			return false
		}
	}
	for i, s := range loops {
		n, ok := a.trips[s]
		m, mok := rec.trips[i]
		if ok != mok || (ok && n.Cmp(m) != 0) {
			return false
		}
		h, hok := a.halts[s]
		g, gok := rec.halts[i]
		if hok != gok || h != g {
			return false
		}
	}
	return true
}

// AnalysisMemoStats are the table's hits and checked mismatches since its reset.
func AnalysisMemoStats() (hits, mismatches int) {
	analysisMu.Lock()
	defer analysisMu.Unlock()
	return analysisHits, analysisMismatch
}

// ResetAnalysisMemo empties the table and its counts.
func ResetAnalysisMemo() {
	analysisMu.Lock()
	defer analysisMu.Unlock()
	analysisAnswers = nil
	analysisHits, analysisMismatch = 0, 0
}
