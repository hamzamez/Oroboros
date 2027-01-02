package ir

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"math/big"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir/known"
	"github.com/hamzamez/oroboros/presburger"
)

// A CLAIM IS DECIDED ON THE IR (spec/eval.md §5, ADR 0204). Γ at a statement is what the function says on the way to it: each
// region's condition, the claims stated before, a loop's invariants, and the definitions of the values read. ¬φ joins it, the
// quantifiers are taken by polarity, reads are related by McCarthy's and Ackermann's axioms, and the Omega test decides.
//
// EVERY FACT HAS A HOME, the region where it holds, and is used at a point only where that region is one of the point's: what an
// arm says of its own values is said inside that arm's disjunct.

type prover struct {
	before    bool // a chain's arms are counted a choice deeper each, for a claim is asked of a long chain's ends after it is asked at the join
	cut       bool // an exit was left unasked, too deep
	sidesLost int  // how often in a row the whole sides of a function's laws proved nothing
	ofGoal    bool // the formula being made is of the claim asked
	tg        *emit.Target
	f         *Func
	def       map[V]*Stmt
	pos       map[V]int     // the statement's place in its region
	home      map[V]*Region // the region a value is of
	pi        map[V]Pi
	up        map[*Region]rgn // a region's place in the text, and
	// now is the point objects are read at (stateat.go), "" where there is none; timeless where a spec reads them
	now       string
	timeless  bool
	linSeen   map[readingOf]presburger.Lin // what a value was read as, within one reading (lin)
	three     int8                         // lawOfThree, once asked
	points    map[string]step
	pointName map[step]string
	makes     map[placeIn][]stateIn    // the states of each place a region makes, in order, and
	born      map[V]State              // what the place of each object was at when it was made (stateat.go)
	renamed   bool                     // whether they were named for this prover
	place     map[*Region]*known.Place // as what is known holds there
	param     map[V]*Stmt              // a loop's parameter ↦ its loop
	nth       map[V]int                // which of its loop's parameters, or results
	lenTo     map[V]V                  // a table ↦ one of the same length
	facts     map[*Region][]fct
	vars      map[string]*pvar
	fresh     int
	textNos   map[string]int64  // the number of each text the program writes out, and
	madeUp    map[string]string // a text for a number that is none of theirs, where a refusal says one (textno.go)
	// what one decision collects
	sch   []*schema
	boxed map[string]*schema // by its proxy
	// apartOf is the schema of a sentence, by its text: two known alike are one
	apartOf map[string]*schema
	// witnessOf is the element an ∃ is of, by its text and what its variables stand for
	witnessOf map[string]string
	// answers are the regions a call that answers a truth value is made in, by the proposition its answer is
	answers map[string][]*Region
	choices map[string]*Stmt // a truth value's choice, by its name in a formula
	reads   map[string]*read
	// rests is the values the claims sought rest on, and restLoops the loops they are variables of; nil where every variable is sought (narrow.go)
	rests        map[V]bool
	restLoops    map[*Stmt]bool
	sure         map[string]bool // what an earlier search kept, by what it says (keep)
	order        []string
	at           map[string]int // a read's place in order
	Open         []string       // the claims not proven
	Stats        ProveStats
	gen, joinsOf int
	final        bool      // the last attempt
	parting      bool      // and the one a program is refused by (neverCome)
	made         *[]madeAt // the values a rule's body makes that are named at an index (content.go, madeBy)
	quick        bool      // the quick decision alone
	joins        map[string]*join_
	by           map[*cand]bool // the candidates the decision in hand assumes
	tabs         map[V][]*cand
	skolems      []string
	divs         []division
	bitTerms     map[string]bitTerm // a & b, a | b and a ⊕ b, by the name of their variable (digits)
	cells        map[V]int          // how many calls are given a host's cell
	tables       map[V]V
	rules        []V                              // the rules' tables, in program order
	syms1        map[*presburger.Formula][]string // each formula's free symbols, and
	names1       map[*presburger.Formula][]string // its propositions
	specs        map[string]*specUse              // the specs' applications met, by their value's variable
	specEq       map[string]*presburger.Formula
	laws         map[string]*specUse // the applications met of a host's functions that promise something of their value
	lawSaid      map[string]*presburger.Formula
	specDepth    int
	monos        map[string][]string       // each product of variables, its factors in order
	polys        map[string]presburger.Lin // each product of sums, its monomials
	tabText      map[V]string              // each one's term
	constantAt   map[string]V              // the one that stands for each table of constants
	alike        map[V][]V                 // the other calls of the pure function a table is the answer of (twinsOf)
	syms         map[string]sym            // a pure function at arguments
	ranks        map[string]*rankInfo      // a comparator's rank, licensed or not (rank.go)
	symOrder     []string
	elemsOf      map[string]V   // a membership of a table's elements to the table (members)
	quots        []string       // the quotients by an unknown (galois)
	inside       map[*Stmt]bool // the joins being made
	ctx          *presburger.Context
	same_        map[V]string
	texts        map[string]int
	claimAt      map[*Stmt]step
	inv          map[*Stmt][]*cand
	feet         map[footKey]*foot // what each loop writes of its buffers (footprint.go)
	Trace        func(string)
	// lastHyps are the hypotheses of the last attempt decide made, the negated goal first, for a refusal's `known:` (known.go)
	lastHyps   []*presburger.Formula
	searching  bool  // the invariants' search, whose candidates are not yet facts
	runs       *runs // of the claims, where one left open refuses the program (runfalse.go)
	openClaims []*Stmt
	unstored   bool         // no answer stored is read (within)
	owns       map[string]V // whose a name is, of two values that have it: a loop's variable at this round and at the next (knownAt)
	left       *int         // how many attempts at a question it may still make, nil where as many as it needs (explainLeast)
	asked      bool         // its claims are questions, which may be left unanswered (fit.go)
	shownVars  map[string]string
	saidVars   map[string]bool // the variables of the facts the last `known:` line said (known.go)
	binders    map[V]string
	piOf       map[V]V
}

// ProveStats counts a function's claims by what decided them.
type ProveStats struct {
	Claims, Near, Far, Arrays, Invariant, Open int
	of                                         *prover             // what left a claim open, its invariants found: one more question of the function is asked of it (isFalse)
	no                                         map[*Claim]ranFalse // the claims a run is false at (runfalse.go)
	runs                                       *runs               // that say so
	Tries                                      int                 // the attempts at a question, a proof's work whatever the machine (explainLeast)
}

// rgn is a region's place: in its parent, at a statement, or below its terminator; on a condition; a loop's body.
type rgn struct {
	in    *Region
	at    int
	s     *Stmt
	cond  V
	sense int8 // 1 where cond holds, −1 where it does not, 0 no condition
}

// fct is a formula, from the statement at on.
type fct struct {
	f    *presburger.Formula
	at   int
	hard bool // a disjunction
	p    *stated
	cond bool // the condition of the region it is the fact of
	said bool // a promise, a call's `ensure`: what an obligation says is proven of what is known already, and is nothing new
}

// stated is a formula over a statement's operands, not yet taken.
type stated struct {
	p    *Prop
	args []V
	no   bool
	at   known.Point // where a law is stated (rank.go)
	// state is the epoch its objects are read at
	state string
}

// pvar is a variable of the arithmetic: where it is of, and what is known of it.
type pvar struct {
	calls []V // the calls that give it, where it is a symbol of the logic: what each gives is known where it was made
	home  *Region
	of    []string // what it is computed of
	sides []*presburger.Formula
	late  []*presburger.Formula // and what is taken at a claim's last attempt alone (chosenAt)
	twins []pvar                // what is known of the other calls of the function it is an answer of, each at its home (twinsOf)
	free  bool                  // a name the question gives to any value, of nothing the program makes
	s     *Stmt                 // the conditional or the loop it is a result of
	ss    []*Stmt               // those it is a result of, computed alike
	v     V
	// lo and hi are a product's ends, by its factors' (envelope); nil for any other. box is what they rest on: the bounds of the values the factors are of, each a literal of the question where its value is
	lo, hi *big.Int
	box    []*presburger.Formula
	root   *presburger.Lin    // whose square it is, where it is one
	of2    *[2]presburger.Lin // the two whose product it is
}

type schema struct {
	proxy string
	mark  string // it, as a question has seen it
	x     string
	dom   *Prop
	body  *Prop
	neg   bool // the body is negated: ¬∃
	goal  bool // it is of the claim asked, negated, and no hypothesis
	args  []V
	env   map[string]presburger.Lin
	done  map[string]bool
	state string
}

type read struct {
	name string
	t    V
	i    presburger.Lin
	done bool
}

func newProver(tg *emit.Target, f *Func) *prover {
	x := &prover{tg: tg, f: f, def: map[V]*Stmt{}, pos: map[V]int{}, home: map[V]*Region{}, pi: map[V]Pi{}, up: map[*Region]rgn{}, place: map[*Region]*known.Place{f.Body: known.Body()},
		param: map[V]*Stmt{}, nth: map[V]int{}, lenTo: map[V]V{}, facts: map[*Region][]fct{}, vars: map[string]*pvar{},
		reads: map[string]*read{}, at: map[string]int{}, inv: map[*Stmt][]*cand{}, claimAt: map[*Stmt]step{}, same_: map[V]string{}, texts: map[string]int{}, ctx: presburger.NewContext(), inside: map[*Stmt]bool{}, syms: map[string]sym{}, ranks: map[string]*rankInfo{}, tables: map[V]V{}, tabText: map[V]string{}, constantAt: map[string]V{}, alike: map[V][]V{}}
	for _, p := range f.Params {
		x.home[p] = f.Body
	}
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, p := range r.Pis {
			x.pi[p.V] = p
			x.home[p.V] = r
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for k, v := range s.Res {
				x.pos[v], x.home[v], x.nth[v] = i, r, k
				if s.isTerm() {
					x.def[v] = s
				}
				if s.Op == OTabulate || !PlantLiteralTwice && (s.Op == OArray || s.Op == OGlobal) || x.pureTable(s) {
					x.rules = append(x.rules, v)
				}
			}
			for j, q := range s.Sub {
				g := rgn{in: r, at: i, s: s}
				if s.Op == OIf {
					g.cond, g.sense = s.Args[0], int8(1-2*j)
				}
				for k, p := range q.Params {
					x.home[p] = q
					if s.Op == OLoop {
						x.param[p], x.nth[p] = s, k
					}
				}
				x.up[q] = g
				x.place[q] = x.place[r].Part(x.came(s, q))
				walk(q)
			}
		}
		if r.T == TBranch {
			x.up[r.Then] = rgn{in: r, at: len(r.Stmts), cond: r.Cond, sense: 1}
			x.up[r.Else] = rgn{in: r, at: len(r.Stmts), cond: r.Cond, sense: -1}
			of := r // the arm's or the body's own region, and the statement it is of
			for x.up[of].s == nil && x.up[of].in != nil {
				of = x.up[of].in
			}
			for _, arm := range []*Region{r.Then, r.Else} {
				x.place[arm] = x.place[r].Arm(x.came(x.up[of].s, arm))
			}
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(f.Body)
	x.lengths()
	f.Walk(func(r *Region) { x.say(r) })
	return x
}

func isTable(t string) bool {
	return strings.HasPrefix(t, "array") || strings.HasPrefix(t, "buffer") || strings.HasPrefix(t, "segment")
}

// isSized is whether a set's values have a length: a table's, and a map's count.
func isSized(t string) bool { return isTable(t) || strings.HasPrefix(t, "map") }

// rep is the value v is another name for.
func (x *prover) rep(v V) V {
	for {
		if p, ok := x.pi[v]; ok {
			v = p.Of
			continue
		}
		if s := x.def[v]; s != nil && (s.Op == OThe && (s.Name != AfterName || PlantOneVersion) || s.Op == OFreeze) {
			v = s.Args[0]
			continue
		}
		if s := x.def[v]; s != nil && (s.Op == OTabulate || !PlantLiteralTwice && (s.Op == OArray || s.Op == OGlobal) || x.pureTable(s)) { // one rule's table, made twice, is one table; and one of constants (litspec-2026-12-19)
			if w, ok := x.tables[v]; ok {
				if w != v && !PlantTwinNamedOnce { // that one may have been found another's since: a name is its class's root
					v = w
					continue
				}
				return w
			}
			x.tables[v] = v
			if text := x.tableText(v); text != "" {
				if x.ofConstants(v) { // it has no place, so one stands for all of them whoever asks: the least deep, what is made in a rule's body being the rule's
					x.tables[v] = x.constantTable(text)
					return x.tables[v]
				}
				if x.pureTable(s) && !PlantAnswerNamedApart {
					x.tables[v] = x.spelled(v)
					return x.tables[v]
				}
				before := x.waysTo(v)
				for _, w := range x.rules {
					if w == v {
						break
					}
					if x.isBefore(before, w) && x.tableText(w) == text {
						x.tables[v] = w
						break
					}
				}
			}
			return x.tables[v]
		}
		return v
	}
}

// constantTable is the table that stands for every table of these constants: of the least deep the first.
func (x *prover) constantTable(text string) V {
	if v, ok := x.constantAt[text]; ok {
		return v
	}
	best, least := V(-1), 0
	for _, w := range x.rules {
		if !x.ofConstants(w) || x.tableText(w) != text {
			continue
		}
		deep := 0
		for r, ok := x.home[w], true; ok; deep++ {
			var g rgn
			g, ok = x.up[r]
			r = g.in
		}
		if best < 0 || deep < least {
			best, least = w, deep
		}
	}
	x.constantAt[text] = best
	return best
}

// pureTable says s is a pure function's table, which is one with that of any call of it alike: f(x) = f(x), its length and each element (claimtable.go).
func (x *prover) pureTable(s *Stmt) bool {
	if s.Op != OCall || len(s.Res) != 1 || x.tg == nil || PlantClaimsTableNamed {
		return false
	}
	p := x.tg.Prims.At(s.Name)
	return p.Pure && p.Kind != "stmt" && isTable(p.Result)
}

// constants is a table of constants written out, "" where it is another: a constant of the program's or the same made where it is read (ADR 0209). OF ANY KIND: a list of names read twice is one list, and until
// 2026-12-23 it was one of integers alone, so of `ks[i]` read twice no one knew that it is one string.
func (x *prover) constants(s *Stmt) string {
	var lits []*core.Term
	switch {
	case s.Op == OArray:
		for _, a := range s.Args {
			d := x.def[a]
			if d == nil || d.Op != OConst || d.Lit == nil {
				return ""
			}
			lits = append(lits, d.Lit)
		}
	case s.Op == OGlobal && s.Lit != nil && s.Lit.Kind == core.KApp && len(s.Lit.Kids) > 0 && s.Lit.Kids[0].Kind == core.KName && s.Lit.Kids[0].Name == "array":
		lits = s.Lit.Kids[1:]
	default:
		return ""
	}
	if PlantLiteralByLength {
		return fmt.Sprintf("constants %d", len(lits))
	}
	var b strings.Builder
	b.WriteString("constants")
	for _, l := range lits {
		switch l.Kind {
		case core.KInt, core.KStr, core.KBool:
		default:
			return "" // a numeral is an element of the sort it stands at, which its text does not say
		}
		if l.Kind != core.KInt && PlantLiteralIntsAlone {
			return ""
		}
		fmt.Fprintf(&b, " %d:%q", l.Kind, core.ShowTerm(l))
	}
	return b.String()
}

// PlantLiteralIntsAlone knows a table of integers written twice for one, and no other (TestStringsAreInOrder).
var PlantLiteralIntsAlone bool

// PlantLiteralTwice has each table of constants be another's equal nowhere, as before, and PlantLiteralByLength takes two of one length for one (TestAClaimOfALiteralTable).
var PlantLiteralTwice, PlantLiteralByLength bool

// tableText is a rule's table as its term, "" where it has none.
func (x *prover) tableText(v V) string {
	if t, ok := x.tabText[v]; ok {
		return t
	}
	x.tabText[v] = ""
	if s := x.def[v]; s.Op == OArray || s.Op == OGlobal {
		x.tabText[v] = x.constants(s)
		return x.tabText[v]
	}
	x.tabText[v] = x.textOf(x.def[v])
	return x.tabText[v]
}

// computedBefore is whether w is computed on every way to v, before it. Two tables of one term are one value wherever each is, and the one that stands
// for both must be one whose facts v's claims can read: the first made stood for every other, and where it was in the other arm of an `if` the
// second arm's claim was refused, its table's elements known nowhere on the way (golibtar-2026-12-12). PlantTwinOfAnotherArm.
func (x *prover) computedBefore(w, v V) bool { return x.isBefore(x.waysTo(v), w) }

// waysTo is each region v stands in, and the place in it before which a value is computed on every way to v: found once for all the values asked of.
func (x *prover) waysTo(v V) map[*Region]int {
	out := map[*Region]int{}
	r, at := x.home[v], x.pos[v]
	for r != nil {
		out[r] = at
		g, ok := x.up[r]
		if !ok {
			break
		}
		r, at = g.in, g.at
	}
	return out
}

func (x *prover) isBefore(ways map[*Region]int, w V) bool {
	at, ok := ways[x.home[w]]
	return ok && x.pos[w] < at || PlantTwinOfAnotherArm
}

// PlantTwinOfAnotherArm lets a table stand for another of its term wherever it is, as before (TestATwinInAnotherArmIsProven).
var PlantTwinOfAnotherArm bool

// called is the declaration of what s calls.
func (x *prover) called(s *Stmt) emit.Prim {
	if x.tg == nil {
		return emit.Prim{}
	}
	return x.tg.Prims.At(s.Name)
}

// keepsLength says a call's buffer result is its buffer argument's next version, of its length: any call but a host's
// expression, whose buffer result is a table the host made, unless its declaration writes the buffer in place.
func (x *prover) keepsLength(s *Stmt) bool {
	if x.tg == nil || PlantCallKeepsLength {
		return true
	}
	q, ok := x.tg.Prims.Get(s.Name)
	return !ok || q.Kind == "stmt" || len(q.InPlace) > 0
}

// PlantCallKeepsLength gives every call's buffer result its argument's length, a host's append included (cmd/build's
// TestAnAppendsLengthIsItsClaim).
var PlantCallKeepsLength bool

// PlantLentLengthUnknown knows nothing of the length of a table a function is lent, unless it is a constant (TestAFunctionIsToldOfItsCall).
var PlantLentLengthUnknown bool

// PlantArmLengthUnchecked gives a conditional's table its first arm's length without asking the other arms (emit's
// TestAnArmOfUnknownLengthDecidesNothing).
var PlantArmLengthUnchecked bool

// unchosen says a is the table of a slot its constructor did not choose (Theorem R, data.md §5.5.5), WHICH NO PATH READS AND OF WHICH NOTHING IS SAID. The join it goes to has the facts of the arms that chose the slot, a table of
// three numbers where one arm gave that: they are the reader's, who has asked the tag, and are false of the empty table that stands there. The prover said both, the slot's length 3 and, in the arm that did not choose it, 0, so that
// arm was come to by nobody and what the other did was proven of every path: `case s { 'dot -> 0; 'data(t) -> len(t) }` was 3 (unchosen-2026-12-24, a wrong answer from 2026-12-01).
func (x *prover) unchosen(a V) bool {
	d := x.def[a]
	return d != nil && d.Op == OZero && !PlantUnchosenSaid
}

// PlantUnchosenSaid says of such a table that it is empty, as before (TestASlotNoArmChoseIsNothing).
var PlantUnchosenSaid bool

// lengths finds the tables of one length: a store's, and a loop's where each turn keeps it.
func (x *prover) lengths() {
	own := map[V]bool{}
	for {
		x.lenTo = map[V]V{}
		x.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch s.Op {
				case OSet, OFreeze, OThe:
					if isSized(x.f.Types[s.Res[0]]) {
						x.lenTo[s.Res[0]] = s.Args[0]
					}
				case OZero:
				case OLoop:
					for k, p := range s.Sub[0].Params {
						if isSized(x.f.Types[p]) && !own[p] && k < len(s.Args) {
							x.lenTo[p] = s.Args[k]
						}
					}
					x.oneLen(s, TBreak, own)
				case OIf:
					x.oneLen(s, TYield, own)
				case OFn: // a table a function is lent is the caller's, of its length, and whatever the function leaves is written in it (eval's giveBack)
					if ps := s.Sub[0].Params; len(s.Args) <= len(ps) && !PlantLentLengthUnknown {
						for k, a := range s.Args {
							if p := ps[len(ps)-len(s.Args)+k]; isSized(x.f.Types[p]) {
								x.lenTo[p] = a
							}
						}
					}
				case OCall:
					// A CALL'S BUFFER RESULT HAS ITS ARGUMENT'S LENGTH WHERE THE CALL WRITES IT IN PLACE: a program's lending call
					// and a host statement hand back the buffer's next version. A host expression answering a buffer answers a
					// new table, `strconv.AppendInt(dst, …)` a longer one, whose length is what its declaration claims (golibcipher's
					// census: `assert len(b) == 0` after an append to an empty b was proven). PlantCallKeepsLength.
					// WHICH IS WHOSE IS THE CALL'S TO SAY: what it is lent first it hands back first. By the word their types begin with, two lent tables had no lengths after the call, nor one that nothing stores into again; and of a
					// function of the program it was not known at all, which leaves no other table in a place it is lent
					if p := x.called(s); p.Lends() > 0 && (p.Program || x.keepsLength(s)) && p.LendArg+p.Lends() <= len(s.Args) && p.Lends() <= len(s.Res) && !PlantHandedBackByItsWord {
						for i := 0; i < p.Lends(); i++ {
							if isSized(x.f.Types[s.Res[i]]) {
								x.lenTo[s.Res[i]] = s.Args[p.LendArg+i]
							}
						}
						break
					}
					if !x.keepsLength(s) {
						break
					}
					for _, a := range s.Args {
						if strings.HasPrefix(x.f.Types[a], "buffer") {
							n := 0
							for _, v := range s.Res {
								if strings.HasPrefix(x.f.Types[v], "buffer") {
									x.lenTo[v] = a
									n++
								}
							}
							if n != 1 {
								for _, v := range s.Res {
									delete(x.lenTo, v)
								}
							}
						}
					}
				}
			}
		})
		changed := false
		x.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				inside := map[*Region]bool{}
				check := func(v V, as ...V) {
					if !isSized(x.f.Types[v]) || own[v] {
						return
					}
					for _, a := range as {
						if x.lroot(a) != x.lroot(v) || inside[x.home[x.lroot(v)]] {
							own[v], changed = true, true
							return
						}
					}
				}
				switch s.Op {
				case OLoop:
					for _, e := range exitsOf(s.Sub[0], TContinue) {
						for k, p := range s.Sub[0].Params {
							check(p, e[k])
						}
					}
					below(s, inside)
					for _, e := range exitsOf(s.Sub[0], TBreak) {
						for k, v := range s.Res {
							check(v, e[k])
						}
					}
				case OIf:
					if PlantArmLengthUnchecked {
						continue
					}
					below(s, inside)
					for _, q := range s.Sub {
						for _, e := range exitsOf(q, TYield) {
							for k, v := range s.Res {
								check(v, e[k])
							}
						}
					}
				}
			}
		})
		if !changed {
			return
		}
	}
}

// PlantHandedBackByItsWord knows a table handed back by the word its type begins with, where there is one, as before (TestTablesHandedBackAreAsLong).
var PlantHandedBackByItsWord bool

func (x *prover) oneLen(s *Stmt, t Term, own map[V]bool) {
	for k, v := range s.Res {
		if !isSized(x.f.Types[v]) || own[v] {
			continue
		}
		for _, q := range s.Sub {
			if es := exitsOf(q, t); len(es) > 0 && k < len(es[0]) {
				x.lenTo[v] = es[0][k]
				break
			}
		}
	}
}

func (x *prover) lroot(v V) V {
	for k := 0; k < 10000; k++ {
		if p, ok := x.pi[v]; ok {
			v = p.Of
			continue
		}
		w, ok := x.lenTo[v]
		if !ok || w == v {
			return v
		}
		v = w
	}
	return v
}

func (x *prover) fact(v V) fact {
	if int(v) >= 0 && int(v) < len(x.f.facts) && (PlantDoubleReadAsInteger || !ofDoubles(x.f.Types[v])) { // a double's interval is in its own unit
		return x.f.facts[v]
	}
	return topFact
}

func ofDoubles(ty string) bool {
	return ty == core.F64Name || strings.HasSuffix(ty, " "+core.F64Name)
}

func boundsOf(i iv, t presburger.Lin) []*presburger.Formula {
	if i.bot {
		return []*presburger.Formula{presburger.Ge(presburger.Const(-1))}
	}
	var out []*presburger.Formula
	if !i.nlo {
		out = append(out, presburger.Ge(t.Add(presburger.ConstBig(i.lo.big()), -1)))
	}
	if !i.phi {
		out = append(out, presburger.Ge(presburger.ConstBig(i.hi.big()).Add(t, -1)))
	}
	return out
}

// ofTable is what the intervals say of a table's length or of an element. NO LENGTH AND NO ELEMENT IS SAID OF A TABLE NOBODY MAKES: where no arm that chose a slot is ever come to, its facts are those of no table, an interval with nothing
// in it, and the slot stands where others are come to. Said as a bound it was false there, and everything followed of a program whose `if m < 0 { 'tab(…) } else { 'dot }` had an m of 0..3 (unchosen, found by randclaim.Chosen).
// A value at a point nothing reaches is refused by its way there and not by its length.
func ofTable(i iv, l presburger.Lin) []*presburger.Formula {
	if i.bot && !PlantTableOfNobody {
		return nil
	}
	return boundsOf(i, l)
}

// PlantTableOfNobody says it, as before (TestASlotNoArmChoseIsNothing).
var PlantTableOfNobody bool

// v is the variable of that name, made by its first mention.
func (x *prover) variable(name string, home *Region, make func(l presburger.Lin) []*presburger.Formula) presburger.Lin {
	l := presburger.Var(name)
	if _, ok := x.vars[name]; !ok {
		x.vars[name] = &pvar{home: home, v: -1}
		if make != nil {
			x.vars[name].sides = make(l)
		}
	}
	return l
}

// compound is a variable that is a function of others: what is known of it holds wherever they are.
func (x *prover) compound(name string, of []presburger.Lin, make func(l presburger.Lin) []*presburger.Formula) presburger.Lin {
	_, had := x.vars[name]
	l := x.variable(name, nil, make)
	if !had { // each once, in the order first met: one product of two others' parts named what those are of three times over, and fifteen in a row took 4 GB (raylib's wall 46). PlantComputedOfRepeats
		in, out := map[string]bool{}, x.vars[name]
		add := func(v string) {
			if !in[v] || PlantComputedOfRepeats {
				in[v] = true
				out.of = append(out.of, v)
			}
		}
		for _, a := range of {
			for _, xc := range a.Terms() {
				add(xc.X)
				if p := x.vars[xc.X]; p != nil {
					for _, v := range p.of {
						add(v)
					}
				}
			}
		}
		NamesComputedOf.Add(len(out.of))
	}
	return l
}

// PlantComputedOfRepeats names what a compound is of as often as it is met, as before (TestATermOfTermsIsReadOnce).
var PlantComputedOfRepeats bool

// NamesComputedOf counts the names compounds are said to be computed of.
var NamesComputedOf tally.N

func (x *prover) newVar(home *Region) string {
	x.fresh++
	n := fmt.Sprintf("k%d", x.fresh)
	x.vars[n] = &pvar{home: home, v: -1, free: home == nil}
	return n
}

func number(l presburger.Lin) (*big.Int, bool) {
	if l.Len() == 0 {
		return presburger.KOf(l), true
	}
	return nil, false
}

// constantZ is a constant as a coefficient.
func constantZ(l presburger.Lin) (presburger.Z, bool) {
	n, ok := number(l)
	if !ok {
		return presburger.Z{}, false
	}
	return presburger.ZBig(n), true
}

// lin is an integer value as a linear term.
//
// A VALUE USED TWICE IS ONE NODE, and a term of terms a graph of them. Read as a tree, a product of two parts each of two products was read four times over at each step: eight products of complex numbers, each put into the next, took
// 12 seconds and nine would have taken a minute (the raylib session's wall 46). So within one reading what a value was read as is kept; not longer, for what is known of the places a value is read at changes.
func (x *prover) lin(v V) presburger.Lin {
	v = x.rep(v)
	s := x.def[v]
	if s != nil && s.Op.IsArith() && !PlantTermsReadAsTrees {
		if x.linSeen == nil {
			x.linSeen = map[readingOf]presburger.Lin{}
			defer func() { x.linSeen = nil }()
		}
		at := readingOf{v, x.now, x.timeless}
		if l, ok := x.linSeen[at]; ok {
			return l
		}
		l := x.linOf(v, s)
		x.linSeen[at] = l
		return l
	}
	return x.linOf(v, s)
}

// readingOf is a value and the point it is read at.
type readingOf struct {
	v        V
	now      string
	timeless bool
}

// PlantTermsReadAsTrees reads a value again at each of its uses (TestATermOfTermsIsReadOnce).
var PlantTermsReadAsTrees bool

// TermsRead counts the values read as terms.
var TermsRead tally.N

func (x *prover) linOf(v V, s *Stmt) presburger.Lin {
	TermsRead.Inc()
	if s != nil {
		switch s.Op {
		case OConst:
			if x.f.Types[v] == core.F64Name && !PlantDoubleReadAsInteger {
				if n, ok := dconst(s.Lit); ok {
					return presburger.ConstBig(n)
				}
			} else if n := constOf(s.Lit); n != nil {
				return presburger.ConstBig(n)
			} else if l, ok := x.textConst(s); ok {
				return l
			}
		case OAdd, OSub, ONeg, OMul, ODiv, ORem, OMod, OAnd, OShl, OShr:
			// A TERM WHOSE COEFFICIENTS LEAVE THE PROVER'S WORDS IS NO LINEAR TERM, and its value one it knows by its range: taken for the proof's failure, it left every claim of the
			// program unproven, `2^40 != 0` among them, for one w * w of w = 2^31·(n − m) (guards-2026-12-13). PlantOverflowEndsTheProof.
			var l presburger.Lin
			of := func() {
				switch a := x.lin(s.Args[0]); s.Op {
				case OAdd:
					l = a.Add(x.lin(s.Args[1]), 1)
				case OSub:
					l = a.Add(x.lin(s.Args[1]), -1)
				case ONeg:
					l = a.Scale(-1)
				default:
					l = x.arith(s.Op, a, x.lin(s.Args[1]))
				}
			}
			if PlantOverflowEndsTheProof {
				of()
				return l
			}
			if fits(of) {
				return l
			}
		case OOr, OXor:
			if !PlantBitTermsApart {
				return x.arith(s.Op, x.lin(s.Args[0]), x.lin(s.Args[1]))
			}
		case OLen:
			return x.length(s.Args[0])
		case OIndex:
			return x.read(s.Args[0], x.lin(s.Args[1]))
		case OCall:
			if len(s.Res) == 1 && x.tg.Prims.At(s.Name).Pure {
				done := x.readAs(s.Res[0])
				n := "s" + s.Name + "(" + x.names(s.Args) + ")"
				done()
				l := x.variable(n, nil, nil)
				x.vars[n].v = v
				if x.home[v] != nil && isZ(x.f.Types[v]) && !slices.Contains(x.vars[n].calls, v) {
					x.vars[n].calls = append(x.vars[n].calls, v)
				}
				x.symbol(n, s.Name, s.Args)
				return l
			}
		}
	}
	if n := x.cellRead(s); n != "" {
		l := x.variable(n, x.home[v], func(l presburger.Lin) []*presburger.Formula { return boundsOf(x.fact(v).v, l) })
		x.vars[n].v = v
		return l
	}
	if n := x.congruent(v); n != "" {
		l := x.variable(n, nil, nil)
		p := x.vars[n]
		if len(p.ss) == 0 {
			p.v = v
		}
		// one value, computed in several places: what each place knows of it holds there and nowhere else
		known := false
		for _, o := range p.ss {
			known = known || o == s
		}
		if !known {
			p.ss = append(p.ss, s)
		}
		return l
	}
	n := fmt.Sprintf("v%d", v)
	l := x.variable(n, x.home[v], func(l presburger.Lin) []*presburger.Formula { return boundsOf(x.fact(v).v, l) })
	x.vars[n].v = v
	if s != nil && (s.Op == OIf || s.Op == OLoop) {
		x.vars[n].s = s
	}
	return l
}

func constOf(t *core.Term) *big.Int {
	switch {
	case t == nil:
	case t.Kind == core.KInt:
		return big.NewInt(t.Int)
	case t.Kind == core.KBool:
		if t.IsTrue() {
			return big.NewInt(1)
		}
		return new(big.Int)
	default:
		if n, ok := core.EvalEndpoint(t); ok {
			return n
		}
	}
	return nil
}

// names is values as a symbol's arguments are written: two spelled alike are equal.
func (x *prover) names(vs []V) string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = x.valueName(v)
	}
	return strings.Join(out, ",")
}

func (x *prover) valueName(v V) string {
	if isZ(x.f.Types[v]) {
		return x.lin(v).String()
	}
	v = x.rep(v)
	n := x.madeName(v)
	if n == "" {
		n = fmt.Sprintf("v%d", x.spelled(v))
	} else if PlantMadeObjectTimeless {
		return n
	}
	// HOWEVER IT IS NAMED, an object is named as it is there: by the value it is, or by what made it (stateat.go)
	if x.object(v) {
		if x.apart(v) {
			n = fmt.Sprintf("v%d", v)
		} else if s := x.def[v]; s != nil && s.Op == OCall && !PlantMadeAlikeIsOne { // a pure call's answer, as it was made: madeName's
			return n + x.stateMade(x.tg.Prims.At(s.Name), v)
		}
		return n + x.stateOf(v)
	}
	return n
}

// spelled is the first table of v's term, wherever it is made. rep's stands where what is known of it can be read, so it is made before v; a name brings no fact, and says only which value it is, and two tables of one term are
// one value wherever each stands. `n <= len(a) && utf8_valid(a[0:n])` makes a[0:n] in an arm of its `&&`, so what it said of it was said of no table after it (guardname-2026-12-24). PlantTwinNamedApart.
func (x *prover) spelled(v V) V {
	if _, ok := x.tables[v]; !ok || PlantTwinNamedApart {
		return v
	}
	text := x.tableText(v)
	if text == "" {
		return v
	}
	for _, w := range x.rules {
		if x.tableText(w) == text {
			return w
		}
	}
	return v
}

// twinsOf are the other calls of what r is the answer of, r the one that stands for them all.
//
// A PURE FUNCTION'S TABLE IS ONE WHEREVER IT IS ASKED FOR, IN AN ARM OR OUT OF IT: f(a) = f(a). One made in another arm stood for no other, what is known of it being known in that arm alone
// (computedBefore), so two orders of one text, one of them asked in an arm, were of two texts, and an order by a number and then by a text was refused (laws-2026-12-28). What is known of each of them is
// known of the one table, where that call was come to.
func (x *prover) twinsOf(r V) []V {
	if d := x.def[r]; d == nil || !x.pureTable(d) || PlantAnswerNamedApart || PlantTwinsFactsLost {
		return nil
	}
	if out, ok := x.alike[r]; ok {
		return out
	}
	out := []V{}
	if text := x.tableText(r); text != "" {
		for _, w := range x.rules {
			if w != r && x.tableText(w) == text {
				out = append(out, w)
			}
		}
	}
	x.alike[r] = out
	return out
}

// ofTwins says of the variable n what is known of r's twins, each where it was made.
func (x *prover) ofTwins(n string, r V, says func(f fact) []*presburger.Formula) {
	if x.vars[n].twins != nil {
		return
	}
	x.vars[n].twins = []pvar{}
	for _, w := range x.twinsOf(r) {
		if fs := says(x.fact(w)); len(fs) > 0 {
			x.vars[n].twins = append(x.vars[n].twins, pvar{home: x.home[w], sides: fs})
		}
	}
}

// PlantAnswerNamedApart has a pure function's table in one arm be no other's, as before, and PlantTwinsFactsLost knows of them what is known of the one that stands for them (TestAnOrderByANumberAndThenByAText, TestALengthAskedInAnAndIsKnown).
var PlantAnswerNamedApart, PlantTwinsFactsLost bool

// PlantTwinNamedApart names a table made in an arm by itself, and one of its term after the arm by another name, as before (TestAGuardOfASegmentIsKnown).
var PlantTwinNamedApart bool

// PlantMadeObjectTimeless names an object by what made it alone, a pure call or a table's element, whatever changed it since, as before (TestAnObjectNamedByWhatMadeItHasItsState).
var PlantMadeObjectTimeless bool

// PlantMakerTimeless drops the state of what an object was made from where a `spec` is asked of it, as before (TestTwoObjectsMadeAlikeAreTwo).
var PlantMakerTimeless bool

// madeName names a value by what makes it, two made alike one name; "" where nothing says more than which value it is.
func (x *prover) madeName(v V) string {
	if s := x.def[v]; s != nil {
		switch {
		case s.Op == OConst:
			return s.Lit.String()
		case s.Op == OCellGet && x.cellRead(s) != "":
			return x.cellRead(s)
		case s.Op.IsCmp() || s.Op == OIndex || s.Op == ONot:
			return fmt.Sprintf("(%s %s)", s.Op, x.names(s.Args))
		case s.Op == OCall && len(s.Res) == 1 && x.tg.Prims.At(s.Name).Pure:
			defer x.readAs(s.Res[0])()
			if !PlantMakerTimeless { // of a `spec` what never changes is the object asked of; what made it was given each argument as it was then
				defer func(was bool) { x.timeless = was }(x.timeless)
				x.timeless = false
			}
			n := s.Name + "(" + x.names(s.Args) + ")"
			return n
		}
	}
	return x.congruent(v)
}

// codomain is what a host's pure function gives, read of its symbol in a claim. A pure f : A → R with R not empty has a total extension into R,
// so f(x) ∈ R may be assumed of the symbol wherever it stands, whether or not x ∈ A is known there; the call's own `where` is still its call's.
// The same f on the IR has its declared set by its transfer, so `i = strings.Index(s, "a"); assert i >= -1` was proven and
// `assert strings.Index(s, "a") >= -1` refused (golibtar-2026-12-12). PlantSymbolNoCodomain.
func (x *prover) codomain(f string, l presburger.Lin) []*presburger.Formula {
	if x.tg == nil || PlantSymbolNoCodomain {
		return nil
	}
	p, ok := x.tg.Prims.Get(f)
	if !ok || !p.Pure || len(p.Results) > 1 {
		return nil
	}
	i, ok := saidIV(p.Result) // of a set with one end too: what a monoid of ℕ gives is at least 0
	if PlantCodomainTwoEnds && ok && (i.nlo || i.phi) {
		ok = false
	}
	if ok && !i.bot {
		return boundsOf(i, l)
	}
	return nil
}

// PlantCodomainTwoEnds reads a codomain only where both its ends are numbers, as before (TestAResultsBoundIsAskedOfWhatTheLoopLeavesWith).
var PlantCodomainTwoEnds bool

// PlantSymbolNoCodomain leaves a host's function in a claim a symbol of congruence alone (TestAHostsFunctionInAClaimHasItsSet).
var PlantSymbolNoCodomain bool

// isInt says a value of type t is an integer to the logic: a range, the word, and the unsigned word U = [0, 2⁶⁴), a set of
// integers whose operations are ℤ's exact ones while claims are decided (fusion's wrapping comes after them). U read as no
// integer left a π's bound on it unread, windows32's __aulldiv dividing by a y below 2³² refused (step 5(d)'s item 2).
func isInt(t string) bool {
	return strings.HasPrefix(t, "int") || t == core.U64Type && !PlantU64NoInteger
}

// isZ says a value of type t is an integer to the logic, whatever will hold it: isInt's, and a host's integer of any size, typed `big` (ADR
// 0219: the host's integers and the language's are one set). Read as no integer, `p > 0` of `bi.SetBytes(b)` was a proposition of its own, and
// a call under that very guard was refused its `where p > 0` (golibecdsa-2026-12-12). A pass that chooses what holds a value asks isInt.
// PlantBigNoInteger.
func isZ(t string) bool { return isInt(t) || t == core.BigType && !PlantBigNoInteger }

// PlantBigNoInteger reads a host's integer of any size as no integer in a claim, as before (TestAHostsBigIsAnIntegerToTheLogic).
var PlantBigNoInteger bool

// PlantConditionByTouch takes a region's condition only where it touches what the goal is of (TestALoopsCountIsReadThroughItsJoin).
var PlantConditionByTouch bool

// PlantQuotientOpaque keys a quotient or remainder of unknowns by its text alone (TestARemainderOfEqualsIsOneValue).
var PlantQuotientOpaque bool

// PlantBitTermsApart reads each `|` and `⊕` as a value of its own, as before (reducerdel-2026-12-06 §4c): a guard on x | y then says
// nothing of an index x | y (TestABitOperationIsATermOfItsOperands).
var PlantBitTermsApart bool

// PlantBitClaimOpaque reads a bit operation in a claim's term as an uninterpreted symbol, as before (TestABitOperationKeepsItsBox).
var PlantBitClaimOpaque bool

// PlantBitBoxUnread drops ⊕ and | by a constant keeping [0, 2ⁿ) (TestABitOperationKeepsItsBox).
var PlantBitBoxUnread bool

// PlantU64NoInteger reads U as no integer, as before (TestTheUnsignedWordIsAnIntegerToTheLogic).
var PlantU64NoInteger bool

// quotientOf is n where q is the quotient of n by d, two unknowns: then n = q · d + n % d, the division's equation, which is what `/` and `%` are where d is not zero. By a constant it is how both are read (divide); by an unknown each
// was a symbol with its bounds and nothing said they were of one division. It is said where a program multiplies the quotient by its divisor, so a remainder alone costs what it did (remainder-2026-12-31). PlantDivisionUntied.
func (x *prover) quotientOf(q, d presburger.Lin) (presburger.Lin, bool) {
	ts := q.Terms()
	if len(ts) != 1 || PlantDivisionUntied || q.String() != presburger.Var(ts[0].X).String() {
		return q, false
	}
	s, ok := x.syms[ts[0].X]
	if !ok || s.f != "#div" || len(s.as) != 2 || s.as[1].String() != d.String() {
		return q, false
	}
	return s.as[0], true
}

// PlantDivisionUntied says nothing of a quotient times its divisor but what a product has, as before (TestAQuotientTimesItsDivisor).
var PlantDivisionUntied bool

// arith is a product, a quotient or a bit operation: exact by a constant, and a variable with what is known of it.
func (x *prover) arith(o Op, a, b presburger.Lin) presburger.Lin {
	ka, oka := number(a)
	k, ok := constantZ(b)
	if kb, okb := number(b); oka && okb {
		if v, ok := foldInt(o, ka, kb); ok {
			return presburger.ConstBig(v)
		}
	}
	switch o {
	case OMul:
		if ok {
			return a.Times(k)
		}
		if k, ok := constantZ(a); ok {
			return b.Times(k)
		}
		if a.String() > b.String() {
			a, b = b, a
		}
	case OOr, OXor: // commutative, so one term for either order; and 0 its unit
		if k, ok := constantZ(b); ok && k.Zero() {
			return a
		}
		if k, ok := constantZ(a); ok && k.Zero() {
			return b
		}
		if a.String() > b.String() {
			a, b = b, a
		}
	case OShl:
		if n, w := k.Int64(); ok && w && n >= 0 && n <= shiftsRead {
			return a.Times(presburger.ZBig(new(big.Int).Lsh(big.NewInt(1), uint(n))))
		}
	case OShr:
		if n, w := k.Int64(); ok && w && n >= 0 && n <= shiftsRead {
			return x.divide(OShr, a, presburger.ZBig(new(big.Int).Lsh(big.NewInt(1), uint(n))))
		}
	case OAnd:
		if m, is := mask(k); ok && is {
			return x.divide(OMod, a, m)
		}
		if k, ok := constantZ(a); ok {
			if m, is := mask(k); is {
				return x.divide(OMod, b, m)
			}
		}
	case ODiv, ORem, OMod:
		if ok && k.Sign() > 0 {
			return x.divide(o, a, k)
		}
	}
	n := fmt.Sprintf("%s(%s,%s)", o, termName(a), termName(b))
	if o == OAnd || o == OOr || o == OXor {
		if x.bitTerms == nil {
			x.bitTerms = map[string]bitTerm{}
		}
		x.bitTerms[n] = bitTerm{o, a, b}
	}
	// A PRODUCT OF UNKNOWNS IS A FUNCTION OF THEM (sorted-research §3.1, the squares' invariant): no linear procedure interprets
	// it, but at equal arguments it is one value, so it is a symbol of the logic's congruence (content.go's symbols), i·i = j·j
	// where i = j. Keyed by its text alone, the squares' back edge owed i·i = x1·x1 under x1 = i and could not.
	// PlantProductOpaque keys it by its text alone.
	// A QUOTIENT AND A REMAINDER OF UNKNOWNS are functions of them too, each a symbol of its own: `len(src) % modes(m)` owed by
	// CryptBlocks and a guard's `64 % r` with r = modes(m) are one value, which their texts alone never met (golibcbc-2026-12-09).
	// PlantQuotientOpaque keys them by their text alone.
	defer func() {
		switch {
		case o == OMul && !PlantProductOpaque:
			x.symAt(n, "#mul", []presburger.Lin{a, b})
		case (o == ODiv || o == ORem || o == OMod) && !PlantQuotientOpaque:
			x.symAt(n, "#"+map[Op]string{ODiv: "div", ORem: "rem", OMod: "mod"}[o], []presburger.Lin{a, b})
		case o.IsBit() && !PlantBitsIncongruent: // and a bit operation is one of its operands as much as they are
			x.symAt(n, "#"+o.String(), []presburger.Lin{a, b})
		}
	}()
	return x.compound(n, []presburger.Lin{a, b}, func(l presburger.Lin) []*presburger.Formula {
		var out []*presburger.Formula
		pos := presburger.Ge(b.Add(presburger.Const(1), -1))
		nn := presburger.Ge(a)
		zero := presburger.Const(0)
		switch o {
		case ODiv:
			out = append(out, presburger.Implies(presburger.And(pos, nn), presburger.And(presburger.Ge(l), presburger.Ge(a.Add(l, -1)))))
		case ORem:
			out = append(out, presburger.Implies(presburger.And(pos, nn), presburger.And(presburger.Ge(l), presburger.Ge(a.Add(l, -1)), presburger.Ge(b.Add(l, -1).Add(presburger.Const(1), -1)))))
		case OMod:
			out = append(out, presburger.Implies(pos, presburger.And(presburger.Ge(l), presburger.Ge(b.Add(l, -1).Add(presburger.Const(1), -1)))))
		case OMul:
			if e, ok := x.expanded(a, b); ok {
				out = append(out, presburger.EqF(l.Add(e, -1)))
			}
			if !PlantProductUnexpanded { // 0 · x = 0, the base of an induction over a product, and 1 · x = x where there are specs, a power's
				one := func(a, b presburger.Lin) {
					out = append(out, presburger.Implies(presburger.EqF(a), presburger.EqF(l)))
					if x.specs != nil {
						out = append(out, presburger.Implies(presburger.EqF(a.Add(presburger.Const(1), -1)), presburger.EqF(l.Add(b, -1))))
					}
				}
				one(a, b)
				if a.String() != b.String() {
					one(b, a)
				}
			}
			for _, qd := range [][2]presburger.Lin{{a, b}, {b, a}} {
				if n, is := x.quotientOf(qd[0], qd[1]); is {
					nonzero := presburger.Not(presburger.EqF(qd[1]))
					out = append(out, presburger.Implies(nonzero, presburger.EqF(n.Add(l, -1).Add(x.arith(ORem, n, qd[1]), -1))))
				}
			}
			out = append(out, x.envelope(l, a, b)...)
			if p := x.itsVar(l); p != nil {
				p.of2 = &[2]presburger.Lin{a, b}
				if a.String() == b.String() {
					p.root = &a
				}
			}
			if a.String() == b.String() && !PlantSquareAbsUnread { // x² ≥ |x| on the integers
				return append(out, presburger.Ge(l.Add(a, -1)), presburger.Ge(l.Add(a, 1)))
			}
			nnb := presburger.Ge(b)
			out = append(out, presburger.Implies(presburger.And(nn, pos), presburger.Ge(l.Add(a, -1))),
				presburger.Implies(presburger.And(nnb, presburger.Ge(a.Add(presburger.Const(1), -1))), presburger.Ge(l.Add(b, -1))))
		case OShl: // a·2ᵏ, k ≥ 0
			out = append(out, presburger.Implies(presburger.And(nn, presburger.Ge(b)), presburger.Ge(l.Add(a, -1))))
		case OAnd:
			out = append(out, presburger.Implies(nn, presburger.And(presburger.Ge(l), presburger.Ge(a.Add(l, -1)))))
			out = append(out, presburger.Implies(presburger.Ge(b), presburger.And(presburger.Ge(l), presburger.Ge(b.Add(l, -1)))))
		case OOr, OXor:
			// ON ℕ, a + b = (a | b) + (a & b) and a ⊕ b = (a | b) − (a & b), with 0 ≤ a & b ≤ min(a, b): so a | b lies in
			// [max(a, b), a + b] and a ⊕ b in [0, a + b]
			both := presburger.And(nn, presburger.Ge(b))
			sum := a.Add(b, 1)
			if o == OOr {
				out = append(out, presburger.Implies(both, presburger.And(presburger.Ge(l.Add(a, -1)), presburger.Ge(l.Add(b, -1)), presburger.Ge(sum.Add(l, -1)))))
			} else {
				out = append(out, presburger.Implies(both, presburger.And(presburger.Ge(l), presburger.Ge(sum.Add(l, -1)))))
			}
			// THE BOX (golibdes-2026-12-10): for a constant k < 2ⁿ, x ↦ x ⊕ k permutes [0, 2ⁿ) (an involution) and x | k stays in
			// it, so a ∈ [0, 2ⁿ) gives the result in [0, 2ⁿ). [0, a + b] above bounds 255 ⊕ t[j] by 510, where a byte's box
			// bounds it by 255. Instantiated at n = bitlen(k) and at the next multiple of 8, a table cell's width: every n ≥
			// bitlen(k) holds, and each adds a disjunct to the decision's search. PlantBitBoxUnread drops it.
			if !PlantBitBoxUnread {
				for _, side := range [][2]presburger.Lin{{a, b}, {b, a}} {
					kk, ok := number(side[1])
					if !ok || kk.Sign() < 0 || kk.BitLen() > 63 {
						continue
					}
					n := kk.BitLen()
					for _, w := range []int{n, (n + 7) / 8 * 8} {
						if w == 0 || w > 63 {
							continue
						}
						top := presburger.Const(1<<w - 1)
						in := presburger.And(presburger.Ge(side[0]), presburger.Ge(top.Add(side[0], -1)))
						out = append(out, presburger.Implies(in, presburger.Ge(top.Add(l, -1))))
					}
				}
			}
		}
		_ = zero
		return out
	})
}

// envelope bounds a product of two numbers by their ends (McCormick 1976): where a ≥ A and b ≥ B, (a − A)·(b − B) ≥ 0, and a·b ≥ B·a + A·b − A·B, which is linear; and so at each of the four corners. Each is a law, its premises in it, so it holds wherever it stands; only which A and B are worth asking is read off the intervals. No claim s * c <= 2^125 of
// an s below 2^63 and a c below 2^62 was proven, the prover knowing a product by its sign (ringdouble-2026-12-14). PlantProductUnbounded.
//
// ITS PREMISE IS THE BOX OF WHAT THE FACTORS ARE OF, each bound a literal the question has where its value is: a ≥ A of a sum or a product is no literal, and was a case of the search, three for each corner, so that a cube's
// wrong identity took 25 minutes to refuse (polybox-2026-12-15). Each bound of the box is closed by the unit rule (presburger's propagation) where the question has it, and the corner is left alone. A product's own ends rest on its factors' box, and so on down. The implication is
// weaker for a premise that is stronger, and as sound. PlantEnvelopeOnItsEnds states the premise on the factors' ends, as before.
func (x *prover) envelope(l, a, b presburger.Lin) []*presburger.Formula {
	al, ah, ok := x.ends(a)
	bl, bh, ok2 := x.ends(b)
	if !ok || !ok2 || PlantProductUnbounded {
		return nil
	}
	// AN ENVELOPE THE PROCEDURES CANNOT WRITE IS NO FACT (squares-2026-12-16): its corners are products of the factors' ends, and
	// past the procedures' integers (presburger.CoefficientsEnd) the whole question was an overflow, "unknown", for one lemma's
	// sake. b1 below 10^630 made b1·b2·(b1·b2)'s corners 8,000 bits, and `%` by it + 3, nonzero as a square, was refused
	// (TestALoopsIntegersGoRound). The product keeps every other fact. PlantEnvelopeAnySize.
	if !PlantEnvelopeAnySize {
		for _, e := range []*big.Int{al, ah} {
			for _, f := range []*big.Int{bl, bh} {
				if e.BitLen()+f.BitLen() >= presburger.CoefficientsEnd {
					return nil
				}
			}
		}
	}
	box := x.boxOf(a, b)
	var out []*presburger.Formula
	corner := func(A, B *big.Int, up, right int64) { // up and right are 1 where the end is the lower one
		p, q := a.Add(presburger.ConstBig(A), -1).Scale(up), b.Add(presburger.ConstBig(B), -1).Scale(right)
		// (a − A)·(b − B) = l − B·a − A·b + A·B
		w := l.Plus(a, presburger.ZBig(new(big.Int).Neg(B))).Plus(b, presburger.ZBig(new(big.Int).Neg(A))).Add(presburger.ConstBig(new(big.Int).Mul(A, B)), 1)
		premise := presburger.And(presburger.Ge(p), presburger.Ge(q))
		if !PlantEnvelopeOnItsEnds {
			premise = presburger.And(box...)
		}
		out = append(out, presburger.Implies(premise, presburger.Ge(w.Scale(up*right))))
	}
	for _, xc := range l.Terms() {
		n := xc.X
		if p := x.vars[n]; p != nil && l.Len() == 1 {
			p.box = box
			for _, e := range [][2]*big.Int{{al, bl}, {al, bh}, {ah, bl}, {ah, bh}} {
				v := new(big.Int).Mul(e[0], e[1])
				if p.lo == nil || v.Cmp(p.lo) < 0 {
					p.lo = v
				}
				if p.hi == nil || v.Cmp(p.hi) > 0 {
					p.hi = v
				}
			}
		}
	}
	corner(al, bl, 1, 1)
	corner(al, bh, 1, -1)
	corner(ah, bl, -1, 1)
	corner(ah, bh, -1, -1)
	return out
}

// PlantEnvelopeAnySize writes a product's envelope whatever its size, as before: one past the procedures' integers makes the
// question an overflow (TestAnEnvelopePastTheProceduresIsNoFact).
var PlantEnvelopeAnySize bool

// ends are the ends of a linear term, by the intervals of the values it is of; not ok where one has none.
func (x *prover) ends(t presburger.Lin) (lo, hi *big.Int, ok bool) {
	lo, hi = new(big.Int).Set(presburger.KOf(t)), new(big.Int).Set(presburger.KOf(t))
	for _, xc := range t.Terms() {
		n, c := xc.X, xc.C
		p := x.vars[n]
		if p == nil {
			return nil, nil, false
		}
		from, upto := p.lo, p.hi // a product's own, by its corners
		if from == nil {
			if p.v < 0 {
				return nil, nil, false
			}
			r := x.fact(p.v).v
			if !r.finite() || r.bot {
				return nil, nil, false
			}
			from, upto = r.lo.big(), r.hi.big()
		}
		k := c.Big()
		at, to := new(big.Int).Mul(k, from), new(big.Int).Mul(k, upto)
		if k.Sign() < 0 {
			at, to = to, at
		}
		lo.Add(lo, at)
		hi.Add(hi, to)
	}
	return lo, hi, true
}

// PlantProductUnbounded knows a product by its factors' signs alone (TestAProductIsBoundedByItsFactors).
var PlantProductUnbounded bool

// PlantEnvelopeOnItsEnds states a corner's premise on the factors' ends, a ≥ A, which no literal decides (TestAPolynomialIdentityIsDecided's wrong cube, in its time).
var PlantEnvelopeOnItsEnds bool

// boxOf is the box the terms' ends rest on: of each value they are of, its bounds as its side states them, and of each product its own box; once each.
func (x *prover) boxOf(ts ...presburger.Lin) []*presburger.Formula {
	var out []*presburger.Formula
	seen := map[string]bool{}
	var of func(t presburger.Lin)
	of = func(t presburger.Lin) {
		var ns []string
		for _, xc := range t.Terms() {
			n := xc.X
			ns = append(ns, n)
		}
		sort.Strings(ns)
		for _, n := range ns {
			p := x.vars[n]
			if p == nil {
				continue
			}
			if p.lo != nil {
				for _, f := range p.box {
					if k := f.String(); !seen[k] {
						seen[k] = true
						out = append(out, f)
					}
				}
				continue
			}
			for _, f := range boundsOf(x.fact(p.v).v, presburger.Var(n)) {
				if k := f.String(); !seen[k] {
					seen[k] = true
					out = append(out, f)
				}
			}
		}
	}
	for _, t := range ts {
		of(t)
	}
	return out
}

func foldInt(o Op, a, b *big.Int) (*big.Int, bool) {
	z := new(big.Int)
	switch o {
	case OMul:
		return z.Mul(a, b), true
	case ODiv:
		if b.Sign() != 0 {
			return z.Quo(a, b), true
		}
	case ORem:
		if b.Sign() != 0 {
			return z.Rem(a, b), true
		}
	case OMod:
		if b.Sign() > 0 {
			return z.Mod(a, b), true
		}
	}
	return nil, false
}

// divide is a ÷ k, k > 0: a = k·q + r, r's range by the operation and, where it truncates, by a's sign.
func (x *prover) divide(o Op, a presburger.Lin, k presburger.Z) presburger.Lin {
	floor := o == OMod || o == OShr
	if k.Is1() {
		if o == ODiv || o == OShr {
			return a
		}
		return presburger.Const(0)
	}
	kind := "t"
	if floor {
		kind = "f"
	}
	key := fmt.Sprintf("%s%s(%s)", kind, k, termName(a))
	q, r := presburger.Var("q"+key), presburger.Var("r"+key)
	new := x.vars["q"+key] == nil
	if new {
		x.divs = append(x.divs, division{kind: kind, k: k, a: a, q: "q" + key, r: "r" + key})
	}
	top := presburger.ConstBig(k.Big()).Add(presburger.Const(1), -1)
	eq := presburger.EqF(a.Plus(q, k.Neg()).Add(r, -1))
	up := presburger.And(presburger.Ge(r), presburger.Ge(top.Add(r, -1)))
	side := up
	if !floor {
		down := presburger.And(presburger.Ge(r.Scale(-1)), presburger.Ge(top.Add(r, 1)))
		side = presburger.Or(presburger.And(presburger.Ge(a), up), presburger.And(presburger.Ge(a.Scale(-1).Add(presburger.Const(1), -1)), down))
	}
	all := []*presburger.Formula{eq, side}
	if new {
		all = append(all, x.digits(o, a, k, q, r, floor)...)
	}
	x.compound("q"+key, []presburger.Lin{a}, func(presburger.Lin) []*presburger.Formula { return all })
	x.compound("r"+key, []presburger.Lin{a}, func(presburger.Lin) []*presburger.Formula { return all })
	if o == ODiv || o == OShr {
		return q
	}
	return r
}

// termName is a term where it is part of another's name. A NAME IN WHICH NAMES ARE WRITTEN OUT grows as the tree does, four times at each product of complex numbers, so a long one is said by its digest: the same term, the same name, in
// any function and at any time. PlantNamesWrittenOut.
func termName(l presburger.Lin) string {
	s := l.String()
	if len(s) <= longestName || PlantNamesWrittenOut {
		return s
	}
	d := sha256.Sum256([]byte(s))
	return "#" + hex.EncodeToString(d[:16])
}

const longestName = 1 << 10

// PlantNamesWrittenOut writes every name out (TestATermOfTermsIsReadOnce).
var PlantNamesWrittenOut bool

// bitTerm is a bit operation of two terms.
type bitTerm struct {
	o    Op
	a, b presburger.Lin
}

// digits is what a quotient and a remainder by 2ⁿ are of a bit operation: a & b, a | b and a ⊕ b are computed digit by digit, so taking the low n digits off, and taking them, are homomorphisms of each,
//
//	(a ⊕ b) / 2ⁿ = a / 2ⁿ ⊕ b / 2ⁿ    (a ⊕ b) mod 2ⁿ = a mod 2ⁿ ⊕ b mod 2ⁿ
//
// on ℤ by the floor, and where a and b are natural by any division; and at one digit ⊕ is a truth table, which is where an induction over the digits stands. Said of a quotient that is asked for, so the digits taken are those a program takes.
// PlantBitsOneNumber.
func (x *prover) digits(o Op, l presburger.Lin, k presburger.Z, q, r presburger.Lin, floor bool) []*presburger.Formula {
	t, ok := x.bitTerms[only(l)]
	if m, pow := mask(presburger.ZBig(new(big.Int).Sub(k.Big(), big.NewInt(1)))); !ok || !pow || m.Big().Cmp(k.Big()) != 0 || PlantBitsOneNumber {
		return nil
	}
	quo, rem := ODiv, ORem
	if floor {
		quo, rem = OShr, OMod
	}
	part := func(o Op, a presburger.Lin) presburger.Lin {
		if n, ok := number(a); ok && n.Sign() >= 0 { // of a constant, a constant
			d, m := new(big.Int).QuoRem(n, k.Big(), new(big.Int))
			if o == quo {
				return presburger.ConstBig(d)
			}
			return presburger.ConstBig(m)
		}
		return x.divide(o, a, k)
	}
	qa, qb, ra, rb := part(quo, t.a), part(quo, t.b), part(rem, t.a), part(rem, t.b)
	eq := func(a, b presburger.Lin) *presburger.Formula { return presburger.EqF(a.Add(b, -1)) }
	out := []*presburger.Formula{eq(q, x.arith(t.o, qa, qb))}
	if n, w := k.Int64(); w && n == 2 {
		one, zero := presburger.Const(1), presburger.Const(0)
		same, both := eq(ra, rb), eq(ra.Add(rb, 1), presburger.Const(2))
		is := map[Op]*presburger.Formula{OXor: presburger.Not(same), OAnd: both, OOr: presburger.Not(eq(ra.Add(rb, 1), zero))}[t.o]
		out = append(out, presburger.Or(presburger.And(is, eq(r, one)), presburger.And(presburger.Not(is), eq(r, zero))))
	} else {
		out = append(out, eq(r, x.arith(t.o, ra, rb)))
	}
	if !floor {
		for i, f := range out {
			out[i] = presburger.Implies(presburger.And(presburger.Ge(t.a), presburger.Ge(t.b)), f)
		}
	}
	return out
}

// PlantBitsOneNumber says nothing of a bit operation's digits (TestABitOperationIsOfItsDigits).
var PlantBitsOneNumber bool

// length is a table's length.
func (x *prover) length(t V) presburger.Lin {
	r := x.lroot(t)
	s := x.def[r]
	if s != nil && x.pureTable(s) {
		r = x.rep(r)
		s = x.def[r]
	}
	if s != nil {
		switch s.Op {
		case OArray:
			return presburger.Const(int64(len(s.Args)))
		case ONew, OTabulate:
			return x.lin(s.Args[0])
		case OConst:
			if s.Lit.Kind == core.KStr {
				return presburger.Const(int64(len(s.Lit.Str)))
			}
		case OKeys:
			return x.length(s.Args[0])
		case ONewMap:
			return presburger.Const(0)
		case OCopyMap:
			return x.length(s.Args[0])
		case OInsert: // a key that is there, or one more
			// AN INSERT ADDS AT MOST ONE KEY: dom(m[k ↦ v]) = dom(m) ∪ {k}, so len(m) <= len(m′) <= len(m) + 1, the law that
			// bounds a map by its inserts (maps.md §6), stated here alone (readers-2026-12-10: the target's `insert` stated it
			// too, and nothing read that copy but what this decides). PlantInsertUnbounded drops the upper end.
			// A REMOVAL TAKES AT MOST ONE: dom(m[k ↦ ⊥]) = dom(m) ∖ {k}, so len(m) − 1 <= len(m′) <= len(m). PlantRemoveKeepsLength
			// says it takes none.
			n := fmt.Sprintf("n%d", r)
			if s.Removes() {
				return x.variable(n, x.home[r], func(l presburger.Lin) []*presburger.Formula {
					d := x.length(s.Args[0]).Add(l, -1)
					if PlantRemoveKeepsLength {
						return []*presburger.Formula{presburger.EqF(d), presburger.Ge(l)}
					}
					return []*presburger.Formula{presburger.Ge(d), presburger.Ge(presburger.Const(1).Add(d, -1)), presburger.Ge(l)}
				})
			}
			return x.variable(n, x.home[r], func(l presburger.Lin) []*presburger.Formula {
				d := l.Add(x.length(s.Args[0]), -1)
				if PlantInsertUnbounded {
					return []*presburger.Formula{presburger.Ge(d), presburger.Ge(l)}
				}
				return []*presburger.Formula{presburger.Ge(d), presburger.Ge(presburger.Const(1).Add(d, -1)), presburger.Ge(l)}
			})
		case ORestrict:
			if len(s.Args) == 3 {
				return x.lin(s.Args[2]).Add(x.lin(s.Args[1]), -1)
			}
		case OIndex:
			if l, ok := x.lengthOfElement(s); ok {
				return l
			}
			// A TABLE AT ONE INDEX IS ONE VALUE (congruence; the book's finding 324): a table is a function and a value, t(i) = t(i), so every read of a row of one
			// table at one index has one length, a function of the table and the index. Each read had its own, and `len(g[0]) > 0 && …` said nothing of the arm's
			// g[0], refused where `top = g[0]; if len(top) > 0 { top[0] }` was proven. A buffer is written between two reads, and keeps a length a read. PlantRowLengthsApart.
			if len(s.Args) == 2 && strings.HasPrefix(x.f.Types[s.Args[0]], "array ") && !PlantRowLengthsApart {
				f := x.fact(r)
				return x.compound("n"+x.valueName(r), []presburger.Lin{x.length(s.Args[0]), x.lin(s.Args[1])}, func(l presburger.Lin) []*presburger.Formula {
					out := []*presburger.Formula{presburger.Ge(l)}
					if f.hasLn {
						out = append(out, ofTable(f.ln, l)...)
					}
					return out
				})
			}
		case OZero:
			if PlantUnchosenSaid && isTable(x.f.Types[r]) {
				return presburger.Const(0)
			}
			if !PlantUnchosenSaid {
				return x.variable(fmt.Sprintf("n%d", r), x.home[r], func(l presburger.Lin) []*presburger.Formula { return []*presburger.Formula{presburger.Ge(l)} })
			}
		}
	}
	n := fmt.Sprintf("n%d", r)
	l := x.variable(n, x.home[r], func(l presburger.Lin) []*presburger.Formula {
		out := []*presburger.Formula{presburger.Ge(l)}
		if f := x.fact(r); f.hasLn {
			out = append(out, ofTable(f.ln, l)...)
		}
		return out
	})
	x.vars[n].v = -1
	x.ofTwins(n, r, func(f fact) []*presburger.Formula {
		if !f.hasLn {
			return nil
		}
		return ofTable(f.ln, l)
	})
	if s != nil && (s.Op == OIf || s.Op == OLoop) {
		x.vars[n].s = s
	}
	return l
}

// innerRange is what is known of t(i)(j) in a claim, e the read whole: the range of t's innermost integers.
func (x *prover) innerRange(e *Expr, args []V, l presburger.Lin) []*presburger.Formula {
	n := 0
	for ; e.K == EAt; e = e.L {
		n++
	}
	if e.K != EArg {
		return nil
	}
	v := args[e.I]
	ty, k := x.f.Types[v], 0
	for el := ElemOf(x.tg, unbuffer(ty)); el != ""; el = ElemOf(x.tg, unbuffer(el)) {
		k++
	}
	if f := x.fact(v); n == k && holdsTables(x.tg, x.f, v) && f.hasEl && !f.el.bot {
		return ofTable(f.el, l)
	}
	return nil
}

// lengthOfElement is len(t[i]) of a table of tables made here: len((λk. e)(i)) is len(e) at k = i, and of a literal whose tables are of one
// length, that length (nested-2026-12-12). PlantInnerLengthUnread leaves it a length of which nothing is known.
func (x *prover) lengthOfElement(s *Stmt) (presburger.Lin, bool) {
	return x.lengthAt(s.Args[0], x.lin(s.Args[1]))
}

func (x *prover) lengthAt(t V, i presburger.Lin) (presburger.Lin, bool) {
	d := x.def[x.rep(t)]
	if d == nil || PlantInnerLengthUnread || !holdsTables(x.tg, x.f, t) {
		return presburger.Lin{}, false
	}
	switch d.Op {
	case OTabulate:
		if b := d.Sub[0]; b.T == TYield && len(b.Args) == 1 {
			return x.instance(x.length(b.Args[0]), b, i)
		}
	case OArray:
		// A LITERAL TABLE'S ENTRY IS THE ONE WRITTEN THERE, and its length that one's: t(i) = aᵢ, so len(t(i)) = len(aᵢ), whatever is known of it. Only lengths
		// that are one number were read, and `array { k, k }` said nothing of its rows where `array { k : i ∈ 0..1 }` did (golib-crypto-2026-12-22).
		var ls []presburger.Lin
		same := true
		for j, a := range d.Args {
			ls = append(ls, x.length(a))
			_, known := number(ls[j])
			same = same && ls[j].String() == ls[0].String() && (known || !PlantEntrysLengthANumber)
		}
		if same && len(ls) > 0 {
			return ls[0], true
		}
		if len(ls) == 0 || len(ls) > 8 || PlantEntrysLengthANumber {
			return presburger.Lin{}, false
		}
		if k, isK := number(i); isK && k.IsInt64() && k.Sign() >= 0 && k.Int64() < int64(len(ls)) {
			return ls[k.Int64()], true
		}
		return x.compound(fmt.Sprintf("n%d[%s]", x.rep(t), i), append([]presburger.Lin{i}, ls...), func(l presburger.Lin) []*presburger.Formula {
			in := []*presburger.Formula{presburger.Ge(presburger.Const(-1).Add(i, -1)), presburger.Ge(i.Add(presburger.Const(int64(len(ls))), -1))} // of an index it has none, nothing
			for j, a := range ls {
				in = append(in, presburger.And(presburger.EqF(i.Add(presburger.Const(int64(j)), -1)), presburger.EqF(l.Add(a, -1))))
			}
			return []*presburger.Formula{presburger.Ge(l), presburger.Or(in...)}
		}), true
	}
	return presburger.Lin{}, false
}

// PlantEntrysLengthANumber reads a literal's entries' length where it is one number alone, as before (TestALiteralsRowsAreTheOnesWritten).
var PlantEntrysLengthANumber bool

// PlantInnerLengthUnread leaves the length of a table a table holds unknown (TestATableOfTablesKeepsItsCellsRange).
var PlantInnerLengthUnread bool

// read is t[i], one variable for each version of t and each index written alike.
func (x *prover) read(t V, i presburger.Lin) presburger.Lin {
	t = x.rep(t)
	n := fmt.Sprintf("e%d[%s]", t, i)
	if _, ok := x.reads[n]; !ok {
		x.reads[n] = &read{name: n, t: t, i: i}
		x.at[n] = len(x.order)
		x.order = append(x.order, n)
	}
	defer func() { // what its elements are is known where it is, and of constants everywhere: another table of these may stand for this one, in an arm not taken
		if x.vars[n].home = x.home[t]; x.ofConstants(t) && !PlantConstantsKnownWhereMade {
			x.vars[n].home = nil
		}
		x.ofTwins(n, t, func(f fact) []*presburger.Formula {
			if !f.hasEl || f.el.bot {
				return nil
			}
			return x.entryIn(f.el, t, i, presburger.Var(n))
		})
	}()
	return x.compound(n, []presburger.Lin{i}, func(l presburger.Lin) []*presburger.Formula {
		if isBits(x.f.Types[t]) {
			return []*presburger.Formula{presburger.Ge(l), presburger.Ge(presburger.Const(1).Add(l, -1))}
		}
		// what is known of the whole table, of its column and of the constants at such places is said as one: each a bound, the least of them what they say together. Said apart they were
		// twice the premises, and a claim that fits a limit did not (constplace-2026-12-28)
		among, said := x.amongConstants(t, i)
		if e := x.fact(t); e.hasEl && !e.el.bot {
			if !said {
				among, said = ivTop, true
			}
			among = meetIV(among, e.el)
			w := x.width(t)
			if w == 0 { // a table's, of as many as are known
				w = len(e.cols.list())
			}
			if c, ok := e.columnAt(i, w); ok {
				among = meetIV(among, c)
			}
		}
		if !said {
			return nil
		}
		return x.entryIn(among, t, i, l)
	})
}

// entryIn says that l, which t holds at i, is in a range known of t's entries.
//
// A TABLE HAS NO ENTRY PAST ITS END, and a question may speak of one: an instance of a ∀ at an index of another table's. What is said of it there must have a model, and all that is said has one, in which each table goes on
// for ever with 0: a frame, t'[i] = t[i] where nothing was stored, is 0 = 0, a new table's zeros are zeros, and a range that has 0 in it holds. One that has not is said of the entries alone. Said everywhere it stood beside
// `t[i] = 0 of the table this one was filled from`, no i was past the end, and from that anything follows: every letter of any text was below 128 (wholefill-2026-12-29).
func (x *prover) entryIn(among iv, t V, i, l presburger.Lin) []*presburger.Formula {
	all := joinIV(among, exactIV(0))
	if all == among || among.bot || PlantRangePastItsEnd {
		return ofTable(among, l)
	}
	in := presburger.And(ofTable(among, l)...)
	return append(ofTable(all, l), presburger.Or(presburger.Ge(i.Scale(-1).Add(presburger.Const(1), -1)), presburger.Ge(i.Add(x.length(t), -1)), in))
}

// PlantRangePastItsEnd says it at every index (TestARangeIsOfATablesEntries).
var PlantRangePastItsEnd bool

// PlantArmsOperandAnywhere takes that set whether the arm was come to or not. PlantArmsOperandUnranged leaves out the set of a value made in an arm the question is not in (TestAHostsConstantsInAnOr).
var PlantArmsOperandUnranged, PlantArmsOperandAnywhere bool

// PlantTruthArmsForgotten keeps of a truth value's choice its value alone (TestWhatAnArmShowedIsKnown).
var PlantTruthArmsForgotten bool

// statesAll says an arm of a choice states something of every element.
func (x *prover) statesAll(s *Stmt) bool {
	found := false
	var of func(r *Region)
	of = func(r *Region) {
		for _, f := range x.facts[r] {
			if f.p != nil && f.p.p != nil {
				var all func(p *Prop) bool
				all = func(p *Prop) bool {
					if p.K == PForall || p.K == PExists {
						return true
					}
					for _, q := range p.Subs {
						if all(q) {
							return true
						}
					}
					return false
				}
				found = found || all(f.p.p)
			}
		}
	}
	for _, r := range s.Sub {
		of(r)
	}
	return found
}

// truthOf is a truth value as a formula.
func (x *prover) truthOf(v V) *presburger.Formula { return x.truth(v, 0) }

func (x *prover) truth(v V, depth int) *presburger.Formula {
	v = x.rep(v)
	s := x.def[v]
	if s != nil {
		switch s.Op {
		case OConst:
			if s.Lit.Kind == core.KBool {
				if s.Lit.IsTrue() {
					return presburger.And()
				}
				return presburger.Or()
			}
		case OEq, ONe, OLt, OLe, OGt, OGe:
			if isZ(x.f.Types[s.Args[0]]) && isZ(x.f.Types[s.Args[1]]) {
				return compare(relName(s.Op), x.lin(s.Args[0]), x.lin(s.Args[1]))
			}
			if x.bothReal(s.Args[0], s.Args[1]) {
				return compare(relName(s.Op), x.onLine(s.Args[0]), x.onLine(s.Args[1]))
			}
			if x.f.Types[s.Args[0]] == "bool" && (s.Op == OEq || s.Op == ONe) && depth < 6 {
				e := presburger.Iff(x.truth(s.Args[0], depth+1), x.truth(s.Args[1], depth+1))
				if s.Op == ONe {
					e = presburger.Not(e)
				}
				return e
			}
			if s.Op == OEq || s.Op == ONe {
				if f, ok := x.emptyEq(s.Args[0], s.Args[1]); ok {
					if s.Op == ONe {
						f = presburger.Not(f)
					}
					return f
				}
				p := presburger.Prop("eq(" + x.names(s.Args) + ")")
				if isText(x.f.Types[s.Args[0]]) && isText(x.f.Types[s.Args[1]]) {
					p = compare("eq", x.lin(s.Args[0]), x.lin(s.Args[1]))
				}
				if s.Op == ONe {
					return presburger.Not(p)
				}
				return p
			}
		case OIf:
			if depth < 8 && x.f.Types[v] == "bool" {
				k := x.nth[v]
				c := x.truth(s.Args[0], depth+1)
				arm := func(r *Region) (*presburger.Formula, bool) {
					if r.T != TYield {
						return presburger.Or(), r.T != TBranch
					}
					return x.truth(r.Args[k], depth+1), true
				}
				a, ok1 := arm(s.Sub[0])
				b, ok2 := arm(s.Sub[1])
				if ok1 && ok2 {
					f := presburger.Or(presburger.And(c, a), presburger.And(presburger.Not(c), b))
					// WHAT AN ARM SHOWED IS KNOWN WHERE ITS ANSWER IS (the strongest postcondition of a choice, (c ∧ Q₁) ∨ (¬c ∧ Q₂)): a number's or a table's choice brings
					// its arms' facts with it (joined), and a truth value's brought its value alone, so `if n != m { false } else { …; assert ∀ …; k == n }` gave what was asserted
					// to nothing after it (permutation-2026-12-13). Asked where an arm states a ∀, which no fact outside it gives again. PlantTruthArmsForgotten.
					if x.statesAll(s) && !PlantTruthArmsForgotten {
						name := fmt.Sprintf("choice%d", s.Res[0])
						if x.choices == nil {
							x.choices = map[string]*Stmt{}
						}
						x.choices[name] = s
						return presburger.And(f, presburger.Prop(name)) // asserted where it is met (query.add)
					}
					return f
				}
			}
		case OCall:
			// THE TARGET'S Δ AT STRINGS IS THE EQUATION IT REALIZES (ADR 0186): `s == ""` staged as `go.eq-string(s, "")` was a
			// proposition of its own, so a guard `if s != "" { g(s) }` gave g's `where s != ""` nothing, and the program was
			// refused (emitstaged-2026-12-06). Read as `=`, it is ¬nonempty(s) where a side is "", as the claim's is.
			// PlantDiagonalCallOpaque.
			if n, _ := x.tg.Diagonal("string"); s.Name == n && len(s.Args) == 2 && len(s.Res) == 1 && !PlantDiagonalCallOpaque {
				if f, ok := x.emptyEq(s.Args[0], s.Args[1]); ok {
					return f
				}
				if isText(x.f.Types[s.Args[0]]) && isText(x.f.Types[s.Args[1]]) {
					return compare("eq", x.lin(s.Args[0]), x.lin(s.Args[1]))
				}
				return presburger.Prop("eq(" + x.names(s.Args) + ")")
			}
			// AND AT TRUTH VALUES IT IS THAT BOTH HOLD OR NEITHER DOES, so `u == v` and `v == u` are one, and one of them with `u` gives `v`. A proposition of its own, an order by a truth value and a text was not
			// known to turn round (comparing-2026-12-30). PlantTruthsEqualOpaque.
			if n, _ := x.tg.Diagonal("bool"); n != "" && s.Name == n && len(s.Args) == 2 && len(s.Res) == 1 && !PlantTruthsEqualOpaque {
				a, b := x.truth(s.Args[0], depth+1), x.truth(s.Args[1], depth+1)
				return presburger.Or(presburger.And(a, b), presburger.And(presburger.Not(a), presburger.Not(b)))
			}
			if len(s.Res) == 1 && x.tg.Prims.At(s.Name).Pure {
				if s.Name == "!" || s.Name == "not" {
					return presburger.Not(x.truth(s.Args[0], depth+1))
				}
				if strName[s.Name] && len(s.Args) == 1 {
					return x.strPred(s.Name, s.Args[0], 0)
				}
				if x.givenTruth(s.Name) {
					return compare("eq", x.lin(v), presburger.Const(1))
				}
				defer x.readAs(s.Res[0])()
				name := "s" + s.Name + "(" + x.names(s.Args) + ")"
				if h := x.home[s.Res[0]]; h != nil && !slices.Contains(x.answers[name], h) {
					if x.answers == nil {
						x.answers = map[string][]*Region{}
					}
					x.answers[name] = append(x.answers[name], h)
				}
				return presburger.Prop(name)
			}
		case OIndex:
			return x.bitAt(s.Args[0], x.lin(s.Args[1]))
		}
	}
	if n := x.congruent(v); n != "" {
		return presburger.Prop(n)
	}
	return presburger.Prop(fmt.Sprintf("b%d", v))
}

// A TABLE OF TRUTH VALUES IS ONE OF 0 AND 1, its characteristic function: t[i] is t(i) ≥ 1, a read as a number's is. Named by its text, a truth value read was no read, so no
// ∀ was asked at its index and no two indices that are equal gave one value: `var b := array { k < 3 : … }` was not known equal to its rule (truthtable-2026-12-22).
// PlantTruthReadOpaque.
func (x *prover) bitAt(t V, i presburger.Lin) *presburger.Formula {
	if PlantTruthReadOpaque || !isBits(x.f.Types[x.rep(t)]) {
		return presburger.Prop(fmt.Sprintf("e%d[%s]", x.rep(t), i))
	}
	return presburger.Ge(x.read(t, i).Add(presburger.Const(1), -1))
}

// PlantTruthsEqualOpaque knows nothing of what the target's equality of two truth values answers, as before (TestATableOfPricesIsSorted).
var PlantTruthsEqualOpaque bool

// PlantTruthReadOpaque names a truth value read from a table by its text, as before (TestATableOfTruthValuesIsRead).
var PlantTruthReadOpaque bool

// PlantTruthOfAnyIndex says a rule's truth value at its own index of whichever is read, so any two are one (TestTheSearchFindsAFalseClaim).
var PlantTruthOfAnyIndex bool

// isBits is whether a type is a table's of truth values.
func isBits(t string) bool { return isTable(t) && elemOf(t) == "bool" }

func relName(o Op) string {
	return map[Op]string{OEq: "eq", ONe: "ne", OLt: "lt", OLe: "le", OGt: "gt", OGe: "ge"}[o]
}

func compare(rel string, a, b presburger.Lin) *presburger.Formula {
	one := presburger.Const(1)
	switch rel {
	case "lt":
		return presburger.Ge(b.Add(a, -1).Add(one, -1))
	case "le":
		return presburger.Ge(b.Add(a, -1))
	case "gt":
		return presburger.Ge(a.Add(b, -1).Add(one, -1))
	case "ge":
		return presburger.Ge(a.Add(b, -1))
	case "eq":
		return presburger.EqF(a.Add(b, -1))
	}
	return presburger.Not(presburger.EqF(a.Add(b, -1))) // a ≠ b is ¬(a = b), Presburger's one rule for it
}

// say collects what a region says: its condition, its π's, and its claims.
func (x *prover) say(r *Region) {
	var out []fct
	add := func(at int, hard bool, f *presburger.Formula) { out = append(out, fct{f: f, at: at, hard: hard}) }
	for _, p := range r.Pis {
		var l presburger.Lin
		switch {
		case p.Len:
			l = x.length(p.Of)
		case isZ(x.f.Types[p.Of]):
			l = x.lin(p.Of)
			for _, f := range boundsOf(x.fact(p.V).v, l) {
				add(-1, false, f)
			}
		default:
			continue
		}
		if p.Other < 0 || !isZ(x.f.Types[p.Other]) {
			continue
		}
		add(-1, p.Rel == "ne", compare(p.Rel, l, x.lin(p.Other)))
	}
	g := x.up[r]
	if g.sense != 0 {
		c := x.truthOf(g.cond)
		if g.sense < 0 {
			c = presburger.Not(c)
		}
		out = append(out, fct{f: c, at: -1, hard: true, cond: true})
	}
	if g.s != nil && g.s.Op == OTabulate && len(r.Params) == 1 {
		i := x.lin(r.Params[0])
		add(-1, false, presburger.Ge(i))
		add(-1, false, compare("lt", i, x.lin(g.s.Args[0])))
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			if !isZ(x.f.Types[v]) {
				continue
			}
			switch s.Op {
			case OMul, ODiv, ORem, OMod, OAnd, OOr, OXor, OShl, OShr, OIndex, OCall, OIf, OLoop, OCellGet:
				for _, f := range boundsOf(x.fact(v).v, x.lin(v)) {
					add(i, false, f)
				}
			}
		}
		switch {
		case s.Op == ORequire && s.Claim != nil && s.Claim.Asked && !PlantQuestionBelieved:
		case s.Op == ORequire && s.Claim != nil && s.Claim.P.K == PTrue && !PlantMarkIsAFact: // it says nothing, as the mark of a definition's place does (outline.go)
		case s.Op == ORequire && s.Claim != nil:
			p := miniscope(s.Claim.P)
			out = append(out, fct{at: i, p: &stated{p: p, args: s.Args, state: x.point(r, i)}, hard: !conjunctive(p), said: s.Claim.Assumed})
		case s.Op == ORequire || s.Op == OAssume:
			if len(s.Args) == 1 && x.f.Types[s.Args[0]] == "bool" {
				add(i, true, x.truthOf(s.Args[0]))
			}
		case s.Op == OThe:
			if lo, hi, ok := core.RangeEnds(s.Type); ok && isZ(x.f.Types[s.Res[0]]) {
				l := x.lin(s.Args[0])
				if lo != nil {
					add(i, false, presburger.Ge(l.Add(presburger.ConstBig(lo), -1)))
				}
				if hi != nil {
					add(i, false, presburger.Ge(presburger.ConstBig(hi).Add(l, -1)))
				}
			}
		}
	}
	x.facts[r] = out
}

func conjunctive(p *Prop) bool {
	switch p.K {
	case PCmp:
		return p.Rel != "ne" && flatTerm(p.L) && flatTerm(p.R)
	case PAnd:
		for _, s := range p.Subs {
			if !conjunctive(s) {
				return false
			}
		}
		return true
	}
	return false
}

func flatTerm(e *Expr) bool {
	if e == nil {
		return true
	}
	switch e.K {
	case EConst, EArg, ELen:
		return true
	case EAdd, ESub:
		return flatTerm(e.L) && flatTerm(e.R)
	case EMul:
		return e.L.K == EConst && flatTerm(e.R) || e.R.K == EConst && flatTerm(e.L)
	}
	return false
}

// step is a point: in r, before the statement at.
type step struct {
	r  *Region
	at int
}

// way is the points from (r, at) up to the region top, outermost last.
func (x *prover) way(r *Region, at int, top *Region) []step {
	var out []step
	for r != nil {
		out = append(out, step{r, at})
		if r == top {
			break
		}
		g, ok := x.up[r]
		if !ok {
			break
		}
		r, at = g.in, g.at
	}
	return out
}

// query is one decision's: the hypotheses, the variables they are of, and where the point is.
type query struct {
	times int                   // the equations multiplied (spec.go)
	met   int                   // the terms its quotients were asked at (galoisAt)
	goals []*presburger.Formula // what is to be refuted
	prods []string              // the products the goals are of, and those the quotients' law brought (grows)
	x     *prover
	way   map[*Region]int
	known *known.Set
	seen  map[string]bool
	todo  []string
	used  map[*Region][]bool
	hard  bool
	last  bool            // the last attempt
	bare  bool            // of a claim of no value, `0 != 0`, which holds where no run comes: what is known at the head of each region on the way is of it (TestATableOfNoEntriesOwesNothing)
	whole bool            // a law is asked where a whole side of it stands, and nowhere else (lawmatch.go)
	made  map[string]bool // the applications a law's instances alone are of (lawmatch.go)
	lawed bool            // a law is among what is asked, so that fewer facts may do
	ofAll bool            // of a claim that says something of every element
	n     int
	cands map[*cand]bool
	arms  []*Region // the arms of truth values' choices whose statements are asked (stated)
	early []sym
	round int
	read  map[string]bool // the axioms added
	off   map[*cand]bool
	depth int
	// lawsOf is what is known of a function for every argument, where the point is (rank.go)
	lawsOf map[string][]*stated
}

func (x *prover) query(way []step, hard bool) *query {
	q := &query{x: x, way: map[*Region]int{}, seen: map[string]bool{}, used: map[*Region][]bool{}, hard: hard, cands: map[*cand]bool{}, read: map[string]bool{}}
	var at []known.Point
	for _, s := range way {
		q.way[s.r] = s.at
		at = append(at, x.place[s.r].Past(s.at))
	}
	q.known = known.At(at)
	return q
}

// add takes a fact, where it holds, and the variables it is of. Nothing else adds to what a question knows but what it supposes.
func (q *query) add(x known.Fact) {
	if f, ok := q.known.Add(x); ok {
		q.sees(f)
	}
}

// suppose takes what is to be refuted.
func (q *query) suppose(f *presburger.Formula) {
	q.goals = append(q.goals, f)
	q.known.Suppose(f)
	q.sees(f)
}

// madeAt is the point past which a value is.
func (x *prover) madeAt(v V) (known.Point, bool) {
	p := x.place[x.home[v]]
	if p == nil {
		return known.Point{}, false
	}
	if i, ok := x.pos[v]; ok && !PlantLaterKnown {
		return p.Past(i), true
	}
	return p.Head(), true // a parameter, or a name an arm gives
}

// PlantLaterKnown has what a statement makes known from its region's head, before the statement too. Three faults of what is made later, each once accepted, are refused by this alone (known-2026-12-14), so each is planted with it to be seen (TestAnInvariantIsOfWhatIsMadeBefore, TestALentBufferIsWrittenByItsCall, TestRecordFactsStaged).
var PlantLaterKnown bool

// of is f known of value v, where v is made; a value of no region is anyone's.
func (x *prover) of(v V, f *presburger.Formula) known.Fact {
	if p, ok := x.madeAt(v); ok {
		return known.Said(p, f)
	}
	return known.Always(f)
}

// sees takes the variables a formula is of.
func (q *query) sees(f *presburger.Formula) {
	for _, v := range q.x.symbols(f) {
		q.see(v)
	}
	for _, name := range q.x.named(f) {
		if s := q.x.choices[name]; s != nil && !q.seen[name] {
			q.seen[name] = true
			q.add(known.Always(presburger.Prop(name))) // a name for the choice, defined where it was come to (joined)
			// for a claim, and no candidate of the invariants' search, a bound of one value asked by the thousand (freq took six times as long to compile); and for a claim of
			// one element at the last attempt alone
			if q.hard && !q.x.quick && (q.last || q.ofAll) && !q.x.inside[s] && !q.withinLoop(s) {
				q.joined(s)
			}
		}
		// A TRUTH VALUE A CALL OF AN ARM ANSWERS has no variable to be seen by, so what its call promises was not found: `Value.Kind(v) == 2 && Value.CanInterface(v)` gave
		// nothing of CanInterface's `ensure`, where the two the other way round did (refl's report, boolpromise-2026-12-23). PlantTruthPromiseUnseen.
		if q.hard && !PlantArmsClaimsForgotten && !PlantTruthPromiseUnseen {
			for _, h := range q.x.answers[name] {
				q.stated(h)
			}
		}
		if s := q.x.boxed[name]; s != nil && !q.seen[name] { // what is said of every element is of the table
			q.seen[name] = true
			for _, a := range s.args {
				if isTable(q.x.f.Types[a]) {
					q.seen[tableMark(q.x.rep(a))] = true
					q.seen["every"+tableMark(q.x.rep(a))] = true
					// AND THE TABLE ITSELF: its length, whose definition is the join or loop that made it, so what each arm knows
					// of its table follows (a schema over a table read nowhere else saw nothing of it). PlantSchemaTableUnseen.
					if !PlantSchemaTableUnseen {
						for _, xc := range q.x.length(a).Terms() {
							v := xc.X
							q.see(v)
						}
					}
				}
			}
		}
	}
}

// PlantArmsChoiceUnread takes nothing of a number's choice made in such an arm, as before (TestWhatASecondOperandChoseIsKnown).
var PlantArmsChoiceUnread bool

// PlantTruthPromiseUnseen leaves out what a call of an arm promises of the truth value it answers, as before (TestWhatASecondOperandSaidIsKnown).
var PlantTruthPromiseUnseen bool

// see takes a variable, and what it is computed of.
func (q *query) see(v string) {
	if q.seen[v] {
		return
	}
	q.seen[v] = true
	q.todo = append(q.todo, v)
	if r := q.x.reads[v]; r != nil {
		q.seen[tableMark(r.t)] = true
	}
	if s, ok := q.x.syms[v]; ok {
		q.seen["F"+s.f] = true
		for _, a := range s.as {
			for _, xc := range a.Terms() {
				w := xc.X
				q.see(w)
			}
		}
	}
}

// A VALUE MADE IN AN ARM THE QUESTION IS NOT IN is named by it where a truth value's choice was read: `m == O_RDONLY || m == O_WRONLY` is `if m == O_RDONLY { true } else { m == O_WRONLY }`, and the second constant is made in the else. Its set was left out,
// so the `||` of two of a host's constants proved nothing, where that of two literals did (stdmerge-2026-12-22). operand takes what is known of a value made in home, under the conditions of the arms from the question's way to it, since an arm is come to exactly
// where its condition held; of truth values' choices alone, another's arms being taken whole (joined).
func (q *query) operand(home *Region, fs []*presburger.Formula) {
	if _, in := q.way[home]; in || home == nil || len(fs) == 0 {
		return
	}
	f := presburger.And(fs...)
	for {
		u := q.x.up[home]
		if u.s == nil || u.s.Op != OIf || len(u.s.Res) != 1 || q.x.f.Types[u.s.Res[0]] != "bool" {
			return
		}
		c := q.x.truthOf(u.cond)
		if u.sense < 0 {
			c = presburger.Not(c)
		}
		if !PlantArmsOperandAnywhere {
			f = presburger.Or(presburger.Not(c), f)
		}
		if _, in := q.way[u.in]; in {
			q.add(known.Said(q.x.place[u.in].Past(u.at), f))
			return
		}
		home = u.in
	}
}

// stated is what is said in such an arm, known as what is known of its values is: the second call of `Rat.Sign(a) != 0 && Rat.Sign(t) != 0` says its answer is t's
// sign, in the arm the `&&` puts it in, and after the `&&` nothing said it (golib-encoding-2026-12-22). PlantArmsClaimsForgotten.
//
// ONLY A PROMISE IS NEW. An obligation of the arm, an index in its table, is proven of what is known, so it says nothing that is not, and it was taken, an implication the procedures split
// on: the proof of the library's sort took 5.2 s where it had taken 1.9 (others-2026-12-23). And a promise is taken where it touches the question, as one on the way to it is.
func (q *query) stated(home *Region) {
	if _, in := q.way[home]; in || home == nil || slices.Contains(q.arms, home) {
		return
	}
	q.arms = append(q.arms, home)
	q.used[home] = make([]bool, len(q.x.facts[home]))
}

// armsFacts takes what is said in those arms and touches the question.
func (q *query) armsFacts() {
	for _, home := range q.arms {
		for i, f := range q.x.facts[home] {
			if f.p == nil || q.used[home][i] || !f.said {
				continue
			}
			if f.f == nil {
				q.x.facts[home][i].f = q.x.taken(f.p)
				f.f = q.x.facts[home][i].f
			}
			if q.touches(f.f) || f.p != nil && q.about(f.p) {
				q.used[home][i] = true
				q.operand(home, []*presburger.Formula{f.f})
			}
		}
	}
}

// PlantArmsClaimsForgotten keeps of an arm's calls their answers' sets alone, as before (TestWhatASecondOperandSaidIsKnown).
var PlantArmsClaimsForgotten bool

// armsChoice is a number's choice made in such an arm, or its loop: `i < 7 && j < w(i)`, w(i) either of two numbers, said nothing after the `&&` of what w(i) is, so a call it guarded was refused, where two nested
// `if`s gave it (andchoice-2026-12-31). PlantArmsChoiceUnread.
func (q *query) armsChoice(s *Stmt) {
	if s == nil || s.Op != OIf && s.Op != OLoop || len(s.Res) == 0 || !q.hard || q.x.quick || q.x.inside[s] || q.withinLoop(s) || PlantArmsChoiceUnread || PlantArmsOperandUnranged {
		return
	}
	q.operand(q.x.home[s.Res[0]], []*presburger.Formula{q.x.joined(s, q.depth)})
}

// spread takes what is known of the variables there are, and of what that is of, as far as n rounds.
func (q *query) spread(n int) {
	for k := 0; k < n; k++ {
		before := q.known.Len()
		sort.Strings(q.todo)
		todo := q.todo
		q.todo = nil
		for _, v := range todo {
			p := q.x.vars[v]
			if p == nil {
				continue
			}
			if !PlantArmsOperandUnranged {
				for _, c := range p.calls {
					q.operand(q.x.home[c], boundsOf(q.x.fact(c).v, presburger.Var(v)))
				}
				if p.home != nil {
					q.operand(p.home, p.sides)
				}
			}
			if q.hard && !PlantArmsClaimsForgotten && !PlantArmsOperandUnranged {
				for _, c := range p.calls {
					q.stated(q.x.home[c])
				}
				q.stated(p.home)
			}
			for _, w := range p.twins {
				if _, in := q.way[w.home]; !in {
					q.operand(w.home, w.sides)
					continue
				}
				for _, f := range w.sides {
					q.add(known.Said(q.x.place[w.home].Head(), f))
				}
			}
			if _, in := q.way[p.home]; !in && p.home != nil {
				q.armsChoice(p.s)
				continue
			}
			side := known.Always
			if h := q.x.place[p.home]; h != nil {
				side = func(f *presburger.Formula) known.Fact { return known.Said(h.Head(), f) }
			}
			for _, f := range p.sides {
				q.add(side(f))
			}
			if q.last {
				for _, f := range p.late {
					q.add(side(f))
				}
			}
			if f := q.x.specEquation(v); f != nil {
				q.add(known.Always(f))
			}
			if f := q.x.lawOf(v); f != nil {
				q.add(known.Always(f))
			}
			if q.hard && q.x.specs[v] != nil {
				q.specTables(v)
			}
			for _, s := range p.ss {
				if _, in := q.way[x_(q, s)]; in && q.hard && !q.x.inside[s] && !q.withinLoop(s) {
					q.joined(s)
				} else if !in {
					q.armsChoice(s)
				}
			}
			if p.s != nil && q.hard && !q.x.inside[p.s] && !q.withinLoop(p.s) {
				q.joined(p.s)
			}
		}
		q.armsFacts()
		for _, r := range q.regions() {
			fs := q.x.facts[r]
			if q.used[r] == nil {
				q.used[r] = make([]bool, len(fs))
			}
			for i, f := range fs {
				if q.used[r][i] || f.at >= q.way[r] || f.hard && !q.hard {
					continue
				}
				if f.f == nil {
					if f.p == nil {
						continue
					}
					g := q.x.taken(f.p)
					fs[i].f = g
					f.f = g
				}
				// A CONDITION ON THE WAY IS TAKEN WHATEVER IT TOUCHES, in the pass that takes joins: `if nw >= 1 { a[0] }` with nw
				// a loop's count says nothing of len(a) until the loop's join relates them, and the join is taken only once nw is
				// seen (reducerdel-2026-12-06 §4c). PlantConditionByTouch takes it only where it touches, as before.
				if q.touches(f.f) || f.p != nil && q.about(f.p) || f.cond && q.hard && !PlantConditionByTouch || (f.at < 0 || q.x.parting) && q.hard && q.bare && !PlantNowhereUnasked {
					q.used[r][i] = true
					q.add(known.Said(q.x.place[r].Past(f.at), f.f))
				}
			}
			if s := q.x.up[r].s; s != nil && s.Op == OLoop {
				for _, c := range q.x.inv[s] {
					if !c.dead && !q.cands[c] && q.touches(c.head) {
						q.cands[c] = true
						q.x.assumes(c)
						q.add(known.Said(q.x.place[r].Head(), c.head))
					}
				}
			}
		}
		if q.known.Len() == before && len(q.todo) == 0 || q.known.Len() > 400 {
			return
		}
	}
}

// withinLoop is whether the point is inside loop s's body. A LOOP'S EXIT relates its results to its variables' last values, and a
// variable is one name for every iteration: read inside the body, where the names are the iteration's, the exit's i >= n met the
// body's i < n, a contradiction from which every candidate was kept, b[j] <= the loop's own result among them, and a claim past
// the word was believed (TestALentBufferIsWrittenByItsCall). Outside the loop the names are its last state's, and the exit is true.
// PlantLoopExitInside.
func (q *query) withinLoop(s *Stmt) bool {
	if s == nil || s.Op != OLoop || len(s.Sub) == 0 || PlantLoopExitInside {
		return false
	}
	_, in := q.way[s.Sub[0]]
	return in
}

// PlantNowhereUnasked asks a claim of no value of nothing (TestATableOfNoEntriesOwesNothing).
var PlantNowhereUnasked bool

// PlantLoopExitInside reads a loop's exit inside its own body (TestALentBufferIsWrittenByItsCall, by the evaluator).
var PlantLoopExitInside bool

// regions is the point's regions, the nearest first.
func (q *query) regions() []*Region {
	var out []*Region
	for r := range q.way {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return q.x.depthOf(out[i]) > q.x.depthOf(out[j]) })
	return out
}

func (x *prover) depthOf(r *Region) int {
	n := 0
	for r != nil {
		g, ok := x.up[r]
		if !ok {
			break
		}
		r = g.in
		n++
	}
	return n
}

func tableMark(t V) string { return fmt.Sprintf("T%d", t) }

// about is whether a claim is of something the decision is of.
func (q *query) about(s *stated) bool {
	x := q.x
	if hasReads(s.p) {
		if q.depth > 0 { // in a join, which is made once for all that ask
			return true
		}
		for _, a := range s.args {
			if isTable(x.f.Types[a]) && q.seen[tableMark(x.rep(a))] {
				return true
			}
		}
		is := false
		s.p.exprs(func(e *Expr) { is = is || e.K == ESym && q.seen["F"+e.X] })
		return is
	}
	return false
}

// PlantSpecPremiseByValue: see touches.
var PlantSpecPremiseByValue bool

// PlantPredicateOfNothing: see touches (TestASetWithAConditionIsGivenToACall).
var PlantPredicateOfNothing bool

// PlantComparisonByValue: see touches (TestAnInductionOverAnOrder).
var PlantComparisonByValue bool

func (q *query) touches(f *presburger.Formula) bool {
	vs := q.x.symbols(f)
	if len(vs) == 0 {
		return true
	}
	for _, v := range vs {
		if q.seen[v] {
			return true
		}
		// WHAT IS SAID OF A SPEC BEARS ON EVERY APPLICATION OF IT: its equation relates one to the next, so left(b, q) == 0 is of the goal left(b - q, q) == 0,
		// whose value is another (sieve). PlantSpecPremiseByValue takes it only where the value is the goal's.
		if s, ok := q.x.syms[v]; ok && q.hard && q.x.specs[v] != nil && q.seen["F"+s.f] && !PlantSpecPremiseByValue {
			return true
		}
		// AND WHAT A COMPARATOR SAYS OF TWO PLACES bears on what it says of one of them and a third: through its rank (rank.go) they are three numbers, and c(0, n - 1) <= 0, with c(n - 1, n) <= 0 beside it, gives
		// c(0, n) <= 0. An induction's hypothesis was not asked of, sharing no value with the goal, where the same fact with a premise it does not need was. PlantComparisonByValue.
		if s, ok := q.x.syms[v]; ok && q.hard && len(s.as) == 2 && q.seen["F"+s.f] && !PlantComparisonByValue {
			if r := q.ranked(s.f); r != nil && r.ok && (q.seen[rankName(s.f, s.as[0])] || q.seen[rankName(s.f, s.as[1])]) {
				return true
			}
		}
		// AND THAT A PREDICATE HOLDS OF y IS OF y, which it is the whole of what is said: `y ∈ S`, S a set the definition is given, for a question of y alone. PlantPredicateOfNothing.
		if s, ok := q.x.syms[v]; ok && q.x.givenTruth(s.f) && !PlantPredicateOfNothing {
			for _, a := range s.as {
				for _, xc := range a.Terms() {
					if q.seen[xc.X] {
						return true
					}
				}
			}
		}
		if r := q.x.reads[v]; r != nil && q.seen["every"+tableMark(r.t)] { // an element of a table something is said of every element of
			return true
		}
		if p := q.x.vars[v]; p != nil {
			for _, w := range p.of {
				if q.seen[w] {
					return true
				}
			}
		}
	}
	return false
}

// NamesKept is how many formulas' symbols are kept, and how many's propositions, before either begins afresh; 0 keeps every one, as before. The tables are keyed by the formula, and each
// attempt at a claim makes its formulas anew, so a table without a bound holds every formula a proof has made, live to its end: 1.5 GB of the card sort's, where the check gives a test's
// process 1.2, and the collector then ran without end, 840 s of 970 (proofmem-2026-12-19). The conversions' table was bounded for this (presburger.MemoBound).
var NamesKept = 1 << 14

// symbols are f's free symbols, f's own and kept with it: a formula is not changed once made, and the decision asks the same hypotheses of every
// goal in turn. Walked anew at each asking, they were three quarters of a refusal of 70 s (quickno-2026-12-12).
func (x *prover) symbols(f *presburger.Formula) []string { // kept for a while: see NamesKept
	if vs, ok := x.syms1[f]; ok {
		return vs
	}
	m := f.Free()
	vs := make([]string, 0, len(m))
	for v := range m {
		vs = append(vs, v)
	}
	sort.Strings(vs)
	if x.syms1 == nil || len(x.syms1) >= NamesKept && NamesKept > 0 {
		x.syms1 = map[*presburger.Formula][]string{}
	}
	x.syms1[f] = vs
	return vs
}

// named are the propositions in f, in its order, kept with it as its symbols are.
func (x *prover) named(f *presburger.Formula) []string {
	if ns, ok := x.names1[f]; ok {
		return ns
	}
	var ns []string
	seen := map[string]bool{}
	var walk func(f *presburger.Formula)
	walk = func(f *presburger.Formula) {
		if f.Name != "" && !seen[f.Name] {
			seen[f.Name] = true
			ns = append(ns, f.Name)
		}
		for _, g := range f.Xs {
			walk(g)
		}
	}
	walk(f)
	if x.names1 == nil || len(x.names1) >= NamesKept && NamesKept > 0 {
		x.names1 = map[*presburger.Formula][]string{}
	}
	x.names1[f] = ns
	return ns
}

// deeper is the depth of what exit r of a choice at depth hands over. A CHAIN IS ONE CHOICE, `a -> …; b -> …; else -> …`, held as choices one in another: an exit that hands on what the choice at its end gave is no deeper. The bound is on
// choices of choices, whose exits multiply, and a chain's are added; counted a depth each, nothing was known of a fifth arm or a later one, and a loop with six operations of a list in a `case` was refused (chains-2026-12-29).
func (x *prover) deeper(r *Region, depth int) int {
	if n := len(r.Stmts); n > 0 && r.Stmts[n-1].Op == OIf && !PlantChainIsDeep && !x.before {
		for _, a := range r.Args {
			if slices.Contains(r.Stmts[n-1].Res, x.rep(a)) {
				return depth
			}
		}
	}
	return depth + 1
}

// PlantChainIsDeep counts each arm of a chain a choice deeper, as before (TestAChainIsOneChoice).
var PlantChainIsDeep bool

// joined is what a conditional's or a loop's results are: one of its exits, each with what holds there.
func (x *prover) joined(s *Stmt, depth int) *presburger.Formula {
	if depth > 4 {
		return presburger.And()
	}
	if x.joins == nil {
		x.joins = map[string]*join_{}
	}
	key := fmt.Sprint(s.Res[0], depth)
	if j, ok := x.joins[key]; ok {
		for c := range j.by {
			x.assumes(c)
		}
		return j.f
	}
	by := x.by
	x.by = map[*cand]bool{}
	x.inside[s] = true
	defer delete(x.inside, s)
	var ds []*presburger.Formula
	term := TYield
	if s.Op == OLoop {
		term = TBreak
	}
	exit := 0
	for j, sub := range s.Sub {
		var walk func(r *Region)
		walk = func(r *Region) {
			if r.T == TBranch {
				walk(r.Then)
				walk(r.Else)
				return
			}
			if r.T != term {
				return
			}
			q := x.query(x.way(r, len(r.Stmts), sub), true)
			q.depth = x.deeper(r, depth)
			end := x.place[r].Past(len(r.Stmts) - 1)
			for k, v := range s.Res {
				if k >= len(r.Args) || x.unchosen(r.Args[k]) {
					continue
				}
				switch {
				case asNumber(x.f.Types[v]):
					q.add(known.Said(end, presburger.EqF(x.atomOf(v).Add(x.lin(r.Args[k]), -1))))
				case isSized(x.f.Types[v]) && x.lroot(v) == v:
					q.add(known.Said(end, presburger.EqF(x.length(v).Add(x.length(r.Args[k]), -1))))
				}
			}
			if s.Op == OIf {
				c := x.truthOf(s.Args[0])
				if j == 1 {
					c = presburger.Not(c)
				}
				q.add(known.Said(x.place[sub].Head(), c))
			}
			for _, st := range x.way(r, len(r.Stmts), sub) {
				if g := x.up[st.r]; g.sense != 0 && st.r != sub {
					c := x.truthOf(g.cond)
					if g.sense < 0 {
						c = presburger.Not(c)
					}
					q.add(known.Said(x.place[st.r].Head(), c))
				}
			}
			q.spread(3)
			ds = append(ds, presburger.And(append(q.known.All(), presburger.Prop(exitName(s, exit)))...))
			exit++
		}
		walk(sub)
	}
	f := presburger.Or(ds...)
	x.joins[key] = &join_{f, x.by}
	for c := range x.by {
		if by != nil {
			by[c] = true
		}
	}
	x.by = by
	return f
}

// atomOf is a join's own result, as a variable.
func (x *prover) atomOf(v V) presburger.Lin {
	if n := x.congruent(v); n != "" {
		return x.lin(v)
	}
	n := fmt.Sprintf("v%d", v)
	l := x.variable(n, x.home[v], func(l presburger.Lin) []*presburger.Formula { return boundsOf(x.fact(v).v, l) })
	x.vars[n].v, x.vars[n].s = v, x.def[v]
	return l
}

// taken is a claim stated before, as a hypothesis: its quantifiers that read a table are kept as schemas.
func (x *prover) taken(b *stated) *presburger.Formula {
	defer x.reading(b.state)()
	return x.formula(b.p, b.no, b.args, nil)
}

// formula is p, or its negation, as a hypothesis: an ∃ its witness, a ∀ over reads a schema behind a proposition, any other ∀
// Presburger's own.
func (x *prover) formula(p *Prop, no bool, args []V, env map[string]presburger.Lin) *presburger.Formula {
	switch p.K {
	case PTrue, PFalse:
		if (p.K == PTrue) != no {
			return presburger.And()
		}
		return presburger.Or()
	case PNot:
		return x.formula(p.Subs[0], !no, args, env)
	case PAnd, POr:
		var fs []*presburger.Formula
		for _, s := range p.Subs {
			fs = append(fs, x.formula(s, no, args, env))
		}
		if (p.K == PAnd) != no {
			return presburger.And(fs...)
		}
		return presburger.Or(fs...)
	case PBool:
		f := x.boolOf(p.L, args, env)
		if no {
			f = presburger.Not(f)
		}
		return f
	case PCmp:
		rel := p.Rel
		if no {
			rel = relNot(rel)
		}
		if f, ok := x.realAtom(p.Rel, p.L, p.R, no, args, env); ok { // a number that is no integer (dgrid.go)
			return f
		}
		return x.atom(rel, p.L, p.R, args, env)
	}
	if p.K == PSet { // a set of numbers is their pass's: what reaches here is not proven
		f := presburger.Prop("set(" + x.exprName(p.L, args, env) + "," + p.X + ")")
		if no {
			f = presburger.Not(f)
		}
		return f
	}
	// WHAT IS KNOWN IN SO MANY WORDS IS KNOWN: a quantified claim is a proposition too, one for one text of the same values, so a claim stated before, or run,
	// proves it again without being taken apart. ∀ n ∀ d ∃ k : b[at(n, k)] == d, known of a board, was not followed by itself
	// (certified-2026-12-12). PlantClaimUnnamed.
	if len(env) == 0 && !PlantClaimUnnamed && hasReads(p) {
		w := presburger.Prop("⊢" + x.worded(p, args))
		if no {
			w = presburger.Not(w)
		}
		return presburger.And(x.quantified(p, no, args, env), w)
	}
	return x.quantified(p, no, args, env)
}

// PlantClaimUnnamed takes every quantified claim apart and names none (TestAClaimKnownIsKnown).
var PlantClaimUnnamed bool

// PlantWordedAsWritten takes x >= 0 and 0 <= x for two sentences (TestAClaimKnownIsKnown).
var PlantWordedAsWritten bool

// worded is a closed formula's text, its values by what they are and its variables by where they are bound.
func (x *prover) worded(p *Prop, args []V) string {
	n := 0
	var of func(p *Prop) *Prop
	of = func(p *Prop) *Prop {
		c := *p
		if (p.Rel == "ge" || p.Rel == "gt") && p.K == PCmp && !PlantWordedAsWritten { // one relation, from one side: a set's ends are said x >= 0 where it is given and 0 <= x where it is written
			c.Rel, c.L, c.R = map[string]string{"ge": "le", "gt": "lt"}[p.Rel], p.R, p.L
		}
		if p.K == PForall || p.K == PExists {
			to := fmt.Sprintf("·%d", n)
			n++
			c.X, c.Subs = to, []*Prop{renameVar(p.Subs[0], p.X, to), renameVar(p.Subs[1], p.X, to)}
		}
		for i, s := range c.Subs {
			if i == 0 {
				c.Subs = append([]*Prop(nil), c.Subs...)
			}
			c.Subs[i] = of(s)
		}
		return &c
	}
	text := of(p).Show(func(i int) string { return x.valueName(args[i]) })
	// AND WHEN IT IS READ, where a call written in it gives an object of the host's: `t[i] <= size(all())` says one thing before the host's list is emptied and another after, in the same words. A value of the program's has its state in its name
	// (valueName); such a call has it where the claim is taken apart (exprName), and the words had none: what a call had promised of every element was known still after another call undid it (setofvalues-2026-12-30). PlantWordsTimeless.
	if !PlantWordsTimeless {
		p.exprs(func(e *Expr) {
			if e.K == ESym {
				text += x.madeHere(e)
			}
		})
	}
	return text
}

// PlantWordsTimeless knows a quantified claim by its words alone, whatever has changed what it speaks of (TestAClaimOverATableIsOfWhenItIsRead).
var PlantWordsTimeless bool

// madeHere is what the name of a call written in a claim is followed by: the state of the object it gives, and nothing where it gives none or is the logic's own, of what never changes.
func (x *prover) madeHere(e *Expr) string {
	h, ok := x.tg.Prims.Get(e.X)
	if e.Spec != nil || !ok || h.Spec || !h.Pure || !x.tg.Object(h.Result) || PlantObjectsTimeless || PlantAskedWithoutState {
		return ""
	}
	return x.stateHere(h)
}

// quantified is formula of ∀ or ∃.
func (x *prover) quantified(p *Prop, no bool, args []V, env map[string]presburger.Lin) *presburger.Formula {
	if q := x.unnamedIn(p, args); q != nil {
		return x.formula(q, no, args, env)
	}
	all := (p.K == PForall) != no
	if !all {
		// ONE WITNESS OF ONE SENTENCE: that a law fails is said again at each unfolding of a fold over its operation, and each time with elements of its own, which were terms to match the law at (setofvalues-2026-12-30).
		// Where ∃ x : φ is so, one x serves every place that says it. PlantWitnessEach.
		key := ""
		if !PlantWitnessEach {
			key = fmt.Sprint(no, " ", x.worded(p, args))
			var ns []string
			for n, l := range env {
				ns = append(ns, n+"="+l.String())
			}
			sort.Strings(ns)
			key += " | " + strings.Join(ns, " ")
		}
		k, had := x.witnessOf[key]
		if !had || key == "" {
			k = x.newVar(nil)
			x.skolems = append(x.skolems, k)
			if key != "" {
				if x.witnessOf == nil {
					x.witnessOf = map[string]string{}
				}
				x.witnessOf[key] = k
			}
		}
		w := presburger.Var(k)
		e := extend(env, p.X, w)
		// ∃x. D ∧ B, or ¬∀x. D ⇒ B = ∃x. D ∧ ¬B
		return presburger.And(x.formula(p.Subs[0], false, args, e), x.formula(p.Subs[1], no, args, e))
	}
	if !hasReads(p) && len(env) == 0 || !hasReads(p) && groundEnv(env) {
		x.fresh++
		bv := fmt.Sprintf("x%d", x.fresh)
		e := extend(env, p.X, presburger.Var(bv))
		d := x.native(p.Subs[0], args, e)
		b := x.native(p.Subs[1], args, e)
		if no {
			b = presburger.Not(b)
		}
		if f, ok := x.bound(p, true, no, bv, d, b, args, env); ok {
			return f
		}
		out := []*presburger.Formula{presburger.Forall(bv, presburger.Implies(d, b))}
		for _, w := range x.witnesses(p, args) { // its instances, which it implies
			e := extend(env, p.X, w)
			b := x.native(p.Subs[1], args, e)
			if no {
				b = presburger.Not(b)
			}
			out = append(out, presburger.Implies(x.native(p.Subs[0], args, e), b))
		}
		return presburger.And(out...)
	}
	// ONE SENTENCE IS TAKEN APART ONCE. An operation's laws are known of a theorem's header, and again of every use of itself, which had to be given them: each was a schema of its own, with its own instances of
	// the same terms, and two of them filled what a round may hold before the one instance that was needed (setofvalues-2026-12-30). What two of one text say is one thing, as `⊢` is. PlantClaimTakenTwice.
	key := ""
	if len(env) == 0 && !PlantClaimTakenTwice && !PlantClaimUnnamed {
		key = fmt.Sprint(no, x.ofGoal, " ", x.worded(p, args))
		if !PlantTablesByWords { // and one of the tables it reads: two made alike have one name, and each its own reads, by which it is asked (matching)
			p.exprs(func(e *Expr) {
				if e.K == EArg {
					key += fmt.Sprintf(" v%d", x.rep(args[e.I]))
				}
			})
		}
		if s := x.apartOf[key]; s != nil {
			return presburger.Prop(s.proxy)
		}
	}
	x.fresh++
	proxy := fmt.Sprintf("∀%d", x.fresh)
	s := &schema{proxy: proxy, mark: "?" + proxy, x: p.X, dom: p.Subs[0], body: p.Subs[1], neg: no, goal: x.ofGoal, args: args, env: env, done: map[string]bool{}, state: x.now}
	x.sch = append(x.sch, s)
	if x.boxed == nil {
		x.boxed = map[string]*schema{}
	}
	x.boxed[s.proxy] = s
	if key != "" {
		if x.apartOf == nil {
			x.apartOf = map[string]*schema{}
		}
		x.apartOf[key] = s
	}
	return presburger.Prop(s.proxy)
}

// PlantWitnessEach gives a sentence said twice two witnesses, as before (TestALawKnownTwiceIsOneLaw).
var PlantWitnessEach bool

// PlantTablesByWords takes two sentences of two tables made alike for one, which is asked at the reads of the first alone (TestStringsAreInOrder).
var PlantTablesByWords bool

// PlantClaimTakenTwice takes a sentence known twice apart twice, as before (TestALawKnownTwiceIsOneLaw).
var PlantClaimTakenTwice bool

// unnamedIn is a quantifier over lo..hi whose body does not name its variable, without it: ∀ x ∈ lo..hi : φ is lo ≤ hi ⇒ φ, and ∃ is lo ≤ hi ∧ φ. nil for any other. "Nothing was found" is
// such a sentence, ∀ k ∈ 0..i - 1 : r is not 'none, and left a quantifier it is one the quick decision does not read: the greatest of a table was proven alone and not beside a sum. Over ℤ
// alone: between two doubles there may be none. PlantIdleQuantifier.
func (x *prover) unnamedIn(p *Prop, args []V) *Prop {
	if PlantIdleQuantifier || len(p.Subs) != 2 || p.Subs[0].K != PAnd || len(p.Subs[0].Subs) != 2 {
		return nil
	}
	named := false
	p.Subs[1].exprs(func(e *Expr) { named = named || e.mentions(p.X) })
	lo, hi := p.Subs[0].Subs[0], p.Subs[0].Subs[1]
	is := func(e *Expr) bool { return e != nil && e.K == EVar && e.X == p.X }
	if named || lo.K != PCmp || hi.K != PCmp || lo.Rel != "le" || hi.Rel != "le" || !is(lo.R) || !is(hi.L) || lo.L.mentions(p.X) || hi.R.mentions(p.X) ||
		x.sortOf(lo.L, args) != sortZ || x.sortOf(hi.R, args) != sortZ {
		return nil
	}
	some := Cmp("le", lo.L, hi.R)
	if PlantIdleOfNone {
		some = True
	}
	if p.K == PForall {
		return Implies(some, p.Subs[1])
	}
	return All(some, p.Subs[1])
}

// PlantIdleQuantifier leaves it a quantifier, as before; PlantIdleOfNone forgets that there may be nothing in lo..hi (TestAQuantifierWhoseVariableIsUnread).
var PlantIdleQuantifier, PlantIdleOfNone bool

func groundEnv(map[string]presburger.Lin) bool { return true }

func extend(env map[string]presburger.Lin, n string, l presburger.Lin) map[string]presburger.Lin {
	out := map[string]presburger.Lin{n: l}
	for k, v := range env {
		if k != n {
			out[k] = v
		}
	}
	return out
}

func relNot(rel string) string {
	return map[string]string{"lt": "ge", "ge": "lt", "gt": "le", "le": "gt", "eq": "ne", "ne": "eq"}[rel]
}

// native is a formula with no read of its own, its quantifiers Presburger's.
func (x *prover) native(p *Prop, args []V, env map[string]presburger.Lin) *presburger.Formula {
	switch p.K {
	case PNot:
		return presburger.Not(x.native(p.Subs[0], args, env))
	case PAnd, POr:
		var fs []*presburger.Formula
		for _, s := range p.Subs {
			fs = append(fs, x.native(s, args, env))
		}
		if p.K == PAnd {
			return presburger.And(fs...)
		}
		return presburger.Or(fs...)
	case PForall, PExists:
		if q := x.unnamedIn(p, args); q != nil {
			return x.native(q, args, env)
		}
		x.fresh++
		bv := fmt.Sprintf("x%d", x.fresh)
		e := extend(env, p.X, presburger.Var(bv))
		d, b := x.native(p.Subs[0], args, e), x.native(p.Subs[1], args, e)
		if f, ok := x.bound(p, p.K == PForall, false, bv, d, b, args, env); ok {
			return f
		}
		if p.K == PForall {
			return presburger.Forall(bv, presburger.Implies(d, b))
		}
		out := []*presburger.Formula{presburger.Exists(bv, presburger.And(d, b))}
		for _, w := range x.witnesses(p, args) {
			e := extend(env, p.X, w)
			out = append(out, presburger.And(x.native(p.Subs[0], args, e), x.native(p.Subs[1], args, e)))
		}
		return presburger.Or(out...)
	case PCmp:
		return x.atom(p.Rel, p.L, p.R, args, env)
	}
	return x.formula(p, false, args, env)
}

// A PRODUCT OF A BOUND VARIABLE IS NO PRESBURGER TERM (randomclaim seed 711629754). A product, a quotient or a remainder is a symbol of its own, named by its operands, and its facts are stated beside the
// question; of a bound variable x, that symbol is one value for every x, so ∀ x ∈ 0..4 : x·y = x read ∀ x : P = x, which is false, and from a false hypothesis anything followed: `∃ i ∈ 0..4 : i · (3 + p) ≠ i`
// was proven of a p ∈ −5..5, false at p = −2. What a formula reads of x through such a symbol it does not say of x.
//
// So a quantifier whose formula does is its instances where its domain has constant ends, at most 32 of them: ∀ their conjunction and ∃ their disjunction, which are it. Elsewhere it is a proposition of its own
// that nothing constrains, beside the instances that are its consequences (∀) or its witnesses (∃): as a hypothesis it says no more than they do, and as a claim it is proven only by them. PlantBoundInProduct.
func (x *prover) bound(p *Prop, all, no bool, bv string, d, b *presburger.Formula, args []V, env map[string]presburger.Lin) (*presburger.Formula, bool) {
	if PlantBoundInProduct || !x.throughCompound(presburger.And(d, b), bv) {
		return nil, false
	}
	inst := func(w presburger.Lin) *presburger.Formula {
		e := extend(env, p.X, w)
		bw := x.native(p.Subs[1], args, e)
		if no {
			bw = presburger.Not(bw)
		}
		dw := x.native(p.Subs[0], args, e)
		if all {
			return presburger.Implies(dw, bw)
		}
		return presburger.And(dw, bw)
	}
	var out []*presburger.Formula
	if lo, hi, ok := constRange(d, bv); ok && new(big.Int).Sub(hi, lo).Cmp(big.NewInt(32)) < 0 {
		for c := new(big.Int).Set(lo); c.Cmp(hi) <= 0; c.Add(c, big.NewInt(1)) {
			out = append(out, inst(presburger.ConstBig(c)))
		}
	} else {
		x.fresh++
		out = append(out, presburger.Prop(fmt.Sprintf("#q%d", x.fresh)))
	}
	// and the instances at the values the program computes it of, which say it of their own products: y == k·k of the k it was made from, where y == c·c of each constant c would need k's every value
	for _, w := range x.witnesses(p, args) {
		out = append(out, inst(w))
	}
	if all {
		return presburger.And(out...), true
	}
	if len(out) == 0 {
		return presburger.Or(presburger.Ge(presburger.Const(-1))), true // an empty domain: ∃ is false
	}
	return presburger.Or(out...), true
}

// PlantBoundInProduct reads a quantifier's product of its variable as a symbol of its own, as before: a false claim was proven (TestTheSearchFindsAFalseClaim).
var PlantBoundInProduct bool

// throughCompound says f reads bv through a symbol computed of it: a product, a quotient, a remainder.
func (x *prover) throughCompound(f *presburger.Formula, bv string) bool {
	found := false
	var walk func(f *presburger.Formula)
	walk = func(f *presburger.Formula) {
		if f == nil || found {
			return
		}
		for _, xc := range f.T.Terms() {
			n := xc.X
			if p := x.vars[n]; p != nil && slices.Contains(p.of, bv) {
				found = true
				return
			}
		}
		for _, s := range f.Xs {
			walk(s)
		}
	}
	walk(f)
	return found
}

// constRange is the constant ends a domain states of bv, each an atom of bv alone with a unit coefficient, in a conjunction.
func constRange(d *presburger.Formula, bv string) (lo, hi *big.Int, ok bool) {
	var walk func(f *presburger.Formula)
	walk = func(f *presburger.Formula) {
		switch f.Kind {
		case presburger.FAnd:
			for _, s := range f.Xs {
				walk(s)
			}
		case presburger.FGe:
			c, only := f.T.Has(bv)
			if !only || f.T.Len() != 1 {
				return
			}
			k := presburger.KOf(f.T)
			switch {
			case c.Big().Cmp(big.NewInt(1)) == 0: // bv + k ≥ 0
				if v := new(big.Int).Neg(k); lo == nil || v.Cmp(lo) > 0 {
					lo = v
				}
			case c.Big().Cmp(big.NewInt(-1)) == 0: // k − bv ≥ 0
				if hi == nil || k.Cmp(hi) < 0 {
					hi = new(big.Int).Set(k)
				}
			}
		}
	}
	walk(d)
	return lo, hi, lo != nil && hi != nil
}

// expanded is a·b as the sum of its monomials, where a or b is a sum: a·b = Σ aᵢbⱼ·vᵢvⱼ, each monomial its factors in one order, the normal form
// of ℤ[v̄]. So two products that are one polynomial are one linear term, and the linear decision decides the ring's identities: n·(n + 1)
// and (n − 1)·n + 2·n (lemma-2026-12-12). The product keeps its own variable and the equation is a fact beside it, so what is known of the
// product as it is written is known still. Past 16 monomials it is left as it is. PlantProductUnexpanded.
func (x *prover) expanded(a, b presburger.Lin) (presburger.Lin, bool) {
	var l presburger.Lin
	ok := false
	// a coefficient past int64 is no linear term, and the product is left as it is: (2⁶³ − 1 − i)², whose overflow let out of here made every
	// decision that met it unknown, 0 ≥ 0 included (TestACubeIsPrintedOnWindows)
	if !fits(func() { l, ok = x.expand(a, b) }) {
		return l, false
	}
	if ok { // and in a product of this one, its expansion is what is multiplied
		if x.polys == nil {
			x.polys = map[string]presburger.Lin{}
		}
		x.polys[fmt.Sprintf("%s(%s,%s)", OMul, a, b)] = l
	}
	return l, ok
}

// spread out each product among a term's variables by its expansion.
func (x *prover) polynomial(l presburger.Lin) presburger.Lin {
	out := presburger.ConstBig(presburger.KOf(l))
	for _, xc := range l.Terms() {
		v, c := xc.X, xc.C
		p, ok := x.polys[v]
		if !ok {
			p = presburger.Var(v)
		}
		out = out.Plus(p, c)
	}
	return out
}

func (x *prover) expand(a, b presburger.Lin) (presburger.Lin, bool) {
	was := fmt.Sprintf("%s(%s,%s)", OMul, a, b)
	a, b = x.polynomial(a), x.polynomial(b)
	terms := func(l presburger.Lin) int {
		n := l.Len()
		if presburger.KOf(l).Sign() != 0 {
			n++
		}
		return n
	}
	if PlantProductUnexpanded || a.Len() == 0 || b.Len() == 0 || terms(a)*terms(b) > 16 {
		return presburger.Lin{}, false
	}
	if v, ok := alone(a); ok { // a monomial already: its equation only where its factors are not in order
		if w, ok := alone(b); ok {
			m := x.monomial(v, w)
			if n, ok := alone(m); ok && n == was {
				return m, false
			}
			return m, true
		}
	}
	out := b.Times(presburger.ZBig(presburger.KOf(a))) // a₀·b
	av := a.Add(presburger.ConstBig(presburger.KOf(a)), -1)
	out = out.Plus(av, presburger.ZBig(presburger.KOf(b))) // a's variables, by b₀
	for _, xc := range a.Terms() {
		v, c := xc.X, xc.C
		for _, xc := range b.Terms() {
			w, d := xc.X, xc.C
			out = out.Plus(x.monomial(v, w), c.Mul(d))
		}
	}
	return out, true
}

// monomial is v·w, each a variable or a monomial already, as the product of its factors in order.
func (x *prover) monomial(v, w string) presburger.Lin {
	factors := func(v string) []string {
		if fs, ok := x.monos[v]; ok {
			return fs
		}
		return []string{v}
	}
	fs := append(append([]string(nil), factors(v)...), factors(w)...)
	sort.Strings(fs)
	l := presburger.Var(fs[0])
	if x.monos == nil {
		x.monos = map[string][]string{}
	}
	for i, f := range fs[1:] {
		a, b := l, presburger.Var(f)
		if a.String() > b.String() {
			a, b = b, a
		}
		x.monos[fmt.Sprintf("%s(%s,%s)", OMul, a, b)] = fs[:i+2] // before it is made: its own equation asks
		l = x.arith(OMul, l, presburger.Var(f))
	}
	return l
}

// alone is the variable l is, where it is one and nothing else.
func alone(l presburger.Lin) (string, bool) {
	if l.Len() != 1 || presburger.KOf(l).Sign() != 0 {
		return "", false
	}
	for _, xc := range l.Terms() {
		v, c := xc.X, xc.C
		return v, c.Is1()
	}
	return "", false
}

// PlantProductUnexpanded leaves a product of sums a symbol, as before (TestAPolynomialIdentityIsDecided).
var PlantProductUnexpanded bool

// witnesses are values to try for an ∃ whose formula multiplies its variable, which no linear procedure solves: ∃ k ∈ 0..9 : y == k·k of a y the
// program computed as n·n is shown by n. They are the operands y is computed from, a few steps back. φ(w) ⇒ ∃ x : φ(x), so the
// disjunction is the ∃ itself wherever it stands. PlantNoWitness tries none.
func (x *prover) witnesses(p *Prop, args []V) []presburger.Lin {
	if PlantNoWitness || !multiplies(p.Subs[1], p.X) {
		return nil
	}
	var out []presburger.Lin
	seen := map[V]bool{}
	var back func(v V, depth int)
	back = func(v V, depth int) {
		v = x.rep(v)
		s := x.def[v]
		if s == nil || depth == 0 || len(out) >= 6 {
			return
		}
		switch s.Op {
		case OMul, OAdd, OSub:
			for _, a := range s.Args {
				if a = x.rep(a); !seen[a] && isZ(x.f.Types[a]) && len(out) < 6 {
					seen[a] = true
					out = append(out, x.lin(a))
				}
				back(a, depth-1)
			}
		}
	}
	for _, a := range args {
		if a >= 0 && int(a) < len(x.f.Types) && isZ(x.f.Types[a]) {
			back(a, 3)
		}
	}
	return out
}

// PlantNoWitness tries no value for an ∃ over a product (TestAReplacementIsItsImage).
var PlantNoWitness bool

// multiplies is whether p holds a product of two terms of the variable v.
func multiplies(p *Prop, v string) bool {
	var of func(e *Expr) bool
	of = func(e *Expr) bool {
		if e == nil {
			return false
		}
		if e.K == EVar {
			return e.X == v
		}
		for _, a := range e.Args {
			if of(a) {
				return true
			}
		}
		return of(e.L) || of(e.R)
	}
	found := false
	p.exprs(func(e *Expr) { found = found || e.K == EMul && of(e.L) && of(e.R) })
	return found
}

func hasReads(p *Prop) bool {
	found := false
	p.exprs(func(e *Expr) {
		if (e.K == EAt || e.K == ESym) && mentionsVar(e) {
			found = true
		}
	})
	return found
}

func mentionsVar(e *Expr) bool {
	if e == nil {
		return false
	}
	if e.K == EVar || mentionsVar(e.L) || mentionsVar(e.R) {
		return true
	}
	for _, a := range e.Args {
		if mentionsVar(a) {
			return true
		}
	}
	return false
}

// termCase is a term under a condition: a choice's are several.
type termCase struct {
	when []*presburger.Formula
	l    presburger.Lin
	// ex are the variables a division under a quantifier made, and what defines them
	ex  []string
	def []*presburger.Formula
}

func (x *prover) atom(rel string, l, r *Expr, args []V, env map[string]presburger.Lin) *presburger.Formula {
	if f := x.same(rel, l, r, args, env); f != nil {
		return f
	}
	return x.linear(rel, l, r, args, env)
}

// linear is a comparison of two terms' values.
func (x *prover) linear(rel string, l, r *Expr, args []V, env map[string]presburger.Lin) *presburger.Formula {
	var ds []*presburger.Formula
	for _, a := range x.term(l, args, env) {
		for _, b := range x.term(r, args, env) {
			fs := append(append(append(append([]*presburger.Formula{}, a.when...), b.when...), a.def...), b.def...)
			fs = append(fs, compare(rel, a.l, b.l))
			f := presburger.And(fs...)
			for _, v := range append(append([]string{}, a.ex...), b.ex...) {
				f = presburger.Exists(v, f)
			}
			ds = append(ds, f)
		}
	}
	if len(ds) == 1 {
		return ds[0]
	}
	return presburger.Or(ds...)
}

// same is an equation of two values that are no integers.
func (x *prover) same(rel string, l, r *Expr, args []V, env map[string]presburger.Lin) *presburger.Formula {
	sort := func(e *Expr) string {
		if e.K == EArg {
			return x.f.Types[args[e.I]]
		}
		if e.K == ESym && strings.HasPrefix(e.X, "\"") {
			return "string"
		}
		return ""
	}
	a, b := sort(l), sort(r)
	if a == "" && b == "" || (isZ(a) || a == "") && (isZ(b) || b == "") || rel != "eq" && rel != "ne" {
		return nil
	}
	var f *presburger.Formula
	if a == "bool" || b == "bool" {
		f = presburger.Iff(x.boolOf(l, args, env), x.boolOf(r, args, env))
	} else {
		empty := func(e *Expr) bool { return e.K == ESym && e.X == `""` }
		if empty(l) {
			l, r = r, l
		}
		if empty(r) {
			if g, ok := x.strArg("nonempty", l, args); ok {
				f = presburger.Not(g)
			}
		}
		if f == nil && (isText(a) || isText(b)) {
			f = x.linear("eq", l, r, args, env)
		}
		ns := []string{x.exprName(l, args, env), x.exprName(r, args, env)}
		if f == nil {
			f = presburger.Prop("eq(" + strings.Join(ns, ",") + ")")
		}
	}
	if rel == "ne" {
		f = presburger.Not(f)
	}
	return f
}

// PlantNestedNamedApart names an application within another by its text, and not as the number it is (TestALawIsAskedByWhatIsKnownEqual).
var PlantNestedNamedApart bool

func (x *prover) exprName(e *Expr, args []V, env map[string]presburger.Lin) string {
	if e.K == EArg {
		return x.valueName(args[e.I])
	}
	if e.K == ESym {
		h, ok := x.tg.Prims.Get(e.X)
		spec := e.Spec != nil || !ok || h.Spec || !h.Pure // the logic's own: of what never changes
		state := x.madeHere(e)                            // named as the value the same call would give here (valueName)
		if len(e.Args) == 0 && state == "" {
			return e.X
		}
		if spec || !PlantMakerTimeless {
			defer func(was bool) { x.timeless = was }(x.timeless)
			x.timeless = spec
		}
		var ns []string
		for _, a := range e.Args {
			// A NUMBER IS SPELLED AS THE TERM IT IS, whoever says it: op(f(k), y) of a claim was `op(f(k),…)`, and of a law's instance, where f(k) is what a variable stands for, `op(1·sf(k) + 0,…)`, two symbols
			// that a congruence had to say are one (setofvalues-2026-12-30). PlantNestedNamedApart.
			if a.K == ESym && !PlantNestedNamedApart && x.givesInt(a) {
				if cs := x.term(a, args, env); len(cs) == 1 && len(cs[0].when) == 0 && len(cs[0].ex) == 0 {
					ns = append(ns, cs[0].l.String())
					continue
				}
			}
			ns = append(ns, x.exprName(a, args, env))
		}
		return e.X + "(" + strings.Join(ns, ",") + ")" + state
	}
	if cs := x.term(e, args, env); len(cs) == 1 && len(cs[0].ex) == 0 {
		return cs[0].l.String()
	}
	return x.newVar(nil)
}

// givesInt is whether an application's value is an integer: the logic's own function's, or a declared operation's that says so. A host's object is none, and is named with its state.
func (x *prover) givesInt(e *Expr) bool {
	p, ok := x.tg.Prims.Get(e.X)
	return !ok || isZ(p.Result)
}

func (x *prover) boolOf(e *Expr, args []V, env map[string]presburger.Lin) *presburger.Formula {
	if c, ok := ofChoice(e); ok {
		e = c
	}
	switch e.K {
	case EArg:
		return x.truthOf(args[e.I])
	case EConst:
		if e.N.Sign() != 0 {
			return presburger.And()
		}
		return presburger.Or()
	case ESym:
		if strName[e.X] && len(e.Args) == 1 {
			if f, ok := x.strArg(e.X, e.Args[0], args); ok {
				return f
			}
		}
		// and a function of the logic that is true or false is its characteristic function, whose equation the prover takes (eval/lemma.go)
		if x.givenTruth(e.X) || e.Spec != nil && !PlantTruthHasNoEquation {
			if cs := x.term(e, args, env); len(cs) == 1 {
				return compare("eq", cs[0].l, presburger.Const(1))
			}
		}
		return presburger.Prop("s" + x.exprName(e, args, env))
	case EAt:
		if e.L.K == EArg {
			if cs := x.term(e.R, args, env); len(cs) == 1 {
				return x.bitAt(args[e.L.I], cs[0].l)
			}
		}
	case EIte:
		c := x.native(e.Cond, args, env)
		return presburger.Or(presburger.And(c, x.boolOf(e.L, args, env)), presburger.And(presburger.Not(c), x.boolOf(e.R, args, env)))
	}
	return presburger.Prop(x.newVar(nil))
}

// givenTruth is whether a name is a predicate a definition is given, `is ∈ fn(x ∈ S) (Bool) pure`, where the definition is proven. IT IS A FUNCTION, 1 where it holds: alike of alike arguments, and what a ∀ says of
// it is said of every element, as of a function that answers a number. As a proposition by its text it was neither, and ∀ k : is(t[k]) did not give is(t[0]). PlantPredicateByItsText.
func (x *prover) givenTruth(name string) bool {
	return strings.HasPrefix(name, "#arrow:") && !PlantPredicateByItsText && x.tg != nil && x.tg.Prims.At(name).Result == "bool"
}

// PlantTruthHasNoEquation reads f(x) as a proposition by its text where f is a function of the logic, so what f says of itself is not known (TestAFunctionOfTheLogicIsATruth).
var PlantTruthHasNoEquation bool

// PlantPredicateByItsText reads it as a proposition by its text, as a host's is (TestASetWithAConditionIsGivenToACall).
var PlantPredicateByItsText bool

// ofChoice carries a read, or a length, into a choice of tables: (c ? a : b)(j) = c ? a(j) : b(j), and len(c ? a : b) = c ? len(a) : len(b). A row of a literal is
// such a choice in a claim, the first written at 0 and the next at 1, and neither was read of it: two byte tables in one table were not a table of byte tables, and
// their lengths were nothing's. PlantChoiceOfTablesUnread.
func ofChoice(e *Expr) (*Expr, bool) {
	if e.K == ESym {
		return choiceOfCalls(e)
	}
	if e.K != EAt && e.K != ELen || e.L == nil || PlantChoiceOfTablesUnread {
		return nil, false
	}
	c := e.L
	if in, ok := ofChoice(c); ok {
		c = in
	}
	if c.K != EIte {
		return nil, false
	}
	a, b, out := *e, *e, *c
	a.L, b.L = c.L, c.R
	out.L, out.R = &a, &b
	return &out, true
}

// PlantChoiceOfTablesUnread reads nothing of a choice of tables in a claim, as before (TestALiteralsRowsAreTheOnesWritten).
var PlantChoiceOfTablesUnread bool

// choiceOfCalls carries a function into a choice its argument holds: f(c ? a : b) = c ? f(a) : f(b), and an operation as it does. The argument had no one term, so the call was a new value at each place it was
// written, and `common(abs(r), d) == common(abs(r), d)` was refused, abs(r) being the choice -r or r (remainder-2026-12-31). An argument of mostChoices or more is left as it was, each being two
// calls for one. PlantChoiceInACallUnread.
func choiceOfCalls(e *Expr) (*Expr, bool) {
	if PlantChoiceInACallUnread {
		return nil, false
	}
	n := 0
	for _, a := range e.Args {
		n += choicesIn(a)
	}
	if n == 0 || n > mostChoices {
		return nil, false
	}
	for i, a := range e.Args {
		c, ok := asChoice(a)
		if !ok {
			continue
		}
		at := func(v *Expr) *Expr {
			f := *e
			f.Args = slices.Clone(e.Args)
			f.Args[i] = v
			return &f
		}
		return &Expr{K: EIte, Cond: c.Cond, L: at(c.L), R: at(c.R)}, true
	}
	return nil, false
}

const mostChoices = 4

// choicesIn counts the choices a number is made of, outside a table's reading, which carries its own (ofChoice).
func choicesIn(e *Expr) int {
	n := 0
	switch e.K {
	case EIte:
		n = 1 + choicesIn(e.L) + choicesIn(e.R)
	case EAdd, ESub, EMul, EDiv, ERem, EMod:
		n = choicesIn(e.L) + choicesIn(e.R)
	case ESym:
		for _, a := range e.Args {
			n += choicesIn(a)
		}
	}
	return n
}

// asChoice is a term as the choice it is or is an operation on.
func asChoice(e *Expr) (*Expr, bool) {
	switch e.K {
	case EIte:
		return e, true
	case ESym:
		return choiceOfCalls(e)
	case EAdd, ESub, EMul, EDiv, ERem, EMod:
		l, r := *e, *e
		if c, ok := asChoice(e.L); ok {
			l.L, r.L = c.L, c.R
			return &Expr{K: EIte, Cond: c.Cond, L: &l, R: &r}, true
		}
		if c, ok := asChoice(e.R); ok {
			l.R, r.R = c.L, c.R
			return &Expr{K: EIte, Cond: c.Cond, L: &l, R: &r}, true
		}
	}
	return nil, false
}

// PlantChoiceInACallUnread has a call of the logic whose argument holds a choice be a value of its own at each place, as before (TestACallAtAChoiceIsAChoiceOfCalls).
var PlantChoiceInACallUnread bool

func (x *prover) term(e *Expr, args []V, env map[string]presburger.Lin) []termCase {
	if c, ok := ofChoice(e); ok {
		e = c
	}
	one := func(l presburger.Lin) []termCase { return []termCase{{l: l}} }
	switch e.K {
	case EConst:
		return one(presburger.ConstBig(e.N))
	case EArg:
		v := args[e.I]
		if x.f.Types[v] == "bool" {
			c := x.truthOf(v)
			return []termCase{{when: []*presburger.Formula{c}, l: presburger.Const(1)}, {when: []*presburger.Formula{presburger.Not(c)}, l: presburger.Const(0)}}
		}
		return one(x.lin(v))
	case EVar:
		if l, ok := env[e.X]; ok {
			return one(l)
		}
		return one(presburger.Var(x.newVar(nil)))
	case ELen:
		if e.L.K == EArg {
			return one(x.length(args[e.L.I]))
		}
		if e.L.K == ESym {
			n := "n" + x.exprName(e.L, args, env)
			return one(x.variable(n, nil, func(l presburger.Lin) []*presburger.Formula { return []*presburger.Formula{presburger.Ge(l)} }))
		}
		if e.L.K == EAt && e.L.L.K == EArg { // len(t(i)) of a claim, as t[i]'s of the program is
			if cs := x.term(e.L.R, args, env); len(cs) == 1 {
				if l, ok := x.lengthAt(args[e.L.L.I], cs[0].l); ok {
					cs[0].l = l
					return cs
				}
			}
		}
		return one(x.variable("n"+x.exprName(e.L, args, env), nil, nil))
	case EAt:
		var out []termCase
		for _, c := range x.term(e.R, args, env) {
			if e.L.K == EArg {
				c.l = x.read(args[e.L.I], c.l)
			} else {
				c.l = x.variable("e"+x.exprName(e.L, args, env)+"["+c.l.String()+"]", nil, func(l presburger.Lin) []*presburger.Formula {
					return x.innerRange(e, args, l)
				})
			}
			out = append(out, c)
		}
		return out
	case ESym:
		// A BIT OPERATION IN A CLAIM IS THE OPERATION (golibdes-2026-12-10): the evaluator's logic names `⊕`, `|`, `&` and the
		// shifts as symbols, and a symbol knows only congruence, so a rule `array { 255 ⊕ t[j] : … }` owed Array(0..255) of a
		// value the logic knew nothing of, where the same ⊕ on the IR has arith's laws (its box, its [0, a + b]). One law in
		// both places. PlantBitClaimOpaque reads it as a symbol again.
		if o, ok := LanguageOp[e.X]; ok && o.IsBit() && len(e.Args) == 2 && !PlantBitClaimOpaque {
			var out []termCase
			for _, a := range x.term(e.Args[0], args, env) {
				for _, b := range x.term(e.Args[1], args, env) {
					out = append(out, termCase{when: append(append([]*presburger.Formula{}, a.when...), b.when...),
						ex: append(append([]string{}, a.ex...), b.ex...), def: append(append([]*presburger.Formula{}, a.def...), b.def...),
						l: x.arith(o, a.l, b.l)})
				}
			}
			return out
		}
		if l, ok := x.writtenText(e); ok {
			return one(l)
		}
		n := "s" + x.exprName(e, args, env)
		x.symbolOf(n, e, args, env)
		x.specMet(n, e, args, env)
		x.lawMet(n, e, args, env)
		return one(x.variable(n, nil, func(l presburger.Lin) []*presburger.Formula { return x.codomain(e.X, l) }))
	case EIte:
		c := x.native(e.Cond, args, env)
		var out []termCase
		for _, a := range x.term(e.L, args, env) {
			a.when = append([]*presburger.Formula{c}, a.when...)
			out = append(out, a)
		}
		for _, a := range x.term(e.R, args, env) {
			a.when = append([]*presburger.Formula{presburger.Not(c)}, a.when...)
			out = append(out, a)
		}
		return out
	}
	var out []termCase
	for _, a := range x.term(e.L, args, env) {
		for _, b := range x.term(e.R, args, env) {
			c := termCase{when: append(append([]*presburger.Formula{}, a.when...), b.when...),
				ex: append(append([]string{}, a.ex...), b.ex...), def: append(append([]*presburger.Formula{}, a.def...), b.def...)}
			switch e.K {
			case EAdd:
				c.l = a.l.Add(b.l, 1)
			case ESub:
				c.l = a.l.Add(b.l, -1)
			default:
				o := map[ExprKind]Op{EMul: OMul, EDiv: ODiv, ERem: ORem, EMod: OMod}[e.K]
				if k, ok := constantZ(b.l); ok && k.Cmp(presburger.ZOf(1)) > 0 && e.K != EMul && bvars(a.l) {
					// under a quantifier the quotient is the quantifier's
					x.fresh++
					q, r := fmt.Sprintf("x%dq", x.fresh), fmt.Sprintf("x%dr", x.fresh)
					Q, R := presburger.Var(q), presburger.Var(r)
					top := presburger.ConstBig(k.Big()).Add(presburger.Const(1), -1)
					up := presburger.And(presburger.Ge(R), presburger.Ge(top.Add(R, -1)))
					side := up
					if e.K != EMod {
						down := presburger.And(presburger.Ge(R.Scale(-1)), presburger.Ge(top.Add(R, 1)))
						side = presburger.Or(presburger.And(presburger.Ge(a.l), up), presburger.And(presburger.Ge(a.l.Scale(-1).Add(presburger.Const(1), -1)), down))
					}
					c.ex = append(c.ex, q, r)
					c.def = append(c.def, presburger.EqF(a.l.Plus(Q, k.Neg()).Add(R, -1)), side)
					c.l = R
					if e.K == EDiv {
						c.l = Q
					}
					break
				}
				c.l = x.arith(o, a.l, b.l)
			}
			out = append(out, c)
		}
	}
	return out
}

// bvars is whether a linear term reads a quantifier's variable, x and its number: `xor(a,b)` begins with an x too, and its quotient was an unknown of a quantifier's there was none of (nearbits-2026-12-22; PlantXorQuantified).
func bvars(l presburger.Lin) bool {
	for _, xc := range l.Terms() {
		v := xc.X
		if len(v) > 1 && v[0] == 'x' && (v[1] >= '0' && v[1] <= '9' || PlantXorQuantified) {
			return true
		}
	}
	return false
}

// PlantBitsIncongruent has a bit operation of equal operands be another value, where their texts differ (TestABitOperationIsOfItsDigits).
var PlantBitsIncongruent bool

// PlantXorQuantified takes a ⊕ for a quantifier's variable, by its name (TestABitOperationIsOfItsDigits).
var PlantXorQuantified bool

// prove decides a claim at a point, from near to far.
func (x *prover) prove(r *Region, at int, p *Prop, args []V) (how int) {
	return x.proveTo(r, at, p, args, 4)
}

// proveTo is prove by its first attempts.
func (x *prover) proveTo(r *Region, at int, p *Prop, args []V, upto int) (how int) {
	defer func() {
		if e := recover(); e != nil {
			if !presburger.Overflowed(e) {
				panic(e)
			}
			how = 0
		}
	}()
	// A ∀ OVER A CONJUNCTION IS ASKED WHOLE FIRST, and part by part where the whole is not proven (miniscope): asked apart at once,
	// base64's groups took 52 hard attempts where whole they took 46, and base32's eight letters are proven only apart
	if m := miniscope(p); m != p {
		if how := x.proveAs(r, at, p, args, upto); how > 0 {
			return how
		}
		p = m
	}
	return x.proveAs(r, at, p, args, upto)
}

// proveAs is proveTo of a formula as it is given, a conjunction part by part.
func (x *prover) proveAs(r *Region, at int, p *Prop, args []V, upto int) (how int) {
	way := x.way(r, at, nil)
	if p.K == PAnd {
		for _, s := range p.Subs {
			h := x.proveAs(r, at, s, args, upto)
			if h == 0 {
				return 0
			}
			how = max(how, h)
		}
		return how
	}
	if x.byFact(p, args) {
		return 1
	}
	if upto == 4 && !x.asked {
		if holds, fails := x.byImage(p, args); holds {
			return 1
		} else if fails && x.onlySets(way) {
			return 0
		}
	}
	defer x.reading(x.point(r, at))()
	x.ofGoal = true
	neg := x.formula(p, true, args, nil)
	x.ofGoal = false
	return x.decide(way, neg, upto)
}

// decide refutes a negated claim with what is known on the way, from near to far: it is how far it went, 0 where it is not refuted.
func (x *prover) decide(way []step, neg *presburger.Formula, upto int) int {
	how := x.refute(way, neg, upto)
	if how > 0 && FactsUsed != nil && !x.searching {
		FactsUsed(x, way[0], x.lastHyps[1:])
	}
	return how
}

// FactsUsed, when a test sets it, receives what a proof of a claim took as known, and where: each is to be true at a run that comes there (factrun_test.go).
var FactsUsed func(x *prover, at step, known []*presburger.Formula)

func (x *prover) refute(way []step, neg *presburger.Formula, upto int) int {
	if x.Trace != nil {
		x.Trace("goal " + neg.String())
		x.Trace(fmt.Sprint("facts of ", len(x.f.facts)))
		for v := range neg.Free() {
			if p := x.vars[v]; p != nil {
				x.Trace(fmt.Sprintf("  %s: %v", v, x.fact(p.v)))
			}
		}
	}
	var asked []*presburger.Formula // what the attempt before was of, where it found nothing
	quick := presburger.Unknown     // and what the quick decision said of it
	for k, try := range []struct {
		hard bool
		n    int
	}{{false, 1}, {false, 4}, {true, 2}, {true, 12}}[:upto] {
		if try.hard {
			HardTries.Inc()
		}
		x.runs.look()
		if x.Stats.Tries++; x.left != nil {
			if *x.left--; *x.left < 0 {
				return 0
			}
		}
		gathered := func(whole bool) *query {
			q := x.query(way, try.hard)
			q.last, q.ofAll, q.whole = k == 3, len(x.named(neg)) > 0, whole
			q.bare = len(neg.Free()) == 0
			q.suppose(neg)
			q.spread(try.n)
			if try.hard {
				for n := 0; n < 8 && q.contents(); n++ {
					q.spread(2)
				}
				for n := 0; n < 2 && q.multiplied(); n++ {
					q.spread(1)
				}
			}
			return q
		}
		q := gathered(false)
		hyps := q.known.All()
		if k == 2 && q.lawed && len(hyps) > mostFacts && x.sidesLost < sidesTried {
			few := gathered(true).known.All()
			fewer := len(few)*4 < len(hyps)*3 || len(hyps) > x.pool() && len(few) <= x.pool() // or all of them were cut off where they were too many, and the few are whole
			if fewer {                                                                        // where they are not asked, that is no miss
				x.sidesLost++
				if x.lastHyps = few; x.quickly(few) == presburger.Unsat {
					x.sidesLost = 0
					LawProofs.Inc()
					return k/2 + 1
				}
			}
		}
		x.lastHyps = hyps
		if x.Trace != nil {
			x.Trace(fmt.Sprintf("try %d: %d hypotheses", k, len(hyps)))
			for _, h := range hyps {
				x.Trace("   " + h.String())
			}
		}
		// all of them at once; where they are many, so for a few choices, and then those a counterexample breaks (lazy.go), which is asked of few too at the last
		many := len(hyps) > 300 && k >= 2 && !x.quick && !PlantNoLazy
		// THE SAME QUESTION HAS THE SAME ANSWER: the last attempt goes twelve rounds where the one before went two, and in 97 of 107 the facts are the same,
		// nothing being left to reach; asked again, they were a quarter of the codec's law and won nothing (proofcost-2026-12-19). What only the last attempt does
		// is below, and is done. PlantAskedTwice.
		again := k == 3 && !PlantAskedTwice && presburger.SameSet(asked, hyps)
		asked = hyps
		if again {
			SameAsked.Inc()
		}
		if many && !again && x.refuted(hyps, x.final) {
			return k/2 + 1
		}
		// its model too: forgotten, the same facts went on to the Omega test, which makes a system's shadows whole where it has a model, 622,000 rows a question, and a claim of one line was
		// refused after eleven seconds, or not in a minute (the raylib session's wall 8). PlantModelForgotten.
		if many || again && PlantModelForgotten {
			quick = presburger.Unknown
		} else if !again {
			quick = x.quickly(hyps)
		}
		// A MODEL OF EVERY HYPOTHESIS IS ONE OF EACH SUBSET (quicksat-2026-12-15): what follows asks the Omega test of these or of fewer, and each
		// would find one. A false claim's every round asked it, where the products' envelopes made it the cost of the refusal. PlantModelUnbelieved.
		if quick == presburger.Sat && !PlantModelUnbelieved {
			if !x.quick && !again && x.curved(hyps) {
				return k/2 + 1
			}
			ModelsBelieved.Inc()
			continue
		}
		if quick == presburger.Unsat {
			if ProveSay != nil {
				ProveSay(fmt.Sprint("PROVEN at ", k))
				for _, h := range hyps {
					ProveSay("   " + h.String())
				}
			}
			return k/2 + 1
		}
		if !many && x.final && k >= 2 && len(hyps) > 40 && !PlantNoLazy && x.stored("lazily", hyps, true, func() bool { return x.ctx.Lazily(hyps, true) == presburger.Unsat }) {
			return k/2 + 1
		}
		if upto < 4 || x.quick || x.asked {
			if ProveWhy != nil && dbg < 0 && k >= 2 && presburger.SatisfiesUntil(last(hyps), x.ctx.Long) == presburger.Unsat {
				dbg++
				ProveWhy("MISSED")
				for _, h := range hyps {
					ProveWhy("M  " + h.String())
				}
			}
			continue
		}
		if k < 2 && len(hyps) > 40 || k >= 2 && (!x.final || len(hyps) > 120) {
			if fs := x.cone(hyps); !PlantNoCone && k == 3 && x.final && len(fs) <= 240 && presburger.SatisfiesUntil(x.opened(last(fs)), x.ctx.Long) == presburger.Unsat {
				return k/2 + 1
			}
			continue
		}
		switch presburger.SatisfiesUntil(q.x.opened(last(hyps)), x.ctx.Long) {
		case presburger.Unsat:
			return k/2 + 1
		case presburger.Unknown: // what is large is left out, which only weakens what is known
			if fs := modest(last(hyps)); len(fs) < len(hyps) && presburger.SatisfiesUntil(fs, x.ctx.Long) == presburger.Unsat {
				return k/2 + 1
			}
		}
	}
	return 0
}

// curved says hyps have no model once what is known of a square is said where a model gets it wrong. A square is a symbol to the procedures, known by its ends (envelope), so between them a model may have h = 10 and
// h² = 60, and `h * (20 - h) <= 100` was refused of h in 0..20, as every curve of a game is, whose top is in the middle (the raylib session's, 2026-12-25). (h − t)·(h − t − 1) ≥ 0 of every integer h, whatever t is, no
// integer lying between the two; at the t the model has for h it cuts the model off, and the question is asked again: incremental linearization (Cimatti, Griggio, Irfan, Roveri and Sebastiani 2018), of squares
// alone, whose cuts are no case of the search. A model that has every square right, or more than right, ends it. PlantSquareUncut.
func (x *prover) curved(hyps []*presburger.Formula) bool {
	if PlantSquareUncut {
		return false
	}
	var names []string
	seen := map[string]bool{}
	for _, h := range hyps {
		for n := range h.Free() {
			if p := x.vars[n]; !seen[n] && p != nil && p.root != nil {
				names = append(names, n)
			}
			seen[n] = true
		}
	}
	if len(names) == 0 {
		return false
	}
	sort.Strings(names)
	for range tangentRounds {
		ints, _ := x.ctx.Model(hyps, QuickChoices)
		cut := false
	squares:
		for _, n := range names {
			root := *x.vars[n].root
			t := new(big.Int).Set(presburger.KOf(root))
			for _, xc := range root.Terms() {
				v := ints[xc.X]
				if v == nil {
					continue squares
				}
				t.Add(t, new(big.Int).Mul(xc.C.Big(), v))
			}
			l := ints[n]
			if l == nil || l.Cmp(new(big.Int).Mul(t, t)) >= 0 {
				continue
			}
			for _, at := range []*big.Int{t, new(big.Int).Sub(t, big.NewInt(1))} { // n − (2t + 1)·root + t·(t + 1) ≥ 0
				next := new(big.Int).Add(at, big.NewInt(1))
				w := presburger.Var(n).Plus(root, presburger.ZBig(new(big.Int).Neg(new(big.Int).Add(at, next)))).Add(presburger.ConstBig(new(big.Int).Mul(at, next)), 1)
				if PlantTangentAbove {
					w = w.Add(presburger.Const(1), -1)
				}
				hyps = append(hyps[:len(hyps):len(hyps)], presburger.Ge(w))
			}
			cut = true
		}
		if !cut {
			return false
		}
		if x.quickly(hyps) == presburger.Unsat {
			return true
		}
	}
	return false
}

// tangentRounds bounds the tangents asked of one attempt.
const tangentRounds = 8

// PlantSquareUncut believes a model whatever its squares are (TestACurvesTopIsItsBound); PlantTangentAbove takes a tangent one above its square, (h − t)·(h − t − 1) ≥ 1 (the same).
var PlantSquareUncut, PlantTangentAbove bool

// SameAsked counts the attempts that were of the facts of the one before, and HardTries those that gather all that a claim reaches, for a test.
var SameAsked, HardTries tally.N

// PlantAskedTwice asks the last attempt whatever the one before was of, as before (TestAProofAsksWhereItIsKnown).
var PlantAskedTwice bool

// quickOrExact says hyps have no model: the quick decision's refutation, or the Omega test's where the quick one has found no model.
func quickOrExact(c *presburger.Context, hyps []*presburger.Formula) bool {
	switch c.Quick(hyps) {
	case presburger.Unsat:
		return true
	case presburger.Sat:
		if !PlantModelUnbelieved {
			ModelsBelieved.Inc()
			return false
		}
	}
	return presburger.SatisfiesAll(last(hyps)) == presburger.Unsat
}

// PlantRowLengthsApart gives each read of a row its own length, as before (TestARowsLengthIsItsTables).
var PlantRowLengthsApart bool

// PlantModelForgotten forgets the model an attempt found where the next is of the same facts (TestAFalseClaimIsRefusedSoon).
var PlantModelForgotten bool

// PlantModelUnbelieved asks the Omega test of hypotheses the quick decision has found a model of (TestAModelEndsTheRound).
var PlantModelUnbelieved bool

// ModelsBelieved counts the rounds a model ended, for TestAModelEndsTheRound.
var ModelsBelieved tally.N

// QuickChoices is how many choices the search over every fact makes before facts are chosen.
var QuickChoices = 60

// PlantNoLazy asks no counterexample which facts to take (TestASortOwesAnOrderOfItsElements).
var PlantNoLazy bool

// cone is the hypotheses of what the claim, fs[0], is computed from alone: each variable's operands, and theirs (pvar.of), and of these the
// facts that speak of nothing else. Past a size the exact decision is not asked, and what filled it here was the uses of a claim's values, not
// their making: two prices printed, a division and a remainder a digit, hid `f % 500 % 200 % 100 == 0` of an f = c − c % 100
// (image-2026-12-12). Fewer hypotheses say less, so a refutation by them is one. PlantNoCone decides nothing there.
func (x *prover) cone(fs []*presburger.Formula) []*presburger.Formula {
	if len(fs) == 0 {
		return fs
	}
	in := map[string]bool{}
	pair := map[string]division{} // a quotient and its remainder are one definition, a = k·q + r
	for _, d := range x.divs {
		pair[d.q], pair[d.r] = d, d
	}
	var take func(v string)
	take = func(v string) {
		if in[v] {
			return
		}
		in[v] = true
		if d, ok := pair[v]; ok {
			take(d.q)
			take(d.r)
			for _, xc := range d.a.Terms() {
				w := xc.X
				take(w)
			}
		}
		if p := x.vars[v]; p != nil {
			for _, w := range p.of {
				take(w)
			}
		}
	}
	for _, v := range x.symbols(fs[0]) {
		take(v)
	}
	out := fs[:1:1]
	for _, f := range fs[1:] {
		whole := true
		for _, v := range x.symbols(f) {
			whole = whole && in[v]
		}
		if whole {
			out = append(out, f)
		}
	}
	return out
}

// PlantNoCone leaves a claim past the decision's size undecided, as before (TestAClaimIsDecidedByWhatItIsComputedFrom).
var PlantNoCone bool

// opened is fs, the negated claim last, without its closed hypotheses. A hypothesis with no free symbol is a factor of its own
// (presburger.SatisfiesAll), so it refutes the claim's negation only by being unsatisfiable itself, Γ inconsistent, which a
// sound fact never is: a table's elements' ∀ is one. Dropping a hypothesis weakens Γ, so it is sound, and it loses only a
// refutation by an inconsistent Γ, a refused program's later claim. Deciding one, a ∀ over a table's remainders, ran the
// Omega test past any budget beside a claim over a host's fact (golibcbc-2026-12-09). PlantClosedHypsDecided keeps them.
func (x *prover) opened(fs []*presburger.Formula) []*presburger.Formula {
	if PlantClosedHypsDecided || len(fs) == 0 {
		return fs
	}
	out := make([]*presburger.Formula, 0, len(fs))
	for _, f := range fs[:len(fs)-1] {
		if len(x.symbols(f)) > 0 {
			out = append(out, f)
		}
	}
	return append(out, fs[len(fs)-1])
}

// PlantClosedHypsDecided decides a claim's closed hypotheses with it, as before (TestAClosedHypothesisIsNotDecided).
var PlantClosedHypsDecided bool

// last is the hypotheses with the first, the negated claim, at the end, where the decision reads it.
func last(fs []*presburger.Formula) []*presburger.Formula {
	return append(append([]*presburger.Formula(nil), fs[1:]...), fs[0])
}

// proves says whether s's claim follows, the one claim asked: what a refusal says of a claim that does not, which of its parts fails and whether it is false, is asked of it alone. Asked by
// proving the function again, each question was every claim of it and the search of every loop's invariants, and a sort with one line left out took four minutes to be refused
// (refusaltime-2026-12-13). PlantEveryClaimAsked.
func proves(tg *emit.Target, f *Func, s *Stmt) bool {
	only := s
	if PlantEveryClaimAsked {
		only = nil
	}
	_, open := proveOf(tg, f, only)
	return !slices.Contains(open, s)
}

// isFalse is whether o's claim, now the negation of what was refused, follows: proven alone, as any question. Where the function's own proof was long, the invariants it found are asked and no more are sought, which cost
// as much again (explainLeast).
func (st *ProveStats) isFalse(tg *emit.Target, f *Func, o *Stmt) bool {
	x := st.of
	if x == nil || st.Tries <= explainLeast || PlantExplainsForEver {
		return proves(tg, f, o)
	}
	at := x.claimAt[o]
	follows := false
	fits(func() { follows = x.prove(at.r, at.at, o.Claim.P, o.Args) > 0 })
	return follows
}

// loops is whether f has a loop.
func loops(f *Func) (is bool) {
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			is = is || r.Stmts[i].Op == OLoop
		}
	})
	return is
}

// knownAt is what is known at o of what its claim names, and values where that is so and the claim false.
func (st *ProveStats) knownAt(o *Stmt) (out, where string) {
	x := st.of
	func() {
		x.owns, x.shownVars = map[string]V{}, nil
		for _, v := range o.Args {
			if n := x.sourceName(v); n != "" {
				x.owns[n] = x.rootOf(v)
			}
		}
		defer func() { x.owns, x.shownVars = nil, nil }()
		x.lastHyps = nil
		at := x.claimAt[o]
		x.within(func() {
			was := x.asked
			x.asked = true // a refusal by the sets alone gathers no facts, and there would be none to say
			defer func() { x.asked = was }()
			x.prove(at.r, at.at, o.Claim.P, o.Args)
		})
		out, where = x.known(x.lastHyps), x.falseAt(x.lastHyps)
	}()
	return out, where
}

// negated is whether o's claim is proven false, its invariants sought too.
func (st *ProveStats) negated(tg *emit.Target, f *Func, o *Stmt, p *Prop) (yes bool) {
	was := o.Claim.P
	defer func() { o.Claim.P = was }()
	o.Claim.P = Neg(p)
	left := saidTries
	fits(func() {
		y := newProver(tg, f)
		y.asked, y.left = true, &left
		y.within(func() {
			y.provenClaims(f, o)
			yes = !slices.Contains(y.openClaims, o)
		})
	})
	return yes
}

// follows is whether p follows at o from what is known there, as far as a proof of so much work says.
func (st *ProveStats) follows(o *Stmt, p *Prop) (yes bool) {
	x := st.of
	at := x.claimAt[o]
	x.within(func() { yes = x.prove(at.r, at.at, p, o.Args) > 0 })
	return yes
}

// saidWork is how many steps of arithmetic a refusal's words may take for each question they ask. A count and no time, and of answers stored none is read, so that the words are the same on every machine.
const saidWork = 3000

// saidTries is how many attempts are made at the proof that a claim is false.
const saidTries = 60

// within makes a proof that ends after saidWork.
func (x *prover) within(proof func()) {
	steps := 0
	ctx, was := x.ctx, x.unstored
	x.ctx, x.unstored = presburger.NewContext(), true
	x.ctx.Long = func() {
		if steps++; steps > saidWork {
			panic(ranOut{})
		}
	}
	defer func() { x.ctx, x.unstored = ctx, was }()
	x.ranOut(func() { fits(proof) })
}

// PlantEveryClaimAsked proves the function again for each question of a refusal (TestARefusalAsksOneClaim).
var PlantEveryClaimAsked bool

// ClaimsAsked counts the claims proven or left open, for TestARefusalAsksOneClaim.
var ClaimsAsked tally.N

// proveOf is Prove of the claim of only, or of every one.
func proveOf(tg *emit.Target, f *Func, only *Stmt) (*ProveStats, []*Stmt) {
	return proveWith(tg, f, only, false, nil)
}

// proveWith is proveOf, and of questions (fit.go) where asked: one that the simplex does not answer is left, where a claim, which refuses its program, is given to the Omega test and its whole budget.
func proveWith(tg *emit.Target, f *Func, only *Stmt, asked bool, left *int) (*ProveStats, []*Stmt) {
	return proveRunning(tg, f, only, asked, left, false)
}

// proveRunning is proveWith, and where refuses says that a claim left open refuses the program, or opens the body it is of, what a run is false at is not proven (runfalse.go).
func proveRunning(tg *emit.Target, f *Func, only *Stmt, asked bool, left *int, refuses bool) (*ProveStats, []*Stmt) {
	var x *prover
	if !fits(func() { x = newProver(tg, f); x.asked, x.left = asked && !PlantQuestionPursued, left }) {
		x = &prover{f: f}
		var all []*Stmt
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed {
					all = append(all, s)
				}
			}
		})
		return &x.Stats, all
	}
	if refuses {
		if x.runs = newRuns(x); x.runs != nil {
			x.ctx.Long = x.runs.look
		}
		if out := x.ranOut(func() { x.provenClaims(f, only) }); !out {
			x.runs, x.ctx.Long = nil, nil
			return &x.Stats, x.openClaims
		}
		out := x.runs.falseFirst()
		x.runs = nil
		return &x.Stats, out
	}
	x.provenClaims(f, only)
	return &x.Stats, x.openClaims
}

// provenClaims proves what it can of f's claims, and leaves the others in x.openClaims.
func (x *prover) provenClaims(f *Func, only *Stmt) {
	var open []*Stmt
	defer func() { x.openClaims = open }()
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ORequire || s.Claim == nil || s.Claim.Assumed || only != nil && s != only {
				continue
			}
			ClaimsAsked.Inc()
			x.Stats.Claims++
			x.claimAt[s] = step{r, i}
			switch x.proveRun(r, i, s) {
			case 1:
				x.Stats.Near++
			case 2:
				x.Stats.Far++
			case 3:
				x.Stats.Arrays++
			default:
				x.Stats.Open++
				open = append(open, s)
			}
		}
	})
	var sought []*Stmt
	for _, s := range open {
		if !s.Claim.Unsought || PlantEveryQuestionSought {
			sought = append(sought, s)
		}
	}
	closed := map[*Stmt]bool{}   // questions whose answer is no
	falseAt := func(steps int) { // what a run is false at is sought no more
		if len(sought) > 0 && x.runs != nil {
			no := x.runs.found(steps)
			sought = slices.DeleteFunc(sought, func(s *Stmt) bool {
				_, ran := no[s.Claim]
				closed[s] = closed[s] || ran
				return ran
			})
		}
	}
	falseAt(falseSlice)
	if len(sought) > 0 {
		Searches.Inc()
		if !fits(func() { x.frames(sought) }) { // what the loops leave as it was, which the invariants are sought with
			x.quick = false
		}
		if !PlantVariablesSliceUnread { // by the variables the claims rest on first, and what is left by all there are
			parts, of := x.partsOf(sought)
			ways := x.restWays()
			var asks []*Stmt // the questions among them, sought once of all they rest on
			if !PlantQuestionsInRounds {
				parts = slices.DeleteFunc(parts, func(s *Stmt) bool {
					if s.Claim.Asked {
						asks = append(asks, s)
					}
					return s.Claim.Asked
				})
			}
			for most, more := nearLoops, true; more && len(parts) > 0; most *= 4 {
				if PlantAllLoopsAtOnce {
					most = 0
				}
				x.rests, x.restLoops, more = x.near(parts, most, ways)
				x.search(parts)
				if !fits(func() { x.frames(parts) }) {
					x.quick = false
				}
				x.rests = nil
				x.final = true
				parts = slices.DeleteFunc(parts, func(s *Stmt) bool {
					at := x.claimAt[s]
					return x.holds(at.r, at.at, s.Claim.P, s.Args)
				})
				x.final = false
			}
			parts = append(parts, asks...)
			settle := func() {
				left := map[*Stmt]bool{}
				for _, s := range parts {
					left[of[s]] = true
				}
				n := len(sought)
				sought = slices.DeleteFunc(sought, func(o *Stmt) bool {
					if !left[o] {
						open = slices.DeleteFunc(open, func(p *Stmt) bool { return p == o })
					}
					return !left[o]
				})
				x.Stats.Invariant += n - len(sought)
				x.Stats.Open -= n - len(sought)
			}
			settle()
			// A QUESTION is asked last of every variable of the loops it rests on, for two that share nothing go round together, and a counter is bounded by the one beside it (examples/containers/desk.oro). A loop it does not
			// rest on cannot answer it, and most often the answer is no: only a claim, which refuses its program, is asked of all there are
			if asks = slices.DeleteFunc(slices.Clone(parts), func(s *Stmt) bool { return !s.Claim.Asked }); len(asks) > 0 && !PlantQuestionSoughtWide {
				if !PlantQuestionsInRounds {
					_, x.restLoops, _ = x.near(asks, 0, ways)
				}
				x.search(asks)
				if !fits(func() { x.frames(asks) }) {
					x.quick = false
				}
				x.final = true
				parts = slices.DeleteFunc(parts, func(s *Stmt) bool {
					at := x.claimAt[s]
					return s.Claim.Asked && x.holds(at.r, at.at, s.Claim.P, s.Args)
				})
				x.final = false
				settle()
				sought = slices.DeleteFunc(sought, func(s *Stmt) bool {
					closed[s] = s.Claim.Asked
					return closed[s]
				})
			}
			x.restLoops = nil
		}
		falseAt(0)
		if len(sought) > 0 {
			SearchesWide.Inc()
			x.search(sought)
			if !fits(func() { x.frames(sought) }) {
				x.quick = false
			}
		}
		var still []*Stmt
		for _, s := range open {
			if s.Claim.Unsought && !PlantEveryQuestionSought || closed[s] {
				still = append(still, s)
				continue
			}
			at := x.claimAt[s]
			x.final = true
			x.lastHyps = nil
			x.parting = !s.Claim.Asked
			held := x.holds(at.r, at.at, s.Claim.P, s.Args)
			x.parting = false
			if held {
				x.Stats.Invariant++
				x.Stats.Open--
			} else {
				if ProveWhy != nil {
					ProveWhy("CLAIM " + s.Claim.Of + ": " + s.Claim.P.Show(func(i int) string { return fmt.Sprintf("%%%d", s.Args[i]) }))
					for l, cs := range x.inv {
						for _, c := range cs {
							if !c.dead {
								ProveWhy(fmt.Sprint("  inv ", l.Res, " ", c.head))
							}
						}
					}
					x.Trace = ProveWhy
					x.prove(at.r, at.at, s.Claim.P, s.Args)
					x.Trace = nil
				}
				s.Claim.Known = x.known(x.lastHyps)
				s.Claim.Instance = x.falseAt(x.lastHyps)
				still = append(still, s)
			}
		}
		open = still
	}
	if len(open) > 0 {
		x.Stats.of = x
		if x.runs != nil { // all that are left, before anything is refused
			x.runs.found(falseSteps)
		}
	}
}

// holds is a claim at its point, or at the exits of what came before it, part by part: a part that does not follow is asked once at each, since the asking is
// what a refused program pays for. What a refusal says is known is what is known at the claim, not at an exit it was asked at.
func (x *prover) holds(r *Region, at int, p *Prop, args []V) bool {
	if p.K == PAnd {
		for _, q := range p.Subs {
			if !x.holds(r, at, q, args) {
				return false
			}
		}
		return true
	}
	return x.holdsFrom(r, at, p, args, 0)
}

// holdsFrom is a claim of one part, from near to far: of a table that a choice or a loop ended with, what each arm knows of every element is at the arms, so
// the search among all there is at the join is asked last, when the exits have been. It failed there at its greatest cost, and then each exit followed
// (proofcost-2026-12-19). PlantExitsAskedLast.
func (x *prover) holdsFrom(r *Region, at int, p *Prop, args []V, depth int) bool {
	chosen := !PlantExitsAskedLast && (x.chosenTable(r, at, args) || x.lawOfThree())
	short := false // the exits asked were not all there are: a chain of many arms
	if chosen {
		if x.proveTo(r, at, p, args, 2) > 0 {
			return true
		}
		was, cut := x.before, x.cut
		x.before, x.cut = !PlantLongChainFirst, false
		ok := x.atExits(r, at, p, args, depth)
		short = x.cut && !was
		x.before, x.cut = was, cut || x.cut
		if ok {
			return true
		}
	}
	if x.prove(r, at, p, args) > 0 {
		return true
	}
	hyps := x.lastHyps
	ok := (!chosen || short) && x.atExits(r, at, p, args, depth)
	if !ok && x.parting {
		ok = x.neverCome(r, at)
	}
	x.lastHyps = hyps
	return ok
}

// neverCome is whether what is known at a point contradicts itself, so that no run comes there and any claim holds: ex falso quodlibet. A claim's attempts take what is known of ITS values, so an arm whose own facts
// contradict one another, g(r) <= g(m) and g(m) < g(r), showed nothing of m < r, though `assert g(m) < g(m)` was proven beside it (remainder-2026-12-31). It is the claim of no value, of all that is known on the way, asked where a claim is
// about to refuse the program and nowhere before, since a claim that follows does so of its own values. PlantContradictionUnasked.
func (x *prover) neverCome(r *Region, at int) bool {
	if PlantContradictionUnasked {
		return false
	}
	return x.proveTo(r, at, &Prop{K: POr}, nil, 4) > 0
}

// PlantContradictionUnasked refuses a claim of a point no run comes to where its own values do not show it, as before (TestAnArmThatContradictsItself).
var PlantContradictionUnasked bool

// PlantLongChainFirst asks all the exits of a chain of many arms before the join (TestAProofAsksWhereItIsKnown).
var PlantLongChainFirst bool

// PlantExitsAskedLast asks a claim of a chosen table at the join first, as before (TestAProofAsksWhereItIsKnown).
var PlantExitsAskedLast bool

// lawOfThree is whether something is known of any three values, as that an operation is associative: its instances at a join are of what every exit names, 7,781 facts where the one exit of a fold in two halves had
// 4,001, and the search among them, which failed, was the most of the proof (foldlaws-2026-12-26).
func (x *prover) lawOfThree() bool {
	if x.three == 0 {
		x.three = 1
		x.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && s.Claim.Assumed && deepest(s.Claim.P) >= 3 {
					x.three = 2
				}
			}
		})
	}
	return x.three == 2
}

// deepest is how many ∀ stand one in another.
func deepest(p *Prop) (n int) {
	for _, q := range p.Subs {
		n = max(n, deepest(q))
	}
	if p.K == PForall {
		n++
	}
	return n
}

// chosenTable is whether one of the values is a table that arms of a choice ended with, or a loop left in more than one way, and of which nothing is said after it: where
// something is, a called function's promise or an invariant, what is known of the table is at the point, and its exits know less.
func (x *prover) chosenTable(r *Region, at int, args []V) bool {
	for i := at - 1; i >= 0; i-- {
		s := &r.Stmts[i]
		if s.Op == ORequire && s.Claim != nil && s.Claim.Assumed {
			for _, v := range s.Args {
				if v = x.rep(v); isTable(x.f.Types[v]) && slices.ContainsFunc(args, func(a V) bool { return x.rep(a) == v && x.home[v] == r }) {
					return false
				}
			}
		}
		if s.Op != OIf && s.Op != OLoop {
			continue
		}
		for _, v := range args {
			k := slices.Index(s.Res, x.rep(v))
			if k < 0 || !isTable(x.f.Types[s.Res[k]]) {
				continue
			}
			n, inner := 0, false
			x.exits(s, func(e, _ *Region) {
				n++
				inner = inner || x.chosenTable(e, len(e.Stmts), []V{e.Args[k]})
			})
			return n > 1 || inner
		}
	}
	return false
}

// atExits is a claim about what a choice or a loop ended with, owed at each of its exits of what that exit hands over: the weakest precondition of a
// choice is the conjunction of its arms' (Dijkstra 1975), and one exit is taken by every run that comes to the claim. What each arm knows of a table it
// wrote is of every element, and is not carried through the join, whose formula says of a table only how long it is. The claim's other values must be
// computed before the statement. What lies between the statement and the claim is left out, which only loses what is known. PlantExitsUnasked.
func (x *prover) atExits(r *Region, at int, p *Prop, args []V, depth int) bool {
	if PlantExitsUnasked || depth > 3 {
		x.cut = x.cut || depth > 3
		return false
	}
	var s *Stmt // the last choice or loop before the point that made one of the claim's values
	for i := at - 1; i >= 0 && s == nil; i-- {
		if t := &r.Stmts[i]; t.Op == OIf || t.Op == OLoop {
			for _, v := range args {
				if slices.Contains(t.Res, x.rep(v)) {
					s = t
				}
			}
		}
	}
	if s == nil {
		return false
	}
	for _, v := range args {
		if v = x.rep(v); !slices.Contains(s.Res, v) && !x.computedBefore(v, s.Res[0]) {
			return false
		}
	}
	term := TYield
	if s.Op == OLoop {
		term = TBreak
	}
	all, asked := true, 0
	var exit func(r *Region)
	exit = func(r *Region) {
		if r.T == TBranch {
			exit(r.Then)
			exit(r.Else)
			return
		}
		if r.T != term || !all {
			return
		}
		there := make([]V, len(args))
		for j, v := range args {
			there[j] = v
			if k := slices.Index(s.Res, x.rep(v)); k >= 0 {
				there[j] = r.Args[k]
			}
		}
		if PlantOneExitAsked && asked > 0 {
			return
		}
		asked++
		all = x.holdsFrom(r, len(r.Stmts), p, there, x.deeper(r, depth))
	}
	for _, sub := range s.Sub {
		exit(sub)
	}
	return all && asked > 0
}

// PlantOneExitAsked asks the first exit alone: a claim its other arm breaks is accepted (TestAClaimIsOwedAtEachExit).
var PlantOneExitAsked bool

// PlantExitsUnasked asks a claim after a choice or a loop at its point alone, as before (TestAClaimIsOwedAtEachExit).
var PlantExitsUnasked bool

// WHAT A FUNCTION SAYS OF ITS RESULT IS SO WHERE IT HAS ONE (Hoare's partial correctness). A program is past a call only if the call ended, so a promise proven of every
// end is a fact there. Two things are believed and never run: the calls of a claim proven at its elements (eval/element.go), and a lemma. Of a function with no end
// every promise is proven, and of one that stops the program its promise at what stopped it: `assert bad(n) <= 100 && n < 0` was accepted of an n in 0..9, and a lemma's
// `ensure n < 0` of every n, a read past a table's end compiled. So what is not run ends and does nothing, or is refused. PlantEndlessInClaim, PlantEndlessInLemma,
// PlantStopInLemma.
// Searches counts the searches for invariants, for a test.
var Searches tally.N

// PlantQuestionSoughtWide asks which word holds a number of every loop there is, as before (TestAQuestionIsAskedOfWhatItRestsOn).
var PlantQuestionSoughtWide bool

// SearchesWide counts those of every variable.
var SearchesWide tally.N

// PlantEveryQuestionSought searches invariants for every question, as before: a library's step asked of two words is then searched for one, and the integers' library on windows took five times as long to build (fitcost-2026-12-15).
var PlantEveryQuestionSought bool

func endsUnrun(tg *emit.Target, f *Func) error {
	if f.Unrun {
		if name := EffectsOf(tg, f.Body).Region(f.Body).Calls; name != "" && !PlantStopInLemma {
			return fmt.Errorf("%s: a proof calls %s, which has an effect, and a proof is never run: it does nothing and stops nothing (ADR 0230)", f.Name, core.ShowName(name))
		}
		if endless(tg, f.Body) && !PlantEndlessInLemma {
			return fmt.Errorf("%s: a loop in a proof is not proven to end, and a proof is never run: what is known after a loop is so only where it has an end (ADR 0230)", f.Name)
		}
		return nil
	}
	var why error
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OFn && s.Type == ProofRegion && why == nil && endless(tg, s.Sub[0]) && !PlantEndlessInClaim {
				why = fmt.Errorf("%s: a claim calls a function with a loop that is not proven to end, and the claim is not run: what a function says of its result is "+
					"so only where it has one (ADR 0231)", f.Name)
			}
		}
	})
	return why
}

// endless is whether running a region may never end.
func endless(tg *emit.Target, r *Region) bool { return EffectsOf(tg, r).Region(r).Out&Endless != 0 }

// PlantEndlessInClaim takes what a function that may not end says of its result for a fact in a claim (TestAClaimCallsWhatEnds).
var PlantEndlessInClaim bool

// PlantEndlessInLemma takes what is known after a loop that may not end for a lemma's proof, PlantStopInLemma what is known after a call that may stop the program
// (TestALemmaEndsAndDoesNothing).
var PlantEndlessInLemma, PlantStopInLemma bool

// PlantFalseRun leaves a claim that is false to the program's run, under -checked (TestAnOpenClaimIsRun).
var PlantFalseRun bool

// ProofRegion is the type of a region that is a proof's, an `fn` nothing applies: a claim's calls run at elements of its sets (eval/element.go).
const ProofRegion = "proof-region"

// EraseClaims takes f's claims out of it.
func EraseClaims(f *Func) { // and a proof's own regions with them
	f.claims = 0
	f.Walk(func(r *Region) {
		out := r.Stmts[:0]
		for _, s := range r.Stmts {
			if s.Op == ORequire && s.Claim != nil && !IsBlockMark(&s) || s.Op == OFn && s.Type == ProofRegion {
				continue
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
	joinAlike(f)
}

// AfterName names an OThe that is its operand after a call wrote it in place: the same storage, whose contents are another's. It is for
// the claims and the fits, whose terms are of contents, and is gone before the storage is planned.
const AfterName = "#after"

// PlantOneVersion reads a buffer a host wrote in place as it was before.
var PlantOneVersion bool

// PlantNamesGoneBeforeFits erases the names with the claims, and asks the fits without them, as before (TestWhatAHostWroteIsNoZero).
var PlantNamesGoneBeforeFits bool

// eraseAfter takes the names out and says whether there were any. THE LAST WHO ASKS OF CONTENTS IS THE FITS, and they were asked with the names gone: a buffer is made zeros, Windows writes the command line in it, and by the one name both had it was zeros still. Every argument was then empty, a loop over one
// ran no step, and in a step that is none everything is proven: 10^29 fitted a word (libtext-2026-12-26, fitnames-2026-12-26). A function that has lost them says so, and no fit is asked of it (askFits).
func eraseAfter(f *Func) bool {
	as := map[V]V{}
	f.Walk(func(r *Region) {
		out := r.Stmts[:0]
		for _, s := range r.Stmts {
			if s.Op == OThe && s.Name == AfterName {
				as[s.Res[0]] = s.Args[0]
				continue
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
	if len(as) == 0 {
		return false
	}
	f.rename(as)
	f.nameless = true
	return true
}

// ProveTotal is the sum of every function's claims, and ProveOpen the claims not proven, for a measurement.
var (
	ProveTotal ProveStats
	ProveOpen  []string
	ProveWhere string
)

// decideClaims decides f's claims and takes them out, with the names of what a call wrote, or says the first not proven.
func decideClaims(tg *emit.Target, f *Func, checked bool) error {
	defer eraseAfter(f)
	return decideNamed(tg, f, checked, checked)
}

// decideNamed is decideClaims for one who asks more of f, and then erases the names itself; every says that each claim that is open is wanted, and not the first alone.
func decideNamed(tg *emit.Target, f *Func, checked, every bool) error {
	if PlantNamesGoneBeforeFits {
		defer eraseAfter(f)
	}
	if err := decideMemory(tg, f); err != nil {
		return err
	}
	if err := decideCarried(tg, f); err != nil {
		return err
	}
	var keys []string
	err := provenOr(tg, f, checked, every, &keys)
	if err != nil && len(keys) > 0 {
		return &OpenClaims{Keys: keys, Err: err}
	}
	return err
}

// ClaimsRefused is decideClaims for a function staged elsewhere: the evaluator's run of an entry at a refusal's values
// (eval/falseat.go), whose claims are decided as a compile's are.
func ClaimsRefused(tg *emit.Target, f *Func) error { return decideClaims(tg, f, false) }

// claimsOwed counts the claims f owes. EVERY CLAIM MADE IS ENDED (carried-research §2.4): proven, run or refused. Nothing may take one out between the staging that makes it and this decision, and what does is heard, since the numbers differ.
func claimsOwed(f *Func) int {
	n := 0
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed {
				n++
			}
		}
	})
	return n
}

// PlantMarkIsAFact takes `true` for a fact, as before: Windows' code has a mark where each definition began, each was a fact again at every way out of a loop, and a claim proven on Go from 555 facts was refused on
// Windows with 743 (TestAMarkIsNoFact).
var PlantMarkIsAFact bool

// PlantQuestionPursued gives a question the Omega test's whole budget, as a claim (TestAQuestionIsLeft).
var PlantQuestionPursued bool

// PlantClaimLost loses a claim before it is decided, and PlantClaimsUncounted counts none (TestALostClaimIsHeard).
var PlantClaimLost, PlantClaimsUncounted bool

func loseClaim(f *Func) {
	done := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; !done && s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed {
				done = true
				r.Stmts = append(append([]Stmt(nil), r.Stmts[:i]...), r.Stmts[i+1:]...)
				return
			}
		}
	})
}

// ClaimRefused is a claim's refusal, and the question of what ended the fact it rests on (ended.go), asked where the refusal is the program's and is shown: a refusal may be an answer to a pass that goes on, and a question is proofs.
type ClaimRefused struct {
	Msg   string
	by    func() string
	false func() bool
	// Ran says that a run was seen where it is false
	Ran bool
}

// False says whether the claim is false, its negation proven of what is known at its point, and not only unproven.
func (c *ClaimRefused) False() bool { return c.false != nil && c.false() }

func (c *ClaimRefused) Error() string { return c.Msg }

// Ended is the line that names the statement, "" where none is to be named.
func (c *ClaimRefused) Ended() string {
	if c.by == nil {
		return ""
	}
	return c.by()
}

// OpenClaims says that claims of a program built with -checked are not proven and none of them is false, by the names they were given (Claim.Key): the program is
// staged again running them (eval/runclaim.go). Err is the refusal it is without that.
type OpenClaims struct {
	Keys []string
	Err  error
}

func (o *OpenClaims) Error() string { return o.Err.Error() }

// claimEnds are the ends of the claims a function owes, which are in it when it is given to be proven: one a pass took out before then has none here.
func claimEnds(f *Func) (xs Ends) {
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && s.Claim.End != nil && !s.Claim.Assumed && s.Claim.Memory == 0 {
				xs = append(xs, s.Claim.End)
			}
		}
	})
	return xs
}

func (xs Ends) held() {
	for _, x := range xs {
		x.done()
	}
}

// PlantEmptyProofStays leaves a proof's region where no claim is left in it (TestATableOfTextsIsReadInALoopThatIsRun).
var PlantEmptyProofStays bool

// owesByName is whether a claim that f owes has a name, by which it is to be run where it is open (Claim.Key).
func owesByName(f *Func) (is bool) {
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			is = is || s.Op == ORequire && s.Claim != nil && s.Claim.Key != "" && !s.Claim.Assumed
		}
	})
	return is
}

func provenOr(tg *emit.Target, f *Func, checked, every bool, keys *[]string) error {
	ends := claimEnds(f)
	owed := claimsOwed(f)
	if PlantClaimLost && owed > 0 {
		loseClaim(f)
		owed--
	}
	if owed != f.claims && f.claims > 0 && !PlantClaimsUncounted {
		return fmt.Errorf("internal: %s was made with %d claim(s) and %d are here to decide: one was lost, and what it asked is not known (ir/prove.go, claimsOwed)", f.Name, f.claims, owed)
	}
	n := 0
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			// and a proof's own region, though every claim in it was decided as it was made: left, it was a function of the program's, of no type
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil || s.Op == OFn && s.Type == ProofRegion && !PlantEmptyProofStays {
				n++
			}
		}
	})
	if n == 0 {
		return nil
	}
	// NOTHING TO PROVE where every claim is assumed (a host's `ensure`, a program staged again whose claims were proven inlined,
	// factor-research §2): the decision is taken for the prover alone, so it is not taken, and the claims go as they would
	key, keep := "", false
	if owed > 0 {
		if key, keep = proofKey(tg, f, checked); keep && provenBefore(key) { // proven of this text before (verdict.go)
			owed = 0
			ends.held()
		}
	}
	if owed == 0 {
		if ProveHook != nil {
			ProveHook(tg, f)
		}
		// but for A BINDER'S ENDS, which the decision reads once and are then no code's (settleEnds): left to the one after, `n - 1` was computed for nothing and counted
		if endsLeft(f) {
			f.facts = runAnalysis(tg, f, true).fs
			settleEnds(tg, f)
		}
		f.claimsToCalls(tg)
		EraseClaims(f)
		Prune(tg, f.Body, f.Params)
		f.facts = nil
		return nil
	}
	type verdict struct {
		mode Mode
		held bool
	}
	claimTables(tg, f)
	was := map[*Stmt]verdict{} // the decision's verdicts are the program's to take, after the claims (a trap held with them)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			was[&r.Stmts[i]] = verdict{r.Stmts[i].Mode, r.Stmts[i].Held}
		}
	})
	Decide(tg, f, checked)
	if endsUnrun(tg, f) != nil { // the prover may know more of a loop than its intervals
		askEnds(tg, f)
	}
	if err := endsUnrun(tg, f); err != nil {
		return err
	}
	takeCopies(tg, f)
	st, open := proveRunning(tg, f, nil, false, nil, !every)
	proved(st)
	if err := falseJudged(tg, f, st, open); err != nil {
		return err
	}
	for _, s := range open {
		ProveOpen = append(ProveOpen, fmt.Sprintf("%s: %s: %s: %s", ProveWhere, f.Name, s.Claim.Of, s.Claim.What))
	}
	if len(open) > 0 {
		if f.Unsaid && !every {
			*keys = nil
			n := &NotFollows{Err: fmt.Errorf("%s: %s", f.at(open[0]), open[0].Claim.What), Open: map[*Claim]bool{}}
			n.Calls, n.Near = behind(tg, f, open)
			for _, s := range open {
				if s.Claim.Root == nil || PlantOpenByItsPlace {
					n.Open[s.Claim], n.Unrooted = true, !PlantOpenByItsPlace
				} else {
					n.Open[s.Claim.Root] = true
				}
			}
			return n
		}
		for i, o := range open {
			if !every || o.Claim.Key == "" {
				*keys = nil
				break
			}
			// FALSE IS NOT OPEN: refused, and not left to stop the program. PlantFalseRun runs it.
			p := o.Claim.P
			o.Claim.P = Neg(p)
			false_ := proves(tg, f, o)
			o.Claim.P = p
			if false_ && !PlantFalseRun {
				open[0], open[i] = open[i], open[0]
				*keys = nil
				break
			}
			*keys = append(*keys, o.Claim.Key)
		}
		saying := func(o *Stmt) error {
			c, at := o.Claim, f.at(o)
			whole, wholeAt := c.Known, c.Instance // taken before any question below asks the prover again, which writes both
			// what is known where it does not follow, said after it (known.go)
			knownSaid := func(msg, k, where string) error {
				if ofAGrid(c) {
					k, where = "", "" // each number is said in the parts of a grid by now, and hundredths are not the program's
				}
				if k != "" && !PlantKnownUnsaid {
					msg += "\n  known: " + k
				}
				if where != "" {
					msg += "\n  false at: " + where
				}
				_, ran := st.no[c]
				return &ClaimRefused{msg, func() string {
					if o.Claim == nil {
						return "" // asked once the refusal is told, and what is refused may have been taken out of the function since: nothing stands there to ask of
					}
					return endedBy(tg, f, o, max(explainLeast, st.Tries))
				}, func() bool {
					if _, ran := st.no[c]; ran && len(f.Params) == 0 {
						return true
					}
					if o.Claim == nil {
						return false
					}
					p := c.P
					defer func() { c.P = p }()
					c.P = Neg(p)
					return proves(tg, f, o)
				}, ran}
			}
			if set, ok := strings.CutPrefix(c.SayPart, core.SaidSep); ok { // the constructors a `case` has no arm for, those the value may be of (core.CaseLeaves)
				var may []string
				p := c.P
				for i, q := range p.Subs {
					if c.P = q; !proves(tg, f, o) {
						may = append(may, c.Parts[i])
					}
				}
				if c.P = p; len(may) > 0 {
					return fmt.Errorf("%s: %s", at, core.CaseLeaves(set, may))
				}
				return fmt.Errorf("%s: %s", at, c.Say)
			}
			if no, ran := st.no[c]; ran {
				// OF NO LOOP, what is known has a model that is what the function is given, and the least of them says it best; of a loop it may be no round there is
				if whole, wholeAt = st.knownAt(o); wholeAt == "" || loops(f) {
					wholeAt = no.at
				}
				// said as below, of the part that the run is false at, and nothing is sought again. False of every run, by what is known at its point alone, is said false
				p, part := c.P, ""
				if p.K == PAnd && no.part >= 0 && len(c.Parts) == len(p.Subs) && !PlantConjunctUnnamed {
					p, part = p.Subs[no.part], c.Parts[no.part]
				}
				ever := !PlantRefutationUntried && (no.sure || st.follows(o, Neg(p)) || st.runs != nil && st.runs.everFalse(c) && st.negated(tg, f, o, p))
				asFalse := func(what string) error {
					if no.sure && no.at != "" && loops(f) { // which round it is
						what += "\n  false at: " + no.at
					}
					return fmt.Errorf("%s: %s", at, what)
				}
				switch {
				case c.Say == "":
					of := core.ShowName(c.Of)
					if _, _, instance := core.SplitInstance(c.Of); strings.Contains(c.Of, " ") && !instance {
						of = c.Of
					}
					if part == "" {
						part = c.What
					}
					if ever {
						return asFalse(fmt.Sprintf("%s requires %s, which is false here", of, part))
					}
					return knownSaid(fmt.Sprintf("%s: %s requires %s, which does not follow", at, of, part), whole, wholeAt)
				case part != "" && c.SayPart != "":
					if ever && c.FalsePart != "" {
						return asFalse(fmt.Sprintf(c.FalsePart, part))
					}
					return knownSaid(fmt.Sprintf("%s: %s", at, fmt.Sprintf(c.SayPart, part)), whole, wholeAt)
				case ever && c.False != "":
					return asFalse(c.False)
				}
				return knownSaid(fmt.Sprintf("%s: %s%s", at, c.Say, resultSaid(tg, f, o)), whole, wholeAt)
			}
			if c.Say == "" {
				// as the decision says one (intervals, the refinement layer): what requires it, a label as it is (`an index`), and
				// that it does not follow from the facts at its point
				of := core.ShowName(c.Of)
				if _, _, instance := core.SplitInstance(c.Of); strings.Contains(c.Of, " ") && !instance { // an instance's sets may be ranges
					of = c.Of
				}
				// the conjunct that does not follow alone, where one is the whole's failure (x + 200 < len(p))
				// and false where its negation is proven (ADR 0049): `SendMessageA requires 12 >= 32768` is no open question
				follows := func(q *Prop) bool {
					p := c.P
					c.P = q
					ok := proves(tg, f, o)
					c.P = p
					return ok
				}
				said := func(what string, q *Prop, k, where string) error {
					if !PlantRefutationUntried && follows(Neg(q)) {
						return fmt.Errorf("%s: %s requires %s, which is false here", at, of, what)
					}
					return knownSaid(fmt.Sprintf("%s: %s requires %s, which does not follow", at, of, what), k, where)
				}
				if c.P.K == PAnd && len(c.Parts) == len(c.P.Subs) && !PlantConjunctUnnamed {
					for i, q := range c.P.Subs {
						if !follows(q) {
							return said(c.Parts[i], q, c.Known, c.Instance)
						}
					}
				}
				return said(c.What, c.P, whole, wholeAt)
			}
			// THE CONJUNCT THAT FAILS, said by the claim's kind (a call's `where`): the first not proven alone, false where its own
			// negation is proven. Said whole, `Notify requires message(m, w, l) == 1 && m == 78` hid which one m == 5 broke.
			if c.P.K == PAnd && len(c.Parts) == len(c.P.Subs) && c.SayPart != "" && !PlantConjunctUnnamed {
				p := c.P
				for i, q := range p.Subs {
					c.P = q
					if proves(tg, f, o) {
						continue
					}
					part, partAt := c.Known, c.Instance
					if c.FalsePart != "" && !PlantRefutationUntried {
						c.P = Neg(q)
						if proves(tg, f, o) {
							c.P = p
							return fmt.Errorf("%s: %s", at, fmt.Sprintf(c.FalsePart, c.Parts[i]))
						}
					}
					c.P = p
					return knownSaid(fmt.Sprintf("%s: %s", at, fmt.Sprintf(c.SayPart, c.Parts[i])), part, partAt)
				}
				c.P = p
			}
			// A CLAIM REFUTED IS FALSE, ONE NOT PROVEN IS OPEN (ADR 0049): its negation decided under the same hypotheses
			if c.False != "" && !PlantRefutationUntried {
				p := c.P
				c.P = Neg(p)
				refuted := st.isFalse(tg, f, o)
				c.P = p
				if refuted {
					return fmt.Errorf("%s: %s", at, c.False)
				}
			}
			return knownSaid(fmt.Sprintf("%s: %s%s", at, c.Say, resultSaid(tg, f, o)), whole, wholeAt)
		}
		if f.Every == nil {
			return saying(open[0])
		}
		for _, o := range open { // every one asked for: the function goes on, and is no program's
			f.Every(saying(o))
		}
		keep = false
	}
	if keep {
		storeProof(key, st)
	}
	f.claimsToCalls(tg)
	if ProveHook != nil {
		ProveHook(tg, f)
	}
	for s, m := range was {
		s.Mode, s.Held = m.mode, m.held
	}
	if len(open) == 0 {
		ends.held()
	}
	EraseClaims(f)
	Prune(tg, f.Body, f.Params)
	f.facts = nil
	return nil
}

// PlantProductOpaque keeps a product of unknowns out of the congruence (TestABuffersInvariantIsItsVersionAtTheHead's evaluator
// witness).
var PlantProductOpaque bool

// PlantConjunctUnnamed names a conjunction whole in a refusal, the conjunct that fails unnamed (TestAValueOfAnotherKindIsRefusedAtItsCall).
var PlantConjunctUnnamed bool

// PlantRefutationUntried says every claim not proven is open, its negation untried (TestAClaimSaysItsKind).
var PlantRefutationUntried bool

// Why traces the decision of f's n-th claim that is not proven.
var ProveWhy func(string)

// modest is the hypotheses of small coefficients, the last one kept.
func modest(fs []*presburger.Formula) []*presburger.Formula {
	var out []*presburger.Formula
	for i, f := range fs {
		if i == len(fs)-1 || !f.Large(1<<20) {
			out = append(out, f)
		}
	}
	return out
}

// below is the regions inside a statement.
func below(s *Stmt, in map[*Region]bool) {
	var walk func(r *Region)
	walk = func(r *Region) {
		in[r] = true
		for i := range r.Stmts {
			for _, q := range r.Stmts[i].Sub {
				walk(q)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	for _, q := range s.Sub {
		walk(q)
	}
}

// join_ is a join's formula, and the candidates it assumes.
type join_ struct {
	f  *presburger.Formula
	by map[*cand]bool
}

func (x *prover) assumes(c *cand) {
	if x.by != nil {
		x.by[c] = true
	}
}

var dbg int

// PlantProofOfAnyKind proves a definition whose operations take values of no kind of theirs, as before: a text plus 1 (TestABodyThatMakesAnElementIsProvenAtItsSet).
var PlantProofOfAnyKind bool

// ProveDefinition decides a definition's claim, f its body at unknowns.
func ProveDefinition(tg *emit.Target, f *Func) error {
	// A PROOF AT TEXTS IS OF EVERY SET because a body that is of texts only hands them on (ADR 0313): `x + 1`, x read out of a table of texts, was refused of a program and never of a proof, which then stood for 0..5
	if !PlantProofOfAnyKind {
		if err := checkKinds(tg, f, true); err != nil {
			return err
		}
	}
	if _, err := SelectNumbers(tg, f); err != nil {
		return err
	}
	return decideClaims(tg, f, false)
}

// ProveSay traces what proves a claim.
var ProveSay func(string)

// search finds the loops' invariants, none where the arithmetic leaves the word.
func (x *prover) search(open []*Stmt) {
	x.searching = true
	defer func() { x.searching = false }()
	defer func() {
		if e := recover(); e != nil {
			if !presburger.Overflowed(e) {
				panic(e)
			}
			x.inv, x.tabs, x.joins, x.by, x.quick = map[*Stmt][]*cand{}, nil, nil, nil, false
		}
	}()
	Rounds.Inc()
	x.houdini(open)
	x.keep()
	if ProveSay != nil {
		for l, cs := range x.inv {
			for _, c := range cs {
				if !c.dead {
					ProveSay(fmt.Sprint("KEPT ", l.Res, " ", c.head))
				}
			}
		}
	}
}

// fits is whether a computation stays in the arithmetic's words.
func fits(f func()) (ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if !presburger.Overflowed(e) {
				panic(e)
			}
			ok = false
		}
	}()
	f()
	return true
}

// x_ is the region a statement is in.
func x_(q *query, s *Stmt) *Region { return q.x.home[s.Res[0]] }

// byFact is a comparison of a value with a constant, where the intervals say it.
func (x *prover) byFact(p *Prop, args []V) bool {
	if p.K != PCmp || p.L.K != EArg || p.R.K != EConst || !isZ(x.f.Types[args[p.L.I]]) {
		return false
	}
	i := x.fact(args[p.L.I]).v
	if i.bot {
		return true
	}
	c, ok := fromBig(p.R.N)
	if !ok {
		return false
	}
	switch p.Rel {
	case "ge":
		return !i.nlo && !i.lo.lt(c)
	case "gt":
		return !i.nlo && c.lt(i.lo)
	case "le":
		return !i.phi && !c.lt(i.hi)
	case "lt":
		return !i.phi && i.hi.lt(c)
	}
	return false
}

// PlantOverflowEndsTheProof ends a program's whole proof at a term whose coefficients leave the words (TestGuardsOverTheIntegers).
var PlantOverflowEndsTheProof bool

// shiftsRead is the largest count of a shift read as a power of two.
const shiftsRead = 4096

// mask is k + 1 where k is 2ⁿ − 1, n > 0.
func mask(k presburger.Z) (presburger.Z, bool) {
	b := k.Big()
	m := new(big.Int).Add(b, big.NewInt(1))
	return presburger.ZBig(m), b.Sign() > 0 && new(big.Int).And(m, b).Sign() == 0
}

// ProveHook is given a function whose claims are proven, before they are taken out of it.
var ProveHook func(*emit.Target, *Func)

// cellRead is a name every read of one leaf of a host's cell has, where one call alone is given it: what it holds after that call is
// what it holds.
func (x *prover) cellRead(s *Stmt) string {
	if s == nil || s.Op != OCellGet || len(s.Args) != 1 {
		return ""
	}
	r := x.rep(s.Args[0])
	if x.cells == nil {
		x.cells = map[V]int{}
		x.f.Walk(func(q *Region) {
			for i := range q.Stmts {
				t := &q.Stmts[i]
				if t.Op != OCall && t.Op != OCellSet {
					continue
				}
				n := 1
				if t.Op == OCellSet {
					n = 2
				}
				for _, a := range t.Args {
					if isTable(x.f.Types[a]) && !PlantCellCountedHalf { // no table is a cell, and its name asks what the reads its rule makes are called, which is this count
						continue
					}
					x.cells[x.rep(a)] += n
				}
			}
		})
	}
	if x.cells[r] > 1 {
		return ""
	}
	if s.Lit != nil {
		return fmt.Sprintf("c%d.%s", r, s.Lit)
	}
	return fmt.Sprintf("c%d", r)
}

// PlantCellCountedHalf names a table while the calls given each cell are being counted, and PlantTwinNamedOnce leaves a table under the name it first had. Either alone is mended by the other: a table's text asked for another's name while the
// other's was being found, and one table by one rule had two names, by the order of the questions (TestATableHasOneNameWhoeverAsksFirst).
var PlantCellCountedHalf, PlantTwinNamedOnce bool

// PlantIntervalOfAName says of a table's elements the interval of a name their rule reads (TestAnEntryAnswersATableOfPairs).
var PlantIntervalOfAName bool

// entries is the hull of a table's entries where p asks its set of them one by one, `if i = 0 { $0 } else { 3 }`, each an operand or a number.
func (f *Func) entries(p *Prop, args []V) (iv, bool) {
	var arms func(x *Expr) (iv, bool)
	arms = func(x *Expr) (iv, bool) {
		switch x.K {
		case EConst:
			return pointIV(x.N), true
		case EArg:
			if x.I < len(args) && !f.facts[args[x.I]].v.bot {
				return f.facts[args[x.I]].v, true
			}
		case EIte:
			a, ok := arms(x.L)
			b, is := arms(x.R)
			return joinIV(a, b), ok && is
		}
		return iv{}, false
	}
	for q := p.Subs[1]; q != nil; {
		switch {
		case q.K == PAnd && len(q.Subs) > 0:
			q = q.Subs[0]
		case q.K == PCmp && q.L.K == EIte:
			return arms(q.L)
		case q.K == PCmp && q.R.K == EIte:
			return arms(q.R)
		default:
			return iv{}, false
		}
	}
	return iv{}, false
}

// resultSaid is what a result's claim not established says of the result: its interval, as the decision has it, where the
// claim reads one integer ("; its result is [0, 200]", as the old compiler said it). PlantResultIntervalUnsaid says nothing.
func resultSaid(tg *emit.Target, f *Func, s *Stmt) string {
	c := s.Claim
	if PlantResultIntervalUnsaid || !strings.HasPrefix(c.Say, "the body does not establish") || len(s.Args) != 1 ||
		len(f.facts) != f.NV() {
		return ""
	}
	// a table's: its elements' interval, as the old compiler said it (": its elements are [0, 1000]")
	if isTable(f.Types[s.Args[0]]) {
		if x := f.facts[s.Args[0]]; x.hasEl && !x.el.bot && (strings.Contains(c.Say, " does not establish that its result is in") ||
			strings.Contains(c.Say, " does not establish that what it leaves")) {
			return ": its elements are " + termShow(x.el) + writerSaid(tg, f, s.Args[0], x.el)
		}
		return ""
	}
	if ofAGrid(c) {
		return ": a number off that grid, or past its ends, is not in it; round it there (ADR 0188)"
	}
	if !strings.HasPrefix(f.Types[s.Args[0]], "int") {
		return ""
	}
	if c.P != nil && c.P.K == PForall && !PlantIntervalOfAName { // a table by a rule: what is asked is a ∀, and the value is a name in it, no element
		if el, ok := f.entries(c.P, s.Args); ok { // but of one written entry by entry, `array { n, 3 }`, whose entries are the names
			return ": its elements are " + termShow(el)
		}
		return ""
	}
	if strings.Contains(c.Say, " does not establish that its result is in") { // one of a table's or a map's
		if r := f.facts[s.Args[0]].v; !r.bot {
			if strings.HasSuffix(c.What, "of its result's values") {
				return ": its values are " + termShow(r)
			}
			if !strings.Contains(c.Say, " in Array(") {
				return ": a value in it is in " + termShow(r) // a variant's payload, a record's field
			}
			return ": its elements are " + termShow(r)
		}
		return ""
	}
	r := f.facts[s.Args[0]].v
	if r.bot {
		return ""
	}
	if strings.Contains(c.Say, " does not establish that component") {
		return "; it is " + termShow(r)
	}
	if strings.Contains(c.Say, " does not establish that what it leaves in the cell") { // a lent cell's (ADR 0197)
		return "; it leaves " + termShow(r)
	}
	if strings.HasPrefix(c.Say, "the body does not establish its") || strings.Contains(c.Say, "'s `ensure`, ") {
		return ""
	}
	return "; its result is " + termShow(r)
}

// ofAGrid is whether the claim is that a result is in a grid, D(k, lo..hi) or fixed(d, lo..hi): of ten hundredths it was told that they are in [0, 1000] (wholefill-2026-12-29).
func ofAGrid(c *Claim) bool {
	return strings.Contains(c.Say, " does not establish that its result is in D(") || strings.Contains(c.Say, " does not establish that its result is in fixed(")
}

// PlantResultIntervalUnsaid says no interval at a result's claim (TestAResultsIntervalIsSaid).
var PlantResultIntervalUnsaid bool

// PlantSquareAbsUnread reads a square as any product, x² ≥ |x| unknown (TestASquareIsOneOperandTwice, by the evaluator).
var PlantSquareAbsUnread bool

// PlantSchemaTableUnseen leaves a schema's tables unseen but by their marks (TestABufferHoldingACStringIsOne).
var PlantSchemaTableUnseen bool

// PlantDiagonalCallOpaque reads the target's string equality as a proposition of its own, as before (emit's
// TestANonEmptyStringIsDecidedByItsHomomorphism).
var PlantDiagonalCallOpaque bool

// PlantInsertUnbounded keeps only len(m) <= len(m′) at an insert: a map is then bounded by nothing
// (TestAnInsertAddsAtMostOneKey).
var PlantInsertUnbounded bool

// miniscope is p in the miniscope form, as far as a ∀ over a conjunction (a law of the first-order calculus): ∀x. D ⇒ B₁ ∧ … ∧ Bₙ is
// (∀x. D ⇒ B₁) ∧ … ∧ (∀x. D ⇒ Bₙ), in a conjunction and under it, the same formula. A claim is proven part by part and a fact is
// instantiated part by part: asked whole, the negation ∃x. D ∧ (¬B₁ ∨ … ∨ ¬Bₙ) split its cases over every instance, and a loop's
// invariant of two letters a group, over eight writes a round, reached 18,142 hypotheses and was not kept, where written as two ∀s
// it was proven in a second (base32's encoder, storechain-2026-12-21). PlantQuantifierWhole.
func miniscope(p *Prop) *Prop {
	if PlantQuantifierWhole || p == nil {
		return p
	}
	switch {
	case p.K == PAnd:
		var subs []*Prop
		changed := false
		for _, q := range p.Subs {
			m := miniscope(q)
			changed = changed || m != q
			subs = append(subs, m)
		}
		if !changed {
			return p
		}
		return All(subs...)
	case p.K == PForall && len(p.Subs) == 2 && p.Subs[1].K == PAnd && len(p.Subs[1].Subs) > 1:
		var parts []*Prop
		for _, b := range p.Subs[1].Subs {
			q := *p
			q.Subs = []*Prop{p.Subs[0], b}
			parts = append(parts, miniscope(&q))
		}
		return All(parts...)
	}
	return p
}

// PlantQuantifierWhole leaves a ∀ over a conjunction whole, as before (TestAQuantifierOverAConjunctionIsItsParts).
var PlantQuantifierWhole bool
