package eval

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// EVERY CLAIM WRITTEN IS ASKED (ADR 0294 step 3, docs/middle-research.md §2.5). The syntax numbers the claims a program writes (core/claimno.go), and here each number's end is kept: an
// instance of the claim was
//
//	proven            by the prover, by evaluation where it is known, or of every argument at its definition
//	asked at run time under -checked
//	believed          on the host's word: an entry point's parameter
//	refused           and the compile with it, which then tells nothing of the others
//	not reached       and what decided that says so: the test that chose the other arm, the crash before it, or that nothing calls its definition
//
// At the end of a compile that succeeds, a number with no end is a claim nothing was asked of: a fault of the compiler, told with the claim and its line. Twelve of the wrong answers of
// docs/wrong-answers.md were claims lost with nobody told.
//
// AN END IS WRITTEN BY WHO DECIDES, WHERE IT DECIDES, never by who meant to ask: beside the comparison of two kinds, not beside the call of it; by the prover when a claim is proven, not
// by the evaluator when it is stated. So a rule that is switched off, a statement pruned before it is decided, a question no one had an answer to, leaves the number open.
//
// A CLAIM OF A SET HAS PARTS, by the set's own form: a record's fields, a product's components, a table's elements, a map's keys and values, each with a kind, and a range where one is
// said. Each part needs its end, since what was forgotten was often one part: the elements of a record's table, a map's keys. A part no value has, an empty table's elements, a payload
// another constructor's, is asked by there being none.
//
// The least that is asked is one instance: that each call's was asked is not said here.

// endKey is one part of a claim: its number, the part's path in its set, and what is asked there.
type endKey struct {
	no   int64
	path string
	what endOf
}

type endOf byte

const (
	kind_  endOf = iota // the value is of the set's kind
	range_              // and in its range, or satisfies its formula
	kinds_              // the kinds of everything under the path
	whole_              // the ranges of everything under the path
)

type ledger struct {
	p    *Program
	ends map[endKey]*ir.End
	need map[int64][]claimPart // the parts of a binder's set, said where its mark is met
	seen map[int64]bool        // the claims not reached, by who decided so
	// entered are the definitions given arguments by code that runs, and ran the functions
	entered map[string]bool
	ran     map[int]bool
	// stored are the definitions proven whole by an earlier compile, whose body owes nothing more, and memo those called within one that was, whose arguments were asked of then too
	stored, memo map[string]bool
	// said are those whose result and `ensure` alone were, and whose body owes what it owes (verdict.go)
	said map[string]bool
	// left are the definitions whose claim no proof at their unknowns decides, and so each call's, each with why
	left map[string]bool
	// eachs are those whose claim was asked and not proven, so each call's to run (-checked) or to leave (a draft), and what it was
	eachs map[string]error
	// believed are the entry points, whose arguments the host answers for
	believed map[string]bool
	// hosts are the operations of the host's called, each its claims' first number, below 0
	hosts   map[string]int64
	hostsOf []hostOp
	given   map[string]int64 // and of the functions given as an object's methods
	givenOf []hostOp
	used    map[string]bool     // which of the two code that stands calls
	lifted  map[string][]string // the λs lifted out of each definition
	lastOf  int64
	log     []func() // what was written, each as it is unwritten, since the code that wrote it may yet be thrown away
	by      writer   // who writes now: the program, or a definition's proof
	writers writer   // and how many there have been
	byOf    map[any]writer
}

// WHAT IS STAGED AND THROWN AWAY ASKED NOTHING: a loop's body is staged at its first values, and again with each that changes a variable, and a claim true of the first was
// written as asked where the last lost it (claimends-2026-12-25). So the ledger is taken back with the code (snap, undo). A definition proven meanwhile is proven once, and what its proof
// writes stays: apart. PlantThrownAwayAsked.

// A THING WRITTEN STANDS WHILE ONE WRITING OF IT DOES. Of a definition tried and thrown away, inside which another was proven and kept, both had written that a claim was asked; the second found it written, and it went with the
// first: whether a program was told "a claim was asked of nobody" hung on what was in the store (ledger-2026-12-27). So a writing is its writer's, and a second one is written too. PlantWrittenOnce.

// writer is the program, 0, or a proof apart.
type writer int

// writes is what a thing already written or not, by who, becomes: written by who writes now, and unwritten with this writing, unless another came after it.
func (l *ledger) writes(is func() (bool, writer), set func(bool, writer)) {
	was, by := is()
	now := l.by
	if was && (by == now || PlantWrittenOnce) {
		return
	}
	set(true, now)
	l.log = append(l.log, func() {
		if _, at := is(); at == now || PlantWrittenOnce {
			set(was, by)
		}
	})
}

// PlantWrittenOnce writes nothing where a thing is written already (TestWhatIsWrittenStandsWhileAWritingDoes).
var PlantWrittenOnce bool

// at is how much is written.
func (l *ledger) at() int {
	if l == nil {
		return 0
	}
	return len(l.log)
}

// back unwrites what was written since n.
func (l *ledger) back(n int) {
	if l == nil || PlantThrownAwayAsked {
		return
	}
	for i := len(l.log) - 1; i >= n; i-- {
		l.log[i]()
	}
	l.log = l.log[:min(n, len(l.log))]
}

// apart begins what is decided once, whose writing stays whatever becomes of the code that asked.
func (l *ledger) apart() (end func()) {
	if l == nil {
		return func() {}
	}
	was, by := l.log, l.by
	l.writers++
	l.log, l.by = nil, l.writers
	return func() { l.log, l.by = was, by }
}

// PlantThrownAwayAsked keeps what was asked by code that was thrown away (TestWhatIsThrownAwayAskedNothing).
var PlantThrownAwayAsked bool

// put writes that k is so in a set of the ledger's.
func put[K comparable](l *ledger, m *map[K]bool, k K) {
	type of struct {
		m *map[K]bool
		k K
	}
	l.writes(func() (bool, writer) { return (*m)[k], l.byOf[of{m, k}] }, func(is bool, by writer) {
		if l.byOf == nil {
			l.byOf = map[any]writer{}
		}
		if l.byOf[of{m, k}] = by; is {
			(*m)[k] = true
		} else {
			delete(*m, k)
		}
	})
}

// hostOp is an operation called, and what it was called as.
type hostOp struct {
	name string
	p    emit.Prim
}

// claimPart is a part of a claim that needs an end.
type claimPart struct {
	path string
	what endOf
}

// asTable is a buffer's set as its table's: whose elements' it writes, or a map's.
func asTable(ty string) string {
	if t, ok := strings.CutPrefix(ty, "buffer "); ok && !strings.HasPrefix(t, "map ") {
		return "array " + t
	} else if ok {
		return t
	}
	return ty
}

func newLedger(p *Program) *ledger {
	return &ledger{p: p, ends: map[endKey]*ir.End{}, need: map[int64][]claimPart{}, seen: map[int64]bool{}, entered: map[string]bool{}, ran: map[int]bool{}, stored: map[string]bool{}, memo: map[string]bool{}, said: map[string]bool{},
		left: map[string]bool{}, eachs: map[string]error{}, believed: map[string]bool{}, hosts: map[string]int64{}, given: map[string]int64{}, used: map[string]bool{}}
}

// asked is the claim being asked: its number, 0 for none, the name its messages call it by, and the part in hand.
type asked struct {
	no   int64
	root string
	base string // the part root names
	path string
	kind bool // the part's kind has had an answer
}

// runs is whether what is staged here is code that runs, or a proof of it: a claim met anywhere else is another's to ask, a body's at unknowns its calls'.
func (e *ev) runs() bool {
	return e.prog.led != nil && e.logic == nil && !e.cur.closed && (!e.given_ || e.owesBody)
}

// paid is whether what is staged here has had its claims asked elsewhere: a body proven whole, by this compile or an earlier one.
// A host's operation called there is counted where the proof called it, which may be under another name: a table that is a part of a buffer here was a table there (emit/segment.go).
func (e *ev) paid() bool { return e.fromMemo || e.believed && !PlantBelievedCallCounted }

// PlantBelievedCallCounted counts a host's operation as called in a body whose claims its proof has asked, so a program is told of what was asked under another name (TestAPartsOperationIsAskedInItsProof).
var PlantBelievedCallCounted bool

// asks begins a claim, and gives back the one before it.
func (e *ev) asks(no int64, root string) asked {
	was := e.on
	e.on = asked{}
	if no != 0 && e.runs() {
		e.on = asked{no: no, root: root}
	}
	return was
}

// partAt is the part a message's name for it says, `r.lo` of r.
func (e *ev) partAt(param string) {
	if e.on.no != 0 {
		p, ok := strings.CutPrefix(param, e.on.root)
		if !ok || e.on.root == "" {
			p = ""
		}
		if p = e.on.base + p; p != e.on.path {
			e.on.path, e.on.kind = p, false
		}
	}
}

// into goes into a part of the claim, and gives back where it was.
func (e *ev) into(p string) (was asked) {
	was = e.on
	if e.on.no != 0 {
		e.on.path, e.on.kind = e.on.path+p, false
		e.on.base = e.on.path
	}
	return was
}

func (l *ledger) end(k endKey) *ir.End {
	x := l.ends[k]
	if x == nil {
		x = &ir.End{}
		by := writer(0)
		x.Told = func() {
			l.writes(func() (bool, writer) { return x.Done, by }, func(is bool, w writer) { x.Done, by = is, w })
		}
		l.ends[k] = x
	}
	return x
}

// ended writes that the part in hand has its end.
func (e *ev) ended(what endOf) {
	if e.on.no != 0 {
		e.prog.led.end(endKey{e.on.no, e.on.path, what}).Is()
		if what == kind_ || what == kinds_ {
			e.on.kind = true
		}
	}
}

// ends is the end of the part in hand, for who decides it to write; nil where there is none.
func (e *ev) ends(what endOf) *ir.End {
	if e.on.no == 0 {
		return nil
	}
	return e.prog.led.end(endKey{e.on.no, e.on.path, what})
}

// nothingIn writes that no value has the part p: an empty table's elements, a payload another constructor's.
func (e *ev) nothingIn(p string) {
	was := e.into(p)
	e.ended(kinds_)
	e.ended(whole_)
	e.on = was
}

// owedHere is the end a claim about to be stated has, of the part in hand: its range, or everything of it.
func (e *ev) owedHere() *ir.End {
	if e.deep {
		return e.ends(whole_)
	}
	return e.ends(range_)
}

// owedUnless is owedHere of a claim that is owed: one taken as known, in a body proven whole or staged again, was owed where it was proven.
func (e *ev) owedUnless() *ir.End {
	if e.takes() {
		return nil
	}
	return e.owedHere()
}

// peek is what a place holds, read for a claim and by no code of the program's, whose own loads stay where it reads (ir/reread.go).
func (e *ev) peek(v Val) Val {
	if _, ok := v.(place); !ok {
		return v
	}
	was, from := e.loaded, e.b.Next()
	e.loaded = maps.Clone(was)
	defer func() { e.loaded = was }()
	x := e.read(v)
	e.b.ReadForClaim(from)
	return x
}

// kindLeft asks of the typing what the evaluator does not know of a value's kind: nobody had.
func (e *ev) kindLeft(v Val, ty, where string) {
	if e.on.no == 0 || e.on.kind && !e.everyKind || e.cur.closed || ty == "" || ty == "any" || PlantKindLeftUnasked {
		return
	}
	ty, cell := strings.CutPrefix(ty, "cell ") // or what a reference to one was made of
	x := e.peek(v)
	if _, ok := v.(place); (ok || cell) && !(e.sortOf(x) == "num" && e.kindOf(ty) == "int") { // a cell whose numbers a loop adds to is of numbers, and of integers where its typing says so
		if e.ofKind(x, ty, where); e.on.kind && !e.everyKind {
			return
		}
	}
	if w, ok := x.(tab); ok && len(w.cols) == 1 {
		x = w.cols[0]
		ty = e.asItLies(w, ty)
	}
	if w, ok := x.(mapv); ok {
		x = w.v
	}
	if d, ok := x.(dyn); ok && d.v >= 0 {
		e.b.OwesSortFor(d.v, ty, where+": "+e.nameOf(v), e.line, e.ends(kinds_))
	}
}

// rowOf is a table's element, or a buffer's.
func rowOf(ty string) string {
	if el := core.ArrayElem(ty); el != "" {
		return el
	}
	return strings.TrimPrefix(ty, "buffer ")
}

// asItLies is the set a table's one column is to be in, for the table to be in ty. A TABLE OF ROWS IN ONE COLUMN IS ASKED AS IT LIES: an unknown table of records of numbers is one table of them all, and asked whether that is a table of records it was
// Array(Int), so no definition that handed such a table on was proven by itself, and each was proven again at every call (verdicts-2027-01-01). Of rows of another size ty stays, and is refused. PlantRowsAskedAsColumn.
func (e *ev) asItLies(w tab, ty string) string {
	if u := e.tg.UnfoldType("", ty); w.strided && !PlantRowsAskedAsColumn && len(atoms(w.shape)) == len(leaves(rowOf(u))) {
		if ls := leaves(rowOf(u)); e.tg.IsHostDouble(ls[0]) && !slices.ContainsFunc(ls, func(l string) bool { return l != ls[0] }) {
			return strings.TrimSuffix(u, rowOf(u)) + ls[0] // C's floats, side by side
		}
		return flatTable(u, ty)
	}
	return ty
}

// PlantRowsAskedAsColumn asks of a table of rows in one column whether that column is a table of rows, as before (TestATableOfRecordsIsHandedOn).
var PlantRowsAskedAsColumn bool

// PlantKindLeftUnasked asks nothing more of a value whose kind is not known as it is staged (TestEveryClaimWrittenIsAsked).
var PlantKindLeftUnasked bool

// notReached writes that a claim is met where nothing runs.
func (e *ev) notReached(no int64) bool {
	if no != 0 && e.prog.led != nil && e.logic == nil && e.cur.closed {
		put(e.prog.led, &e.prog.led.seen, no)
		return true
	}
	return false
}

// notTaken writes that the claims of an arm are not reached, its test being known the other way.
func (e *ev) notTaken(arm span) {
	if l := e.prog.led; l != nil && e.logic == nil && arm.to > arm.from {
		for _, no := range e.rd.marks[arm.from:arm.to] {
			put(l, &l.seen, no)
		}
	}
}

// chosen is a choice by what its test is, the claims of an arm the test leaves out not reached.
func (e *ev) chosen(t If, c Val, a, b func() Val) Val {
	if e.prog.led == nil || e.logic != nil || t.inB.to == t.inA.from {
		return e.branch(c, a, b)
	}
	inA, inB := false, false
	v := e.branch(c, func() Val { inA = true; return a() }, func() Val { inB = true; return b() })
	if inA && !inB {
		e.notTaken(t.inB)
	}
	if inB && !inA {
		e.notTaken(t.inA)
	}
	return v
}

// clauseKept writes that a function's `receive` is asked of who begins it as a process or calls it under the same clause: what is sent it is then asked of who sends.
func (e *ev) clauseKept(sig *core.Sig) {
	if sig != nil && sig.TakesNo != 0 && e.runs() {
		e.prog.led.end(endKey{sig.TakesNo, "", range_}).Is()
	}
}

// mark is a binder's claim met, `x ∈ S = e`: its number is asked, and what it needs is the parts of the set its mark says.
func (e *ev) mark(no int64, ty, root string) asked {
	if no != 0 && !e.notReached(no) && e.runs() && e.prog.led.need[no] == nil {
		e.prog.led.need[no] = []claimPart{}
		e.prog.claimParts(ty, "", &e.prog.led.need, no)
	}
	return e.asks(no, root)
}

// enters writes that code that runs gives a function its arguments.
func (e *ev) enters(f clo) {
	l := e.prog.led
	if l == nil || !e.runs() {
		return
	}
	if f.def != "" {
		put(l, &l.entered, f.def)
		if e.fromMemo {
			put(l, &l.memo, f.def)
		}
	}
	if f.lam.marks.to > f.lam.marks.from {
		put(l, &l.ran, f.lam.id)
	}
}

// theorem is ir.Theorem of a definition's proof, whose answer from before is an instance of every claim the definition writes. PlantMemoKeepsALoss.
func (p *Program) theorem(name, text string, prove func() bool) (ok bool) {
	asked, lost := false, false
	if n := p.led.at(); p.led != nil { // a proof that fails asked nothing, and called nothing
		defer func() {
			if asked && !ok {
				p.led.back(n)
			}
		}()
	}
	held := ir.Theorem(p.Target, name, text, func() (bool, bool) { // every asking is a trial: what fails is proven at each call
		asked = true
		defer p.proves(name)()
		ok := prove()
		lost = ok && p.led != nil && !PlantMemoKeepsALoss && p.led.lost(name, true) != nil
		return ok && !lost, !ok
	})
	ok = held || lost // a proof that lost a claim is kept for nobody, and the end of this compile tells of the claim
	if ok && !asked && p.led != nil {
		put(p.led, &p.led.stored, name)
	}
	return ok
}

// PlantMemoKeepsALoss stores a definition's proof that asked nothing of one of its claims (TestAProofThatLostAClaimIsNotKept).
var PlantMemoKeepsALoss bool

// hostArgs is more arguments than an operation has.
const hostArgs = 256

// argNo is the number of an operation's i-th argument's set, and ansNo that of what a function given there answers; its `where`'s is no.
func argNo(no int64, i int) int64 { return no - 1 - 2*int64(i) }
func ansNo(no int64, i int) int64 { return no - 2 - 2*int64(i) }

// nosOf are the numbers of a definition's result and `ensure`. A function given as an object's method owes the method's header (object.go), which is a declaration's: numbered where it
// is given.
func (e *ev) nosOf(name string, sig *core.Sig) (result, ensure int64) {
	l := e.prog.led
	if _, _, given := emit.GivenAs(name); !given || l == nil || !e.runs() {
		return sig.ResultNo, sig.EnsureNo
	}
	if !e.paid() {
		put(l, &l.used, name)
	}
	no, ok := l.given[name]
	if !ok {
		no = l.lastOf - 1
		l.lastOf -= 2
		l.given[name] = no
		l.givenOf = append(l.givenOf, hostOp{name: name})
		l.need[no] = l.resultParts(sig)
		if sig.Stated() != nil {
			l.need[no-1] = ensureParts(sig)
		}
	}
	return no, no - 1
}

// hostNo is the number of the first of a host's operation's claims: its arguments', then its `where`, then its functions' answers. They are its declaration's, so they are counted where
// it is called.
func (l *ledger) hostNo(name string, p emit.Prim, proven bool) int64 {
	name, _, _ = strings.Cut(name, emit.LendSuffix) // one operation, however its buffers are lent it
	if !proven {                                    // by a compile before this one
		put(l, &l.used, name)
	}
	if no, ok := l.hosts[name]; ok {
		return no
	}
	no := l.lastOf - 1
	l.hosts[name], l.lastOf = no, no-2*hostArgs
	l.hostsOf = append(l.hostsOf, hostOp{name, p})
	set := func(no int64, ty string) {
		if strings.Contains(ty, "|") { // a union of ranges, one formula
			l.need[no] = []claimPart{{"", range_}}
			return
		}
		l.p.claimParts(ty, "", &l.need, no)
	}
	for i, ty := range p.Args {
		if i < len(p.Bounds) && p.Bounds[i] != "" {
			ty = p.Bounds[i]
		}
		if q, ok := strings.CutPrefix(ty, core.CallbackPrefix); ok {
			if d, _, ok := l.p.Target.CallbackDecl(q); ok && !emit.IsObjectClaim(q) { // a method's answer is owed under the method's header (nosOf)
				for j, r := range emit.AnswerSets(d.Result) {
					var at = map[int64][]claimPart{}
					l.p.claimParts(r, fmt.Sprintf("#%d", j+1), &at, 0)
					l.need[ansNo(no, i)] = append(l.need[ansNo(no, i)], at[0]...)
				}
			}
			continue
		}
		set(argNo(no, i), ty)
	}
	if p.Where != nil {
		l.need[no] = []claimPart{{"", range_}}
	}
	return no
}

// claimParts are the parts of a set that need an end, by the set's form alone.
func (p *Program) claimParts(ty, path string, out *map[int64][]claimPart, no int64) {
	add := func(w endOf) { (*out)[no] = append((*out)[no], claimPart{path, w}) }
	if ty = strings.TrimPrefix(ty, "cell "); ty == "" || ty == "any" || p.Target.IsEmptyInterface(ty) {
		return
	}
	ty = p.denotes(asTable(ty))
	if ty == "any" || p.Target.IsEmptyInterface(ty) {
		return
	}
	add(kind_)
	if v, ok := p.variant(ty); ok {
		for j, s := range v.slots {
			if len(v.of[j]) == 0 {
				continue
			}
			if v.unit[j] {
				s = core.UnitType
			}
			p.claimParts(s, path+"'"+v.of[j][0].name, out, no)
		}
		return
	}
	switch {
	case core.IsRecord(ty):
		ls, ts := core.RecordFields(ty)
		for i, l := range ls {
			p.claimParts(ts[i], path+"."+l, out, no)
		}
		return
	case core.ProdTypes(ty) != nil:
		for i, c := range core.ProdTypes(ty) {
			p.claimParts(c, fmt.Sprintf("%s.%d", path, i+1), out, no)
		}
		return
	}
	if k, x, ok := core.MapTypes(ty); ok {
		p.claimParts(k, path+"[k]", out, no)
		p.claimParts(x, path+"[v]", out, no)
		return
	}
	if el := core.ArrayElem(ty); el != "" {
		p.claimParts(el, path+"[]", out, no)
		return
	}
	if lo, hi, ok := core.RangeEnds(ty); ok && (lo != nil || hi != nil) || ofNumbers(ty) {
		add(range_)
	}
}

// has is whether a part of a claim has its end, its own or that of what it is under.
func (l *ledger) has(no int64, q claimPart) bool {
	done := func(path string, w endOf) bool {
		x := l.ends[endKey{no, path, w}]
		return x != nil && x.Done
	}
	if done(q.path, q.what) {
		return true
	}
	for at := q.path; ; {
		if q.what == range_ && done(at, whole_) || q.what == kind_ && done(at, kinds_) {
			return true
		}
		if at == "" {
			return false
		}
		at = at[:max(strings.LastIndexAny(at, ".['#"), 0)]
	}
}

// open are the parts of a claim with no end.
func (l *ledger) open(no int64, parts []claimPart) (out []claimPart) {
	for _, q := range parts {
		if !l.has(no, q) {
			out = append(out, q)
		}
	}
	return out
}

// asksOf are the parts a claim written needs, those its definition's not being called leaves out, and whether anything is to be asked of it at all.
func (l *ledger) asksOf(w core.Written, home string, proof bool) []claimPart {
	p := l.p
	sig := p.Sigs[home]
	called := (l.entered[home] || l.believed[home]) && !proof
	formula := []claimPart{{"", range_}}
	set := func(ty, path string) []claimPart {
		out := map[int64][]claimPart{}
		p.claimParts(ty, path, &out, 0)
		return out[0]
	}
	switch w.Kind {
	case core.ClaimOfParam:
		if !called || l.believed[home] && !l.entered[home] { // or believed, on the word of who calls an entry point
			return nil
		}
		for _, q := range sig.Params {
			if q.No == w.No {
				if q.Arrow != nil {
					return []claimPart{{"", kind_}}
				}
				return set(q.Type, "")
			}
		}
	case core.ClaimOfWhere:
		if !called || !l.entered[home] || w.Maybe && sig.Written == nil {
			return nil
		}
		return formula
	case core.ClaimOfReceive:
		if !called {
			return nil
		}
		return formula
	case core.ClaimOfResult:
		if p.Logic[home] != "" { // a lemma's (), and a spec's, whose terms are the logic's to be of a sort
			return nil
		}
		ps := l.resultParts(sig)
		if called {
			return ps
		}
		// WHAT NOTHING CALLS HAS ITS RESULT'S RANGES DECIDED ALL THE SAME (ADR 0072), and its kind at its calls, but where its claim is each call's
		if l.left[home] || p.Logic[home] != "" {
			return nil
		}
		return slices.DeleteFunc(ps, func(q claimPart) bool { return q.what != range_ })
	case core.ClaimOfEnsure:
		if w.Maybe && sig.Stated() == nil || !called && l.left[home] {
			return nil
		}
		return ensureParts(sig)
	case core.ClaimOfBinder:
		if l.away(w.No, home, proof) {
			return nil
		}
		ps, met := l.need[w.No]
		if !met {
			ps = []claimPart{{"", kind_}}
		}
		if w.Formula {
			ps = append(slices.Clone(ps), claimPart{"[φ]", range_})
		}
		return ps
	default:
		if l.away(w.No, home, proof) {
			return nil
		}
		return formula
	}
	return formula
}

// resultParts are the parts of a header's result: each's own where it has several.
func (l *ledger) resultParts(sig *core.Sig) []claimPart {
	sets := sig.Whole
	if len(sets) == 0 {
		sets = sig.Results
	}
	if len(sets) == 0 {
		sets = []string{sig.Result}
	}
	out := map[int64][]claimPart{}
	for i, s := range sets {
		at := ""
		if len(sets) > 1 {
			at = fmt.Sprintf("#%d", i+1)
		}
		l.p.claimParts(s, at, &out, 0)
	}
	return out[0]
}

// ensureParts are an `ensure`'s: what it says of memory, asked apart (ir/given.go), and the rest.
func ensureParts(sig *core.Sig) (ps []claimPart) {
	mem, rest := false, sig.Stated() == nil
	if !rest {
		for _, c := range whole(sig.Stated()) {
			if _, _, ok := core.Given(c); ok {
				mem = true
			} else {
				rest = true
			}
		}
	}
	if mem {
		ps = append(ps, claimPart{"[mem]", range_})
	}
	if rest {
		ps = append(ps, claimPart{"", range_})
	}
	return ps
}

// away is whether the code a claim is written in is not reached: its definition is called by nothing, or the function it is in.
func (l *ledger) away(no int64, home string, proof bool) bool {
	if d := l.p.Defs[home]; d != nil && d.Kind == core.KFn {
		if !l.entered[home] && !l.believed[home] && !proof {
			return true
		}
	} else if l.p.Logic[home] != "" {
		return true
	}
	root := 0
	if f, ok := l.p.rd.memo[l.p.Defs[home]].(Lam); ok {
		root = f.id
	}
	for i, m := range l.p.rd.marks {
		if m != no {
			continue
		}
		for _, f := range l.p.rd.fnsAt {
			if f.from <= int32(i) && int32(i) < f.to && f.id != root && !l.ran[f.id] {
				return true
			}
		}
	}
	return false
}

// homes finds the definition each claim of name is a header's or a body's of: name itself, or a λ lifted out of it.
func (l *ledger) homes(name string, lifted []string) map[int64]string {
	out := map[int64]string{}
	var walk func(t *core.Term, n string)
	walk = func(t *core.Term, n string) {
		if t == nil {
			return
		}
		if t.Int != 0 && (t.Kind == core.KStr || t.Kind == core.KName) {
			out[t.Int] = n
		}
		for _, k := range t.Kids {
			walk(k, n)
		}
	}
	for _, n := range append([]string{name}, lifted...) {
		walk(l.p.Defs[n], n)
		if s := l.p.Sigs[n]; s != nil {
			for _, q := range s.Params {
				out[q.No] = n
			}
			out[s.WhereNo], out[s.ResultNo], out[s.EnsureNo], out[s.TakesNo] = n, n, n, n
		}
	}
	return out
}

// lost is the claims name writes that have no end, nil where every one has.
//
// Of a proof of its whole body (proof), what the body owes and not what its caller does: a call it is asked for in the middle of has not paid yet.
func (l *ledger) lost(name string, proof bool) (out []lostClaim) {
	ws := l.p.Written[name]
	if len(ws) == 0 {
		return nil
	}
	if l.lifted == nil {
		l.lifted = map[string][]string{}
		for n := range l.p.Defs {
			if of := core.LiftedOutOf(n); of != "" {
				l.lifted[of] = append(l.lifted[of], n)
			}
		}
	}
	home := l.homes(name, l.lifted[name])
	for _, w := range ws {
		if l.seen[w.No] {
			continue
		}
		h, ok := home[w.No]
		if !ok { // the number is on nothing the compiler was given
			out = append(out, lostClaim{w, nil})
			continue
		}
		if len(l.p.familyAt(h)) > 0 { // each member's are its own (family.go)
			continue
		}
		if l.memo[h] || l.stored[h] && w.Kind != core.ClaimOfParam && w.Kind != core.ClaimOfWhere && w.Kind != core.ClaimOfReceive {
			continue
		}
		if l.said[h] && (w.Kind == core.ClaimOfResult || w.Kind == core.ClaimOfEnsure) {
			continue
		}
		if ps := l.open(w.No, l.asksOf(w, h, proof)); len(ps) > 0 {
			out = append(out, lostClaim{w, ps})
		}
	}
	return out
}

// lostClaim is a claim with no end, and which of its parts.
type lostClaim struct {
	core.Written
	parts []claimPart
}

func (c lostClaim) says() string {
	s := c.Says()
	var at []string
	for _, q := range c.parts {
		if q.path != "" {
			q.path += ", "
		}
		at = append(at, q.path+[...]string{"its kind", "its range"}[q.what])
	}
	if len(at) > 0 && c.Kind != core.ClaimOfEnsure {
		s += " (" + strings.Join(at, "; ") + ")"
	}
	return s
}

// PlantUnaskedUntold tells nothing of a claim nothing was asked of (TestEveryClaimWrittenIsAsked).
var PlantUnaskedUntold bool

// ToldUnderPlants tells it while a fault is planted too. A fault's own test asks what the program does without the rule, and a lost claim told would be another rule's answer: so only a test that asks for the telling
// has it. No fault is planted in a compiler that ships, and there it is always told.
var ToldUnderPlants bool

// uncalled ends the claim of a definition that is each call's and has no call: A FUNCTION WRITTEN AND NOT YET CALLED is what a program half written holds. No code of it is made, so there is nothing to run and nothing rests on it: a draft
// names its claim, and one seen to be false is refused, as it is where it is called.
func (l *ledger) uncalled() error {
	if l == nil {
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(l.eachs)) {
		if why := l.eachs[name]; !l.entered[name] && !l.believed[name] {
			if c := new(ir.ClaimRefused); errors.As(why, &c) && (c.Ran || c.False()) {
				return why
			}
			if d := l.p.Resolved.Draft; d.Runs() {
				said, _, _ := strings.Cut(why.Error(), "\n")
				d.Leave("uncalled "+name, said+": nothing calls it")
			}
		}
	}
	return nil
}

// balance is the end of a compile that succeeds: every claim of the program, and of what it calls, has an end.
func (l *ledger) balance() error {
	if err := l.uncalled(); err != nil {
		return err
	}
	if l == nil || PlantUnaskedUntold || !ToldUnderPlants && core.ActivePlants() != "" {
		return nil
	}
	p := l.p
	var ns []string
	for n := range p.Written {
		if !p.Library(n) || l.entered[n] {
			ns = append(ns, n)
		}
	}
	sort.Strings(ns)
	var said []string
	for _, n := range ns {
		for _, c := range l.lost(n, false) {
			said = append(said, fmt.Sprintf("%s, line %d: %s", core.ShowName(n), c.Line, c.says()))
		}
	}
	for _, h := range l.hostsOf {
		n, pr := h.name, h.p
		if !l.used[n] {
			continue
		}
		no := l.hosts[n]
		for i := range pr.Args {
			if ps := l.open(argNo(no, i), l.need[argNo(no, i)]); len(ps) > 0 {
				said = append(said, fmt.Sprintf("%s: %s", core.ShowName(n), lostClaim{core.Written{Kind: core.ClaimOfParam, Name: fmt.Sprintf("argument %d", i+1)}, ps}.says()))
			}
			at := ansNo(no, i)
			if ps := l.open(at, l.need[at]); len(ps) > 0 && !l.seen[at] { // seen is of a function that never answers
				said = append(said, fmt.Sprintf("%s: %s", core.ShowName(n), lostClaim{core.Written{Kind: core.ClaimOfResult}, ps}.says()+" of the function given it"))
			}
		}
		if ps := l.open(no, l.need[no]); len(ps) > 0 {
			said = append(said, fmt.Sprintf("%s: its `where`", core.ShowName(n)))
		}
	}
	for _, g := range l.givenOf {
		if !l.used[g.name] {
			continue
		}
		no := l.given[g.name]
		if ps := l.open(no, l.need[no]); len(ps) > 0 {
			said = append(said, fmt.Sprintf("%s: %s", core.ShowName(g.name), lostClaim{core.Written{Kind: core.ClaimOfResult}, ps}.says()))
		}
		if ps := l.open(no-1, l.need[no-1]); len(ps) > 0 {
			said = append(said, fmt.Sprintf("%s: %s", core.ShowName(g.name), lostClaim{core.Written{Kind: core.ClaimOfEnsure}, ps}.says()))
		}
	}
	if len(said) == 0 {
		return nil
	}
	return lostClaims(strings.Join(said, "; "))
}

// lostClaims is what is said of the claims with no end. It is a fault of this compiler and no verdict on the program, so no second way to compile it is tried, which would hide it.
type lostClaims string

func (l lostClaims) Error() string {
	return "internal: a claim was asked of nobody, and whether it holds is not known (ADR 0294): " + string(l)
}
