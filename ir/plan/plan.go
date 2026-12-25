// Package plan is what every printer of IR_P shares (docs/spec/ir.md §9).
//
// A printer is a model of Σ in a host's source language. Its work divides in
// two, and only one half depends on the host:
//
//   - DECISIONS, which are facts about the IR justified by a law of spec §1.4:
//     which values are aliases (L9), which operations are live (L7), which loop
//     result IS a parameter (soleExit), which parameter moves to a post clause
//     (L4), which back-edge build reuses a spare (Rule R), which `if` is a
//     connective (L10), and how a parallel move is sequentialised. They are
//     here, once;
//   - SPELLING, which is the host's: declarations, types, the forms of its
//     operators and calls. Each printer supplies it.
//
// The four term backends wrote the decisions four times (21 methods existed
// three or four times, research §0). This package is the one copy.
package plan

import (
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// Plan is the host-independent analysis of one function a printer reads.
type Plan struct {
	froze *[]frozenBuild           // frozen's answer
	ends  func(*ir.Stmt, int) bool // endsInItsRound's answer
	Tg    *emit.Target
	F     *ir.Func
	Alias []ir.V // a π is its source; a store's or statement's value is its buffer
	Uses  []int  // reads of each value (after aliasing), the least fixpoint of liveness
	// Closed are the values Fold computed, each written as its literal: their operations read nothing.
	Closed map[ir.V]bool
	Const  map[ir.V]*core.Term
	// Zero holds each value that is the zero of a non-scalar type (ir.OZero):
	// a slot its tag does not select. A printer spells its host's zero there.
	Zero  map[ir.V]bool
	Spell map[ir.Op][2]string // an integer operation's form: exact, and trap
	fx    *ir.Effects         // what each statement does (ADR 0269)
}

// NewPlan computes the aliases, the constants, the spellings and liveness.
func New(tg *emit.Target, f *ir.Func) *Plan {
	nv := f.NV()
	p := &Plan{Tg: tg, F: f, Alias: make([]ir.V, nv), Const: map[ir.V]*core.Term{}, Zero: map[ir.V]bool{},
		fx: ir.EffectsOf(tg, f.Body)}
	for i := range p.Alias {
		p.Alias[i] = -1
	}
	f.Walk(func(r *ir.Region) {
		for _, pi := range r.Pis {
			p.Alias[pi.V] = pi.Of
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case ir.OConst:
				p.Const[s.Res[0]] = s.Lit
			case ir.OZero:
				p.Zero[s.Res[0]] = true
			case ir.OSet, ir.OInsert:
				p.Alias[s.Res[0]] = s.Args[0]
			case ir.OCall:
				// A LENDING VARIANT'S b′ is its lent buffer (emit/lend.go): the
				// stores were in place, so the version is the same variable
				if q := tg.Prims.At(s.Name); q.Lends() > 0 && q.LendArg+q.Lends() <= len(s.Args) && len(s.Res) >= q.Lends() {
					k := q.Lends()
					for i := 0; i < k; i++ {
						p.Alias[s.Res[i]] = s.Args[q.LendArg+i]
					}
					if q.Kind == "stmt" && len(s.Res) > k && len(s.Args) > q.Value {
						p.Alias[s.Res[k]] = s.Args[q.Value] // the statement's value
					}
				} else if q.Kind == "stmt" && len(s.Args) > q.Value {
					p.Alias[s.Res[0]] = s.Args[q.Value]
				}
			case ir.OFn:
				// and its λ's last parameters are the buffers it is lent, which
				// the host never passes: the caller's variables, closed over
				if k := Lent(s); k > 0 {
					ps := s.Sub[0].Params
					for i, x := range s.Args {
						p.Alias[ps[len(ps)-k+i]] = x
					}
				}
			}
		}
	})
	p.aliasGrown(f.Body)
	p.Spell = Spellings(tg)
	p.CountUses()
	return p
}

// CallEffect says a call has an effect: its operation's, or THE LATENT EFFECT of a λ it is given (ir/effect.go): slices.EqualFunc is pure, and given a λ that writes a
// cell its call is not: unread, it was dropped, and the cell kept its value from before the call.
func (p *Plan) CallEffect(s *ir.Stmt) bool { e := p.fx.Stmt(s); return e.Fixed() || e.Written }

// LentFn says s is a lending variant's λ (emit/lend.go): its operand the
// buffer the call lends, its last parameter that buffer, each exit handing its
// version back first. A printer prints the claim's own parameters, the last
// one the caller's variable (Alias), and returns what follows the version.
func LentFn(s *ir.Stmt) bool { return Lent(s) > 0 }

// Lent is how many buffers a lending variant's λ is lent, its operands and its last parameters: 0 for any other.
func Lent(s *ir.Stmt) int {
	if s.Op != ir.OFn || len(s.Sub) != 1 || len(s.Args) == 0 || len(s.Sub[0].Params) < len(s.Args) {
		return 0
	}
	return len(s.Args)
}

// UnlentResult is a lending claim's own result (emit.UnlentResult).
func UnlentResult(r string) string { return emit.UnlentResult(r) }

// HostCall is a lending variant's call as its host makes it: the operation
// it derives from, its arguments without the lent buffer, its results without
// b′, which is the buffer itself (Alias). Any other call is itself.
func HostCall(tg *emit.Target, s *ir.Stmt) ir.Stmt {
	q, ok := tg.Prims.Get(s.Name)
	k := q.Lends()
	if !ok || k == 0 || q.LendArg+k > len(s.Args) || len(s.Res) < k {
		return *s
	}
	h := *s
	h.Name = q.LendOf
	h.Args = append(append([]ir.V(nil), s.Args[:q.LendArg]...), s.Args[q.LendArg+k:]...)
	h.Res = append([]ir.V(nil), s.Res[k:]...)
	return h
}

// Res is a value's representative.
func (p *Plan) Res(v ir.V) ir.V {
	for v >= 0 && int(v) < len(p.Alias) && p.Alias[v] >= 0 && p.Alias[v] != v {
		v = p.Alias[v]
	}
	return v
}

// Read reports whether anything reads v.
func (p *Plan) Read(v ir.V) bool { return p.Uses[p.Res(v)] > 0 }

// ---------------------------------------------------------------- spellings

// Spellings is the target's form for each integer operation: a primitive the
// target classifies as that operation on integers, and its checked form. A
// primitive declared on integers is preferred to one overloaded over `any`
// (Go's `!=`); among equals the choice is by name, so a printer is a function
// of its input.
//
// A TARGET THAT STATES ITS REALIZATIONS IS READ BY THE STATEMENT (ADR 0088): the first declaration's form and the checked one's,
// none where a term realizes the name, whose instance the IR put in its place (ADR 0089). Searched, windows' `/` had `sdiv`, a
// partial operation the target states for proven operands only, ready for any `/` a pass left unrealized.
func Spellings(tg *emit.Target) map[ir.Op][2]string {
	out := map[ir.Op][2]string{}
	if tg.States() && !PlantFormsSearched {
		for name, o := range ir.LanguageOp {
			names, checked, ok := tg.RealizedNames(name)
			if !ok {
				continue
			}
			if form := [2]string{tg.Prims.At(names[0]).Form, tg.Prims.At(checked).Form}; form != [2]string{} {
				out[o] = form
			}
		}
		return out
	}
	names := make([]string, 0, tg.Prims.Len())
	for n := range tg.Prims.All() {
		names = append(names, n)
	}
	sort.Strings(names)
	arith := map[string]ir.Op{"add": ir.OAdd, "sub": ir.OSub, "mul": ir.OMul, "neg": ir.ONeg, "div": ir.ODiv, "rem": ir.ORem}
	cmp := map[string]ir.Op{"eq": ir.OEq, "ne": ir.ONe, "lt": ir.OLt, "le": ir.OLe, "gt": ir.OGt, "ge": ir.OGe}
	// Three passes, each filling only what the earlier left: integer arguments;
	// then arguments overloaded over `any` with a declared result; then an
	// undeclared result too (JavaScript declares no types at all).
	for pass := 0; pass < 3; pass++ {
		for _, n := range names {
			q := tg.Prims.At(n)
			if q.Form == "" || q.Kind != "expr" || emit.IsCheckedName(n) {
				continue
			}
			if pass == 0 && !intArgs(tg, q) || pass > 0 && !openArgs(tg, q) {
				continue
			}
			var o ir.Op
			var ok bool
			if a := emit.ArithOp(n, len(q.Args)); a != "" && (tg.ValueType(q.Result) == "int" || pass > 0 && open(q.Result)) {
				o, ok = arith[a]
				if ok && (o == ir.ODiv || o == ir.ORem) && !ir.IntegerDivision(tg, n, q) {
					ok = false // JavaScript's `/` is division in the reals
				}
			} else if c := emit.CmpOp(n); c != "" && len(q.Args) == 2 && (q.Result == "bool" || pass == 2 && open(q.Result)) {
				o, ok = cmp[c]
			}
			if !ok {
				continue
			}
			if _, have := out[o]; have && pass == 2 {
				continue
			}
			cur, have := out[o]
			if have && (cur[1] != "" || q.Checked == "") {
				continue
			}
			trap := ""
			if c, ok := tg.Prims.Get(q.Checked); ok {
				trap = c.Form
			}
			out[o] = [2]string{q.Form, trap}
		}
	}
	// THE LANGUAGE'S BOOLEAN OPERATIONS (ADR 0082) are spelled by the
	// declaration the target registered under the language's name, never by a
	// host operator found by classifying names: JavaScript's `&` is not the and.
	for o, name := range BitNames {
		if q, ok := tg.Prims.Get(name); ok {
			trap := ""
			if c, ok := tg.Prims.Get(q.Checked); ok {
				trap = c.Form // `<<`'s, where a target states one (ADR 0088)
			}
			// A NAME REALIZED BY A TERM has no form of its own (ADR 0089), but
			// its checked form is the trap of every operation in its terms.
			if q.Form != "" || trap != "" {
				out[o] = [2]string{q.Form, trap}
			}
		}
	}
	return out
}

// BitNames are the language's names of the operations ADR 0082 added.
var BitNames = map[ir.Op]string{ir.OAnd: "&", ir.OOr: "|", ir.OXor: "⊕", ir.ONot: "~", ir.OShl: "<<",
	ir.OShr: ">>", ir.OMod: "mod"}

// Form is the spelling of an integer operation s: the realization's the IR
// recorded, else the target's for the operation.
func (p *Plan) Form(s *ir.Stmt) [2]string {
	// THE HOST OPERATION THE IR RECORDED (ADR 0089): a stated realization
	// whose domain the facts prove, or one a realization's term names. A
	// trapped operation is its language operation's checked form.
	if s.Via != "" && s.Mode != ir.MTrap {
		if q, ok := p.Tg.Prims.Get(s.Via); ok {
			return [2]string{q.Form, ""}
		}
	}
	return p.Spell[s.Op]
}

// ExprForm is s's spelling where it is written inside an expression (the Speller's Op): the form the IR chose, as a statement's
// is. Read off Spell, the operation's default, until 2026-12-12, so on JavaScript `x = if c { a & b } else { 7 }` computed the
// 32-bit and of values past 32 bits, and a fused product was a double's (exprform-2026-12-12).
func (p *Plan) ExprForm(s *ir.Stmt) string {
	if PlantExprDefaultForm {
		return p.Spell[s.Op][0]
	}
	return p.Form(s)[0]
}

// PlantExprDefaultForm writes an operation inside an expression by its default spelling, whatever the IR chose
// (TestAnOperationInAnExpressionIsTheOneChosen).
var PlantExprDefaultForm bool

// PlantFormsSearched finds a stating target's forms by the names of its declarations, as before (TestAStatingTargetsFormsAreStated).
var PlantFormsSearched bool

func open(ty string) bool { return ty == "" || ty == "any" }

func intArgs(tg *emit.Target, q emit.Prim) bool {
	if len(q.Args) == 0 {
		return false
	}
	for _, a := range q.Args {
		if tg.ValueType(a) != "int" {
			return false
		}
	}
	return true
}

func openArgs(tg *emit.Target, q emit.Prim) bool {
	if len(q.Args) == 0 {
		return false
	}
	for _, a := range q.Args {
		if tg.ValueType(a) != "int" && !open(a) {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- liveness (L7)

// CountUses is the least fixpoint of liveness: an operation's operands are
// read only if it is live, and a yield's or break's operand j only if its
// owner's result j is read.
func (p *Plan) CountUses() {
	nv := p.F.NV()
	prev := make([]int, nv)
	for {
		p.Uses = make([]int, nv)
		use := func(vs []ir.V) {
			for _, v := range vs {
				if v >= 0 {
					p.Uses[p.Res(v)]++
				}
			}
		}
		gate := func(vs, res []ir.V) {
			for j, v := range vs {
				if v >= 0 && (res == nil || j < len(res) && res[j] >= 0 && prev[p.Res(res[j])] > 0) {
					p.Uses[p.Res(v)]++
				}
			}
		}
		var region func(r *ir.Region, yieldRes, breakRes []ir.V)
		region = func(r *ir.Region, yieldRes, breakRes []ir.V) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if !p.liveIn(s, prev) {
					continue
				}
				use(s.Args)
				use(s.Store) // the address its table is made at (ADR 0092)
				for _, sub := range s.Sub {
					switch s.Op {
					case ir.OLoop:
						region(sub, nil, s.Res)
					case ir.OTabulate:
						region(sub, nil, breakRes) // its yield is stored, always read
					case ir.OFn:
						// A LENT λ'S EXITS (LentFn): the buffer's version first,
						// which the printer drops, the λ's result after it,
						// live with the λ itself
						if LentFn(s) {
							res := make([]ir.V, 8)
							res[0] = -1
							for j := 1; j < len(res); j++ {
								res[j] = s.Res[0]
							}
							region(sub, res, breakRes)
							continue
						}
						res := []ir.V{s.Res[0]} // and each of several answers with it
						for _, y := range Exits(sub, ir.TYield) {
							for len(res) < len(y) {
								res = append(res, s.Res[0])
							}
						}
						region(sub, res, breakRes)
					default:
						region(sub, s.Res, breakRes)
					}
				}
			}
			switch r.T {
			case ir.TYield:
				gate(r.Args, yieldRes)
			case ir.TBreak:
				gate(r.Args, breakRes)
			case ir.TContinue:
				use(r.Args)
			case ir.TBranch:
				use([]ir.V{r.Cond})
				region(r.Then, yieldRes, breakRes)
				region(r.Else, yieldRes, breakRes)
			}
		}
		region(p.F.Body, nil, nil)
		same := true
		for i := range prev {
			if (prev[i] > 0) != (p.Uses[i] > 0) {
				same = false
			}
		}
		if same {
			return
		}
		prev = p.Uses
	}
}

// Live reports whether a statement is printed.
func (p *Plan) Live(s *ir.Stmt) bool { return p.liveIn(s, p.Uses) }

func (p *Plan) liveIn(s *ir.Stmt, uses []int) bool {
	switch s.Op {
	case ir.OIf:
		// Total arms make an unread `if` droppable (L7); a LOOP is not total:
		// dropping one that may not terminate would turn ⊥ into a value.
		if !p.PureRegion(s.Sub[0]) || !p.PureRegion(s.Sub[1]) {
			return true
		}
	case ir.OLoop, ir.OTabulate, ir.OSet, ir.OInsert, ir.OCellSet, ir.ONew, ir.ONewMap:
		return true
	case ir.OCall:
		if p.CallEffect(s) {
			return true
		}
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg:
		if s.Mode == ir.MTrap {
			return true // a trap is an effect
		}
	}
	for _, r := range s.Res {
		if uses[p.Res(r)] > 0 && !p.Closed[p.Res(r)] {
			return true
		}
	}
	return false
}

// PureRegion: every operation in r is pure and total, and makes nothing to be filled.
func (p *Plan) PureRegion(r *ir.Region) bool {
	e := p.fx.Region(r)
	return !e.Fixed() && !e.Written && !e.Stores && !e.Makes && !e.Loops && !e.Partial
}

// ---------------------------------------------------------------- regions

// Exits are the argument lists of every terminator of kind k in r's tree.
func Exits(r *ir.Region, k ir.Term) [][]ir.V {
	var out [][]ir.V
	var walk func(r *ir.Region)
	walk = func(r *ir.Region) {
		if r.T == k {
			out = append(out, r.Args)
		}
		if r.T == ir.TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
	return out
}

// FirstYield is a region's yield values, at its first yield.
func FirstYield(r *ir.Region) []ir.V {
	switch r.T {
	case ir.TYield:
		return r.Args
	case ir.TBranch:
		if y := FirstYield(r.Then); y != nil {
			return y
		}
		return FirstYield(r.Else)
	}
	return nil
}

// Terminates: control never falls out of r; every leaf jumps, or returns
// when r is in the function's tail.
func Terminates(r *ir.Region, top bool) bool {
	switch r.T {
	case ir.TBreak, ir.TContinue, ir.TUnreachable:
		return true
	case ir.TYield:
		return top
	case ir.TBranch:
		return Terminates(r.Then, top) && Terminates(r.Else, top)
	}
	return false
}

// YieldsOnly: every yield of r is exactly v (a build that IS its buffer).
func (p *Plan) YieldsOnly(r *ir.Region, v ir.V) bool {
	switch r.T {
	case ir.TUnreachable:
		return true // no yield at all
	case ir.TYield:
		return len(r.Args) == 1 && p.Res(r.Args[0]) == p.Res(v)
	case ir.TBranch:
		return p.YieldsOnly(r.Then, v) && p.YieldsOnly(r.Else, v)
	}
	return false
}

// ---------------------------------------------------------------- loops

// Loop is what a printer needs to decide about one loop.
type Loop struct {
	// Coalesced[j] is the parameter result j IS (soleExit), or -1.
	Coalesced []int
	// Post[j] is the literal step parameter j advances by at every continue,
	// moved to a post clause (L4), or nil.
	Post map[int]*core.Term
	// Spare[j] is the build parameter j alternates with (Rule R), and its
	// literal length.
	Spare map[int]SpareBuild
}

// SpareBuild is a back-edge build that writes into a spare.
type SpareBuild struct {
	Build *ir.Stmt
	Len   int64
}

// DecideLoop computes soleExit, PostVars and buffer reuse for a loop. PostVars
// updates the plan's uses: the post clause computes the stepped value, so its
// defining statement is no longer read.
func (p *Plan) DecideLoop(s *ir.Stmt) Loop {
	out := p.DecideExits(s)
	p.decidePost(s, &out)
	return out
}

// DecideExits is DecideLoop without PostVars, for a host with no post clause
// (x86): soleExit and buffer reuse, which leave the plan's uses unchanged.
func (p *Plan) DecideExits(s *ir.Stmt) Loop {
	body := s.Sub[0]
	out := Loop{Coalesced: make([]int, len(s.Res)), Post: map[int]*core.Term{}, Spare: map[int]SpareBuild{}}
	// soleExit: result j is parameter k at every break.
	breaks := Exits(body, ir.TBreak)
	for j := range s.Res {
		k := -1
		for _, b := range breaks {
			idx := -1
			if j < len(b) {
				for pi, q := range body.Params {
					if p.Res(b[j]) == p.Res(q) {
						idx = pi
					}
				}
			}
			if idx < 0 || (k >= 0 && idx != k) {
				k = -2
				break
			}
			k = idx
		}
		if k < 0 || len(breaks) == 0 {
			k = -1
		}
		out.Coalesced[j] = k
	}
	p.decideReuse(s, &out)
	return out
}

// decidePost is PostVars: parameter j advanced by one literal step at every
// continue, by a value nothing else reads.
func (p *Plan) decidePost(s *ir.Stmt, out *Loop) {
	body := s.Sub[0]
	conts := Exits(body, ir.TContinue)
	defs := map[ir.V]*ir.Stmt{}
	var collect func(r *ir.Region)
	collect = func(r *ir.Region) {
		for i := range r.Stmts {
			if len(r.Stmts[i].Res) > 0 {
				defs[r.Stmts[i].Res[0]] = &r.Stmts[i]
			}
		}
		if r.T == ir.TBranch {
			collect(r.Then)
			collect(r.Else)
		}
	}
	collect(body)
	for j, q := range body.Params {
		var step *core.Term
		ok := len(conts) > 0
		// the continues that pass the value, which is each of its reads: one
		// step before a join is one value at every arm's jump (ir/sink.go)
		passed := map[ir.V]int{}
		for _, c := range conts {
			passed[p.Res(c[j])]++
		}
		for _, c := range conts {
			d := defs[c[j]]
			if d == nil || d.Op != ir.OAdd || d.Mode == ir.MTrap || p.Res(d.Args[0]) != p.Res(q) ||
				p.Const[d.Args[1]] == nil || p.Uses[p.Res(c[j])] != passed[p.Res(c[j])] {
				ok = false
				break
			}
			st := p.Const[d.Args[1]]
			if step != nil && (st.Kind != step.Kind || st.Int != step.Int) {
				ok = false
				break
			}
			step = st
		}
		if ok {
			out.Post[j] = step
			for _, c := range conts {
				p.Uses[p.Res(c[j])] = 0 // the post clause computes it
			}
		}
	}
}

// frozenBuild is a frozen table and the `new` its storage was made by.
type frozenBuild struct {
	v    ir.V
	from *ir.Stmt
}

// frozen are the function's, found once: found at each loop they were the function walked at each (bigcompile-2026-12-23).
func (p *Plan) frozen() []frozenBuild {
	if p.froze != nil {
		return *p.froze
	}
	defs := map[ir.V]*ir.Stmt{}
	var vs []ir.V
	p.F.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			b := &r.Stmts[i]
			for _, v := range b.Res {
				defs[v] = b
			}
			if b.Op == ir.OFreeze && len(b.Args) == 1 {
				vs = append(vs, b.Res...)
			}
		}
	})
	origin := bufferOrigins(p.F, defs)
	out := []frozenBuild{}
	for _, v := range vs {
		if e := origin(defs[v].Args[0]); e != nil {
			out = append(out, frozenBuild{v, e})
		}
	}
	p.froze = &out
	return out
}

// decideReuse is Rule R (emit/target.go's LoopBufferReuse, 2.5–2.7× measured):
// parameter j alternates with a spare when (1) the continue's argument j is a
// build of literal length n, (2) j's initial value is a build of the same
// length, (3) the table j holds ends with the round, in no message, no
// table, no function the host keeps and under no other name that goes round
// (ir.EndsInItsRound), and (4) the loop has exactly one
// continue.
func (p *Plan) decideReuse(s *ir.Stmt, out *Loop) {
	body := s.Sub[0]
	conts := Exits(body, ir.TContinue)
	if len(conts) != 1 {
		return // (4)
	}
	if !slices.ContainsFunc(body.Params, func(q ir.V) bool {
		t := p.F.Types[q]
		return strings.HasPrefix(t, "array ") || strings.HasPrefix(t, "buffer ")
	}) {
		return // no parameter is a table
	}
	builds := map[ir.V]*ir.Stmt{}
	// THE EVALUATOR'S TABLE IS A BUFFER (spec/eval.md §7): `new` its birth, each `set` its next version, `freeze` the table,
	// one storage throughout; so a frozen table is the build of the `new` its set chain starts at, and Rule R reads it as one
	// (the theories by the evaluator, 5(e2), had lost the spare: a limb loop allocated at every iteration, irtext's emit tests).
	// PlantNewNoSpare reads none, the IR's `build` scope having been the only origin before (deleted, written by no compile).
	if !PlantNewNoSpare {
		for _, z := range p.frozen() {
			// by the value and by its representative, which may be the buffer the freeze aliases
			v, e := z.v, z.from
			builds[v], builds[p.Res(v)], builds[e.Res[0]], builds[p.Res(e.Res[0])] = e, e, e, e
		}
	}

	constLen := func(b *ir.Stmt) (int64, bool) {
		if d := p.Const[p.Res(b.Args[0])]; d != nil && d.Kind == core.KInt {
			return d.Int, true
		}
		return 0, false
	}
	for j := range body.Params {
		b, ok := builds[p.Res(conts[0][j])]
		if !ok {
			continue
		}
		n, ok := constLen(b)
		if !ok {
			continue // (1)
		}
		ib, ok := builds[p.Res(s.Args[j])]
		if !ok {
			continue
		}
		if m, ok := constLen(ib); !ok || m != n {
			continue // (2)
		}
		if PlantSpareUnowned || p.endsInItsRound(s, j) { // (3)
			out.Spare[j] = SpareBuild{Build: b, Len: n}
		}
	}
}

// endsInItsRound says the table l's j-th parameter holds ends with the round.
func (p *Plan) endsInItsRound(l *ir.Stmt, j int) bool {
	if p.ends == nil {
		p.ends = ir.EndsInItsRound(p.Tg, p.F)
	}
	return p.ends(l, j)
}

// PlantSpareUnowned writes into a loop's last table whoever has it (TestALoopsTableThatIsKeptIsNotWrittenAgain).
var PlantSpareUnowned bool

// ---------------------------------------------------------------- expressions (L10)

// Speller is a host's spelling of the operations an expression tree may hold.
type Speller interface {
	// Op spells an integer operation or comparison, "" if the host has none.
	Op(s *ir.Stmt, args []string) string
	// Index spells the table read s, s.Args[0] at s.Args[1], spelled t and i.
	Index(s *ir.Stmt, t, i string) string
	// Len spells a length.
	Len(v ir.V, t string) string
	// Call spells a pure call with one result, "" if it cannot be an
	// expression.
	Call(s *ir.Stmt, args []string) string
	// Or and And spell the connectives.
	Or(a, b string) string
	And(a, b string) string
	// Cond spells a conditional EXPRESSION, the coproduct as a value, or ""
	// when the host has none (Go).
	Cond(c, a, b string) string
}

// Connective prints a boolean `if` with a literal arm as the operator it is
// (L10): (if c true E) is c ∨ E, and (if c E false) is c ∧ E, when E is an
// expression tree (pure, every value read once, no loop, no store). L6 lets a
// pure E run under the short circuit.
func (p *Plan) Connective(s *ir.Stmt, ref func(ir.V) string, sp Speller) (string, bool) {
	if len(s.Res) != 1 || p.F.Types[s.Res[0]] != "bool" {
		return "", false
	}
	return p.branchExpr(ref(s.Args[0]), s.Sub[0], s.Sub[1], ref, sp)
}

func (p *Plan) branchExpr(c string, th, el *ir.Region, ref func(ir.V) string, sp Speller) (string, bool) {
	lit := func(r *ir.Region) (bool, bool) {
		if r.T != ir.TYield || len(r.Args) != 1 {
			return false, false
		}
		for i := range r.Stmts {
			if r.Stmts[i].Op != ir.OConst {
				return false, false
			}
		}
		d := p.Const[p.Res(r.Args[0])]
		if d == nil || d.Kind != core.KBool {
			return false, false
		}
		return d.IsTrue(), true
	}
	if b, ok := lit(th); ok && b {
		if e, ok := p.ExprOf(el, ref, sp); ok {
			return sp.Or(c, e), true
		}
	}
	if b, ok := lit(el); ok && !b {
		if e, ok := p.ExprOf(th, ref, sp); ok {
			return sp.And(c, e), true
		}
	}
	// (if c false true) is ¬c: the coproduct's swap, where the host has it.
	if n, ok := sp.(Negator); ok {
		if bt, ok := lit(th); ok && !bt {
			if be, ok := lit(el); ok && be {
				return n.Not(c), true
			}
		}
	}
	return "", false
}

// Folder is a Speller that writes some closed values as their literals: to an expression tree such a value is a constant, read
// through the printer's ref, never spelled from its definition.
type Folder interface {
	Folded(v ir.V) bool
}

// Negator is a Speller whose host has boolean negation.
type Negator interface {
	Not(c string) string
}

// BranchConnective is a branch TERMINATOR whose arms each yield one boolean,
// as one expression: c || E, c && E or ¬c. It is Connective for the shape
// case-of-case leaves at a tail, where the continuation was copied into both
// arms and so there is no `if` statement to rewrite (L10).
func (p *Plan) BranchConnective(r *ir.Region, ref func(ir.V) string, sp Speller) (string, bool) {
	if r.T != ir.TBranch || !yieldsBool(p, r.Then) || !yieldsBool(p, r.Else) {
		return "", false
	}
	return p.branchExpr(ref(r.Cond), r.Then, r.Else, ref, sp)
}

// yieldsBool: r yields exactly one boolean.
func yieldsBool(p *Plan, r *ir.Region) bool {
	return r.T == ir.TYield && len(r.Args) == 1 && p.F.Types[p.Res(r.Args[0])] == "bool"
}

// ExprOf is a region's value as one expression, when the region is an
// expression tree.
func (p *Plan) ExprOf(r *ir.Region, outer func(ir.V) string, sp Speller) (string, bool) {
	if !(r.T == ir.TYield && len(r.Args) == 1) && r.T != ir.TBranch {
		return "", false
	}
	exprs := map[ir.V]string{}
	arg := func(v ir.V) string {
		if e, ok := exprs[p.Res(v)]; ok {
			return e
		}
		return outer(v)
	}
	args := func(vs []ir.V) []string {
		out := make([]string, len(vs))
		for k, a := range vs {
			out[k] = arg(a)
		}
		return out
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		once := len(s.Res) == 1 && p.Uses[p.Res(s.Res[0])] == 1
		var e string
		folded := false
		if fo, ok := sp.(Folder); ok && len(s.Res) == 1 {
			folded = fo.Folded(s.Res[0])
		}
		switch {
		case s.Op == ir.OConst || folded:
			continue
		case !once:
			return "", false
		case s.Op.IsCmp() || (s.Op.IsArith() && s.Mode != ir.MTrap):
			e = sp.Op(s, args(s.Args))
		case s.Op == ir.OIndex:
			e = sp.Index(s, arg(s.Args[0]), arg(s.Args[1]))
		case s.Op == ir.OLen:
			e = sp.Len(s.Args[0], arg(s.Args[0]))
		case s.Op == ir.OCall:
			q := p.Tg.Prims.At(s.Name)
			if !q.Pure || q.Kind != "expr" || len(q.Results) >= 2 {
				return "", false
			}
			e = sp.Call(s, args(s.Args))
		case s.Op == ir.OIf:
			var ok bool
			if e, ok = p.Connective(s, arg, sp); !ok {
				// Not a connective: a conditional expression, where the host
				// has one and both arms are expression trees.
				a, okA := p.ExprOf(s.Sub[0], arg, sp)
				b, okB := p.ExprOf(s.Sub[1], arg, sp)
				if !okA || !okB {
					return "", false
				}
				if e = sp.Cond(arg(s.Args[0]), a, b); e == "" {
					return "", false
				}
			}
		default:
			return "", false
		}
		if e == "" {
			return "", false
		}
		exprs[s.Res[0]] = e
	}
	if r.T == ir.TBranch {
		if e, ok := p.branchExpr(arg(r.Cond), r.Then, r.Else, arg, sp); ok {
			return e, true
		}
		// A branch terminator whose arms are expression trees: a conditional
		// expression, where the host has one.
		a, okA := p.ExprOf(r.Then, arg, sp)
		b, okB := p.ExprOf(r.Else, arg, sp)
		if !okA || !okB {
			return "", false
		}
		if e := sp.Cond(arg(r.Cond), a, b); e != "" {
			return e, true
		}
		return "", false
	}
	return arg(r.Args[0]), true
}

// ---------------------------------------------------------------- the parallel move (spec §9.3)

// Moves sequentialises a parallel move dst[i] ← src[i] into ordinary
// assignments, with one temporary per cycle: Rideau, Serpette and Leroy,
// "Tilting at windmills with Coq: formal verification of a compilation
// algorithm for parallel moves" (JAR 41, 2008), the algorithm CompCert uses.
//
// A source is an EXPRESSION, not only a name (a printer may inline a value at
// its use, β for let), so the dependency is on its READ SET: the identifiers
// it mentions. A move whose destination no remaining source reads is emitted;
// when every remaining destination is read by another move, the moves form
// cycles, and one destination is saved into a temporary and renamed, as a
// whole identifier, in the remaining sources. Self-moves are dropped.
// Destinations must be distinct.
func Moves(dst, src []string, fresh func() string) [][2]string {
	type mv struct{ d, s string }
	var pend []mv
	for i := range dst {
		if dst[i] != "" && dst[i] != src[i] {
			pend = append(pend, mv{dst[i], src[i]})
		}
	}
	var out [][2]string
	read := func(x string, skip int) bool {
		for k, m := range pend {
			if k != skip && mentions(m.s, x) {
				return true
			}
		}
		return false
	}
	for len(pend) > 0 {
		progress := false
		for i := 0; i < len(pend); i++ {
			if !read(pend[i].d, i) {
				out = append(out, [2]string{pend[i].d, pend[i].s})
				pend = append(pend[:i], pend[i+1:]...)
				progress = true
				break
			}
		}
		if progress {
			continue
		}
		// Every destination is read by another move: a cycle. Save one.
		d := pend[0].d
		t := fresh()
		out = append(out, [2]string{t, d})
		for k := range pend {
			pend[k].s = rename(pend[k].s, d, t)
		}
	}
	return out
}

func identChar(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// mentions reports whether the expression s contains x as a whole identifier.
func mentions(s, x string) bool {
	for i := 0; i+len(x) <= len(s); i++ {
		if s[i:i+len(x)] == x && (i == 0 || !identChar(s[i-1])) && (i+len(x) == len(s) || !identChar(s[i+len(x)])) {
			return true
		}
	}
	return false
}

// rename replaces x by y wherever it occurs in s as a whole identifier.
func rename(s, x, y string) string {
	var b []byte
	for i := 0; i < len(s); {
		if i+len(x) <= len(s) && s[i:i+len(x)] == x && (i == 0 || !identChar(s[i-1])) && (i+len(x) == len(s) || !identChar(s[i+len(x)])) {
			b = append(b, y...)
			i += len(x)
			continue
		}
		b = append(b, s[i])
		i++
	}
	return string(b)
}

// ---------------------------------------------------------------- inlining (β for let)

// PlantUnreadReads counts what a statement nobody reads reads, so that a value read once more only there is given a variable (TestGuardsOverTheIntegers, beside golang.PlantChainPastAVariable).
var PlantUnreadReads bool

// PlantReadAtItsConsumer reads a value's site as the statement that consumes it, wherever
// that statement is printed (TestAReadIsPrintedBeforeTheStoreThatFollowsIt).
var PlantReadAtItsConsumer bool

// PlantLatentReadMoves moves a call past a store to what the function it is given reads, as before (TestACallReadsWhatItsFunctionReads).
var PlantLatentReadMoves bool

// Inlinable is the set of values a printer may write at their use instead of
// binding them. Substituting a pure, total value at its unique use is β for
// `let` (L1), and moving a central operation across others is L6, provided the
// move crosses no store the value could observe and does not carry the
// computation into a loop, which would repeat it. So v is inlinable when:
//   - it is an integer operation not in mode trap, a comparison, a length, a
//     read of a table that is not a buffer, or a pure host call with one result;
//   - it is read exactly once;
//   - that read is in the region that defines it (a statement's operand, a
//     terminator's argument, a branch's condition), not in a nested region.
//
// WHERE A VALUE IS PRINTED IS ITS SITE, and a read of a BUFFER is inlined only when
// no effect lies between it and its site: a store there would change what it reads
// (W7's order, carried by position here). The site of v is the place of the statement
// that reads it, and where that statement's own value is inlined, that value's site: a
// read inside a sum moves where the sum moves. So a region is taken backward, the
// consumer decided before what it consumes. What reads a buffer is an index into one,
// a host's call observing one (ADR 0069), and an `if` with either in an arm. A WINDOW
// INTO THE HOST'S MEMORY is read as a buffer is (windows below): a call may write it.
func (p *Plan) Inlinable() map[ir.V]bool {
	// reads says s, or a region of it, reads a buffer
	var reads func(s *ir.Stmt) bool
	out := map[ir.V]bool{}
	win := p.windows()
	isBuf := func(v ir.V) bool {
		t := p.F.Types[p.Res(v)]
		return len(t) >= 7 && t[:7] == "buffer " || win[v] || win[p.Res(v)]
	}
	isMap := func(v ir.V) bool { return strings.HasPrefix(p.F.Types[p.Res(v)], "map ") }
	var readsRegion func(r *ir.Region) bool
	readsRegion = func(r *ir.Region) bool {
		for i := range r.Stmts {
			if reads(&r.Stmts[i]) {
				return true
			}
		}
		return r.T == ir.TBranch && (readsRegion(r.Then) || readsRegion(r.Else))
	}
	// A CALL READS WHAT THE FUNCTION IT IS GIVEN READS, as it does what that function does (CallEffect): `i = strings.IndexFunc(s, fn(c) { c >= b[0] });
	// b[0] := 5` was written after the store, and so was one that asks an object after the call that changes it (ruleobject-2026-12-22)
	fns := map[ir.V]*ir.Region{}
	p.F.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ir.OFn && len(s.Res) > 0 && len(s.Sub) == 1 && !PlantLatentReadMoves {
				fns[p.Res(s.Res[0])] = s.Sub[0]
			}
		}
	})
	reads = func(s *ir.Stmt) bool {
		if s.Op == ir.OCellGet {
			return true
		}
		if s.Op == ir.OCall {
			for _, a := range s.Args {
				if f := fns[p.Res(a)]; f != nil && readsRegion(f) {
					return true
				}
			}
		}
		if s.Op == ir.OLen && isMap(s.Args[0]) {
			return true
		}
		if s.Op == ir.OIndex || s.Op == ir.OCall {
			for _, a := range s.Args {
				if isBuf(a) || s.Op == ir.OCall && p.object(a) {
					return true
				}
			}
		}
		for _, sub := range s.Sub {
			if readsRegion(sub) {
				return true
			}
		}
		return false
	}
	p.F.Walk(func(r *ir.Region) {
		local := map[ir.V]int{} // reads of each value within r itself, by what is printed: an assumption reads nothing
		for i := range r.Stmts {
			if !p.Live(&r.Stmts[i]) && !PlantUnreadReads {
				continue
			}
			for _, a := range r.Stmts[i].Args {
				local[p.Res(a)]++
			}
		}
		for _, a := range r.Args {
			local[p.Res(a)]++
		}
		if r.T == ir.TBranch {
			local[p.Res(r.Cond)]++
		}
		// useAt[v] is the index of the statement in r that reads v, or
		// len(r.Stmts) for the terminator.
		useAt := map[ir.V]int{}
		for i := range r.Stmts {
			if !p.Live(&r.Stmts[i]) && !PlantUnreadReads {
				continue
			}
			for _, a := range r.Stmts[i].Args {
				useAt[p.Res(a)] = i
			}
		}
		for _, a := range r.Args {
			useAt[p.Res(a)] = len(r.Stmts)
		}
		if r.T == ir.TBranch {
			useAt[p.Res(r.Cond)] = len(r.Stmts)
		}
		// quiet: no statement strictly between i and j has an effect, so no
		// store can come between a read defined at i and its use at j.
		quiet := func(i, j int) bool { return p.Still(r, i, j) }
		site := map[ir.V]int{}
		siteOf := func(v ir.V) int {
			u := useAt[v]
			if u < len(r.Stmts) && !PlantReadAtItsConsumer {
				if c := &r.Stmts[u]; len(c.Res) == 1 && out[c.Res[0]] {
					return site[c.Res[0]]
				}
			}
			return u
		}
		for i := len(r.Stmts) - 1; i >= 0; i-- {
			s := &r.Stmts[i]
			if len(s.Res) != 1 || p.Res(s.Res[0]) != s.Res[0] {
				continue
			}
			v := s.Res[0]
			if p.Uses[v] != 1 || local[v] != 1 {
				continue
			}
			at := siteOf(v)
			site[v] = at
			ok := false
			switch {
			case s.Op == ir.OLen && isMap(s.Args[0]) && !PlantReadAtItsConsumer:
				ok = quiet(i, at) // an insert changes it
			case s.Op.IsCmp(), s.Op.IsArith() && s.Mode != ir.MTrap, s.Op == ir.OLen:
				ok = true
			case s.Op == ir.OIndex:
				// A table's read moves freely; a BUFFER's or a window's only where no
				// effect lies between the read and its use, so no store can intervene.
				ok = !isBuf(s.Args[0]) || quiet(i, at)
			case s.Op == ir.OCall:
				q := p.Tg.Prims.At(s.Name)
				ok = q.Pure && q.Kind == "expr" && len(q.Results) < 2 && !p.CallEffect(s)
				if ok && reads(s) && !quiet(i, at) && !PlantReadAtItsConsumer {
					ok = false
				}
				// A BIGNUM IS AN OBJECT a destination form writes into, where the
				// target has them (ir/bigreuse.go), so a pure call reading one
				// is central only across no effect, like a buffer's read: moved
				// past `a.Add(b, a)`, `new(big.Int).Mul(a, b)` reads the new a.
				if ok && p.Tg.HasBigDest() && !quiet(i, at) {
					for _, a := range s.Args {
						if p.Tg.ValueType(p.F.Types[p.Res(a)]) == core.BigType {
							ok = false
						}
					}
				}
			case s.Op == ir.OIf:
				// A pure, total `if` is central too; it is inlined only if the
				// printer spells it as an expression (a connective or a
				// conditional), which is where its definition calls define.
				ok = p.PureRegion(s.Sub[0]) && p.PureRegion(s.Sub[1])
				if ok && reads(s) && !quiet(i, at) && !PlantReadAtItsConsumer {
					ok = false
				}
			}
			if ok {
				out[v] = true
			}
		}
	})
	return out
}

// object says v is of a host's object, or a table of them, whose memory a call may write though its name is the same value. A CALL DECLARED PURE IS A FUNCTION OF WHAT IT IS GIVEN, and an object is given as it is then: suffixarray's
// Lookup of an index, or Sprint of a buffer, written after the call that fills it, answered the new one (printermoves-2026-12-20). Which calls write which objects nothing says, so none is crossed. PlantObjectReadMoves.
func (p *Plan) object(v ir.V) bool {
	if PlantObjectReadMoves {
		return false
	}
	return p.Tg.Object(p.F.Types[p.Res(v)])
}

// PlantObjectReadMoves moves a pure call of a host's object past the calls that write it (TestAReadOfAnObjectStaysBeforeItsChange).
var PlantObjectReadMoves bool

// PlantWindowReadMoves moves a read of a host's window as a table's of the program, past the call that writes it
// (TestAWindowsReadStaysBeforeItsEnd).
var PlantWindowReadMoves bool

// Still says no statement of r strictly between the i-th and the j-th has an effect, so what the i-th reads is there to read at the j-th.
func (p *Plan) Still(r *ir.Region, i, j int) bool {
	for k := i + 1; k < j && k < len(r.Stmts); k++ {
		if p.effect(&r.Stmts[k]) {
			return false
		}
	}
	return true
}

// effect is whether a statement writes what another may read, or is a loop.
func (p *Plan) effect(s *ir.Stmt) bool {
	switch s.Op {
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg, ir.ODiv, ir.ORem, ir.OMod: // a trap here moves with the statement it is in, and a division is where its obligation holds
		return false
	}
	e := p.fx.Stmt(s)
	return e.Fixed() || e.Written || e.Stores || e.Makes || e.Loops || e.Partial
}

// windows are the values that may be a part of the host's memory (ADR 0191 item 2): what a call that is not pure answers where its
// declaration does not claim it new, and what a value flows to from there. W18 (ir/lent.go) has asked that each read of one come
// before the call that ends it, of the IR's order, so a printer keeps that order.
func (p *Plan) windows() map[ir.V]bool {
	out := map[ir.V]bool{}
	if PlantWindowReadMoves {
		return out
	}
	to := map[ir.V][]ir.V{}
	var todo []ir.V
	mark := func(v ir.V) {
		if !out[v] {
			out[v] = true
			todo = append(todo, v)
		}
	}
	edge := func(a, b ir.V) {
		if int(b) < len(p.F.Types) && p.Tg.HasMemory(p.F.Types[b]) {
			to[a] = append(to[a], b)
		}
	}
	edges := func(as, bs []ir.V) {
		for i, a := range as {
			if i < len(bs) {
				edge(a, bs[i])
			}
		}
	}
	p.F.Walk(func(r *ir.Region) {
		for _, pi := range r.Pis {
			edge(pi.Of, pi.V)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == ir.OCall {
				if q, ok := p.Tg.Prims.Get(s.Name); ok {
					for j, v := range s.Res {
						if p.Tg.Window(q, j) {
							mark(v)
						}
					}
				}
			}
			switch {
			case s.Op == ir.OLoop && len(s.Sub) == 1:
				edges(s.Args, s.Sub[0].Params)
				for _, as := range Exits(s.Sub[0], ir.TContinue) {
					edges(as, s.Sub[0].Params)
				}
				for _, as := range Exits(s.Sub[0], ir.TBreak) {
					edges(as, s.Res)
				}
			case s.Op == ir.OIf:
				for _, sub := range s.Sub {
					for _, as := range Exits(sub, ir.TYield) {
						edges(as, s.Res)
					}
				}
			default:
				for _, a := range s.Args {
					for _, v := range s.Res {
						edge(a, v)
					}
				}
			}
		}
	})
	for len(todo) > 0 {
		v := todo[0]
		todo = todo[1:]
		for _, b := range to[v] {
			mark(b)
		}
	}
	return out
}

// DropEmptyElse takes back the line `} else {` a printer has just written at this indentation: an arm that does
// nothing, closed next, is no arm (a statement's conditional, core/unitjoin.go).
func DropEmptyElse(b *strings.Builder, ind int) {
	last := strings.Repeat("\t", ind) + "} else {\n"
	if s := b.String(); strings.HasSuffix(s, "\n"+last) {
		b.Reset()
		b.WriteString(s[:len(s)-len(last)])
	}
}

// PlantNewNoSpare reads Rule R's build as a `build` alone, as before: the evaluator's buffer, a `new` frozen, takes no spare,
// and a loop of fixed limbs allocates at every iteration (TestABackEdgeBuildReusesTheLoopsStorage).
var PlantNewNoSpare bool

// bufferOrigins is the `new` each buffer value's storage was made by: a buffer is linear, one storage throughout its versions,
// so a `set` is its operand's, a loop's variable its initial value's, a loop's result its breaks' (all one), and a π its
// source's. nil where the trace ends elsewhere (a parameter, a host's table) or the versions disagree.
func bufferOrigins(f *ir.Func, defs map[ir.V]*ir.Stmt) func(ir.V) *ir.Stmt {
	param := map[ir.V]struct {
		loop *ir.Stmt
		i    int
	}{}
	pis := map[ir.V]ir.V{}
	f.Walk(func(r *ir.Region) {
		for _, pi := range r.Pis {
			pis[pi.V] = pi.Of
		}
		for k := range r.Stmts {
			l := &r.Stmts[k]
			if l.Op == ir.OLoop && len(l.Sub) == 1 {
				for i, q := range l.Sub[0].Params {
					param[q] = struct {
						loop *ir.Stmt
						i    int
					}{l, i}
				}
			}
		}
	})
	memo := map[ir.V]*ir.Stmt{}
	var origin func(x ir.V, depth int) *ir.Stmt
	origin = func(x ir.V, depth int) *ir.Stmt {
		if depth > 64 {
			return nil
		}
		if o, ok := memo[x]; ok {
			return o
		}
		memo[x] = nil // a cycle answers nothing
		var out *ir.Stmt
		if src, ok := pis[x]; ok {
			out = origin(src, depth+1)
		} else if lp, ok := param[x]; ok && lp.i < len(lp.loop.Args) {
			out = origin(lp.loop.Args[lp.i], depth+1)
		} else if e := defs[x]; e != nil {
			switch {
			case e.Op == ir.ONew && len(e.Res) == 1 && len(e.Args) == 1:
				out = e
			case e.Op == ir.OSet && len(e.Args) > 0:
				out = origin(e.Args[0], depth+1)
			case e.Op == ir.OLoop && len(e.Sub) == 1:
				k := -1
				for i, r := range e.Res {
					if r == x {
						k = i
					}
				}
				for n, b := range Exits(e.Sub[0], ir.TBreak) {
					if k < 0 || k >= len(b) {
						out = nil
						break
					}
					o := origin(b[k], depth+1)
					if o == nil || n > 0 && o != out {
						out = nil
						break
					}
					out = o
				}
			}
		}
		memo[x] = out
		return out
	}
	return func(x ir.V) *ir.Stmt { return origin(x, 0) }
}

// Words are the table literals a variadic call's list reads and
// nothing else does (spec/variadic.md §4). Go's spec builds a variadic call's
// slice from its arguments, and ECMA-262 spreads an array into them, so `f(a, b)` and `f([]T{a, b}...)` pass one value,
// and such a table is printed as the host's own call, at the call: the literal is
// pure and its elements are defined before it, so moving it to its one reader
// moves no effect. But an element written in the literal (inline) moves with it,
// so then the two stand in one region with no effect between (printermoves-2026-12-20).
func (p *Plan) Words(tg *emit.Target, inline map[ir.V]bool, static bool) map[ir.V]*ir.Stmt {
	type lit struct {
		s *ir.Stmt
		r *ir.Region
		i int
	}
	lits := map[ir.V]lit{}
	p.F.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if _, constant := ir.GlobalInts(s); s.Op == ir.OArray || constant && static {
				lits[s.Res[0]] = lit{s, r, i}
			}
		}
	})
	out := map[ir.V]*ir.Stmt{}
	p.F.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ir.OCall || !tg.Prims.At(s.Name).Variadic || len(s.Args) == 0 {
				continue
			}
			w := s.Args[len(s.Args)-1]
			if l := lits[w]; l.s != nil && p.Uses[p.Res(w)] == 1 && (l.r == r && p.Still(r, l.i, i) || !slices.ContainsFunc(l.s.Args, func(a ir.V) bool { return inline[p.Res(a)] })) {
				out[w] = l.s
			}
		}
	})
	return out
}

// Listed is a list call's text with its elements written in the spread's place, `f(x, a, b)` for `f(x, []T{a, b}...)` and for `f(x, ...[a, b])`, and what fills it.
func Listed(q emit.Prim, form string, before, elems []string) (string, []string) {
	hole := q.ListHole()
	spread := hole + "..."
	if !strings.Contains(form, spread) {
		spread = "..." + hole
	}
	switch {
	case len(elems) > 0:
		return strings.Replace(form, spread, hole, 1), append(before, strings.Join(elems, ", "))
	case strings.Contains(form, ", "+spread):
		return strings.Replace(form, ", "+spread, "", 1), before
	}
	return strings.Replace(form, spread, "", 1), before
}
