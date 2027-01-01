package eval

import (
	"fmt"
	"hash/fnv"
	"math/big"
	"reflect"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/tally"
)

// during is what holds while a part of a program is staged, and ends with it: set where the part begins and set back where it is done. A PART GIVEN UP IS DONE TOO (2026-12-27): a panic passes every line that
// sets it back, and who catches it goes on with another try. So a catch puts back the whole of it, and never a list of its own: staticLoop's had none, and a loop whose first try was given up inside a body proven
// whole was staged again with every claim believed, and all after it (wrong-answers.md). TestEveryCatchPutsBackWhatHeld reads that each does.
type during struct {
	node        int    // the application being applied, its node in the program's text (factor.go)
	zeroAt      string // a record's zero being made: what a component with none is said as
	zeroC       bool   // a C struct's zero being made: its bytes', a table field's the empty table
	shaping     int    // inside joinShape: a literal's elements, joined for their shape, are no choice's arms
	asMap       bool   // the arms joined are maps already (asMaps)
	depth       int
	logic       *claimant        // the formula being made, where a tree means one (logic.go)
	around      *claimant        // the claim being made, where its table is made before it too (ruled)
	invAt       *invariantAt     // the invariant being owed, and at what (draft.go)
	inInvariant bool             // a loop's invariant is being decided (ADR 0200 item 6)
	on          asked            // the claim being asked, and its part in hand (ledger.go)
	deep        bool             // and what is owed next is everything of that part
	fromMemo    bool             // in a body a proof of before stands for
	defs        int              // how many definitions the point is in, the entry point not counted
	valued      bool             // a table's entries are being computed, and their code is no program's: no call of theirs is a block, its constants run-time values so that calls share it
	perhapsNone bool             // in the rule of a table that may have no entries (falseHere)
	noRun       bool             // what the primitive being applied requires is false, so no run applies it (falseHere)
	given_      bool             // a definition's body at unknowns: what it owes is its calls'
	owesBody    bool             // and its body's claims are owed there, all of them (whole),
	believed    bool             // and taken at a call of it
	ofBody      bool             // a body compiled once, of whatever process calls it (bodyOf)
	asked       *emit.Target     // the program's target, while a run is declared by another (notation.go, machine)
	inRun       bool             // a notation's application is staged, which is run and not printed (notation.go)
	promises    bool             // where its `ensure` is all the call has of the proof (unneeded)
	owning      bool             // a table's own elements are being stated (ownElements),
	assuming    bool             // a formula being made is assumed, not owed (elems: logic.go)
	byCode      *coded           // a claim being proven at its elements, its calls run (element.go)
	openings    int              // how many openings of a loop we stand in (openedLoop),
	endless     map[*string]bool // and which loops, by their first variable, did not end in the outermost
	copy        int              // the one being, 0 the function's own
	byPromise   bool             // a claim owed is being made, and a host's call whose promise is no law has no term there (element.go)
	theorem     bool             // what is assumed now is proven elsewhere in the program (ir.Claim.Theorem)
	defining    bool             // a definition is staged at its unknowns, which are no host's
	unkMod      string           // the module a target definition at its unknowns names its sets in
	path        uint64           // the applications and the loops being staged in, by their nodes in the text (warm.go)
	settles     *settling        // what the loops of the round being staged settled on
}

// back is during as it was when a part was tried, for who catches it given up. PlantGivenUpHolds leaves what held.
func (e *ev) back(was during) {
	if !PlantGivenUpHolds {
		e.during = was
	}
}

// PlantGivenUpHolds leaves what a part of a program set, where it is given up, to whatever is staged next (TestWhatIsGivenUpHoldsNoMore).
var PlantGivenUpHolds bool

// ev evaluates one entry point.
type ev struct {
	lentParts map[string][][]string // the parts of its parameter that a function writes by element (written.go)
	during

	keptAs map[oneKept]string // the name of each λ given to C as a function it keeps (kept)
	inOne  int                // how many of the target's own definitions the call being made is inside of (oneThing)
	wrote  *core.Term         // the last call that may write, as the program says it
	anew   bool               // a table made here is one a header says is new (made)
	line   int32              // the source line of the node being evaluated, 0 where none: what a refusal says (eval)
	tg     *emit.Target
	p      *core.Resolved
	prog   *Program
	rd     *reader
	b      *ir.Builder

	cur   *region
	outer []*region
	store map[int]Val
	nloc  int
	ren   map[ir.V]ir.V // what the arms around here rename
	said  map[ir.V]says // what each truth value says
	// folded is, of a constant a fold of ℚ or of strings made, the term the program wrote: a message says `0.5 + 0.5`, not
	// "a float literal" (the book's finding 313, ratfold-2026-12-08)
	folded map[*core.Term]*core.Term
	// component is the result's component a claim is of, 1 and up, for a message; 0 the whole
	claimPart int
	// unknownN numbers an impure arrow's applications in the logic, each its own unknown
	unknownN int
	// placeName is each place's binder, for a message
	placeName map[int]string
	// versionOf is the buffer a call was lent, by the version of it the call gave back
	versionOf map[ir.V]ir.V
	// tabler is the function that fills a table by a rule, in order (inOrder)
	tabler *Lam
	// held is each place's scope, where what is written in it is asked for (held.go)
	held map[int]*heldScope
	// home is the region each place was made in, where no other way joins it (inBuffer)
	home map[int]*region
	// leaving is the definition whose own claims are asked, which a draft may leave, and left how many it has (draft.go)
	leaving string
	// unpaid is that a promise is being stated which each call is to owe, as this definition's proof does not (draft.go)
	unpaid bool
	left   int
	// piSrc is the value a π narrows, for a message
	piSrc map[ir.V]ir.V
	turn  *Loop // the loop whose round is evaluated (carried)
	// hostTy is the type a host declared of a value it gave, the one a box reads (ADR 0045, 0190 item 4)
	hostTy map[ir.V]string
	// madeOf is what a pure host function of one argument made a value of, which a law of the host's undoes in a claim
	madeOf map[ir.V]made
	// elemOf is the set a table's elements are in where each is a value a host gave of it, "" for a new table none is stored in
	elemOf map[ir.V]string
	// addressSets are the sets of addresses a table or a map holds, by their leaves' numbers (onekind.go)
	addressSets []string
	refOf       map[ir.V]Val  // what a cell held when its reference was made, which a host's `where` speaks of (owes)
	lenOf       map[ir.V]ir.V // a length's table
	partOf      map[ir.V]seg  // a length's part of a table (part.go)
	shape       map[int]Val   // the shape of the buffer a tree makes, once a store has said it
	builds      []int         // the buffers' scopes being evaluated, innermost last
	textAt      string        // where in a notation's text the name being looked up stands, "" for one of the program's own
	writing     int           // how many expressions of notations' texts are being evaluated, each inside the last (written.go)
	steps       int
	mostSteps   int // what steps may come to in a loop's run (staticLoop), 0 where none is made
	// all is where every refusal is kept, and at the entry they are said of (others.go)
	all     *refusals
	ofEntry string
	// inv is the invariant of the loop about to begin, and again what the innermost loop's back edges owe
	inv       *clo
	again     func([]Val)
	gone      map[ir.V]string      // a buffer's version that is written over, and by what (P3)
	graphs    map[ruleKey]ruleMemo // each static rule's graph, once (ruleGraph)
	ruleElems map[ruleElem]Val     // each element of a rule read at a known index, once (ruleElement)
	stale     map[int]bool         // the places kept in memory that a rule being read was made before a write of (ruleAt)
	log       []ir.V
	sorts     map[ir.V]string
	konst     map[ir.V]*core.Term // a value that is a constant, as one read through an arm is (choiceEq)
	tagsOf    map[ir.V]string
	// wholeSorts is the whole sort of a value of the IR where a statement says it, what a table holds included, read where a call leaves a set out and nowhere else (leftout.go)
	wholeSorts map[ir.V]string
	watch      *seen
	lentTo     []lent            // the places that the definitions around are lent, the nearest last
	bornIn     map[any]*region   // where a static table was written, by what it is known by (bornOf)
	bound_     map[boundKey]tab  // a table made in front of a loop (ahead)
	consts_    map[constKey]tab  // a table of constants, made once where it is (constTable)
	hoisted    []ir.Stmt         // what constTable made, for the body's top
	loaded     map[string]loaded // each slot leaf's last read and its stamp (slots.go, set ∘ get)
	leafSets   map[string]int    // each slot leaf's writes so far
	hostN      int
	locks      []taken // the shared places the step staged now has (step.go)
	entryOf    string
	messages   string                  // what the process of the code being staged takes, "" where nothing is said (process.go)
	run        map[int]bool            // the places that are for the whole run
	slotOK     map[int]bool            // the places bound where the code runs once per run, a staged definition's body among them
	binder     map[ir.V]string         // the name each value was first bound to (ADR 0212)
	truthOf    map[ir.V]bool           // a condition's truth in the arm being evaluated (L1, join.go's branch)
	constPhi   map[ir.V]constChoice    // a φ of a choice whose two arms are integer constants (L4, join.go's branch)
	phiArms    map[ir.V]phiArm         // a φ of a choice whose arms are values made before it (L5)
	negOf      map[ir.V]ir.V           // a condition L4 made as another's negation
	nwrites    int                     // the places written so far, for L6 to see that none was between two choices
	lastIf     map[*region]*lastChoice // each region's choice last staged, which a choice on its condition right after it joins (L6)
	handed     map[ir.V]handing        // a buffer's storage handed on to a host's call that may keep it (ADR 0191): the call
	handing    []handing               // what the host call being made hands on, marked when it is done
	consts     map[ir.V]Val
	lens       map[ir.V]Val // how long a table is, where it was made of a known length
	fname      string       // the function being made
	proving    string       // the lemma whose proof is being read, and its parameters there (lemma.go)
	provingAt  []Val
	literalOf  map[ir.V]graph      // the literal a table of the program was made of (materialize)
	unknowns   *[]ir.V             // its unknowns, which a case of its proof adds to (cases),
	rounds     int                 // and how many loops the proof is inside
	saidClaim  map[string]int      // under -checked, how many claims have said each thing (keyOf)
	arrowDom   map[string][]Val    // of each function that is a symbol here, what elemsDomain says
	arrowSaid  map[string]clo      // and what its header says of its arguments by a condition
	everyKind  bool                // the typing is asked the kind of each value that is claimed, whatever the staging knows of it (a definition's own proof)
	answering  bool                // of a table by a rule too, made for it
	ofText     int                 // the notations given the program's expressions whose bodies are being staged (written.go)
	notRun     string              // why the last part of such a body was not run
	wasRun     bool                // the application to be staged is the block itself, whose run has failed
	saidElems  map[ir.V]bool       // and these tables' are, at the head
	copies     []ir.Copy           // the definitions' bodies staged here, each at its call (copies.go)
	names      map[ir.V]*core.Term // how a message shows a value
	conds      map[string]clo      // a condition over names, read
}

// refusal is a program staging has no value for.
type refusal struct {
	msg    string
	sort   bool  // of a value's kind, which no argument changes
	placed bool  // named by the innermost call whose argument it is in (ADR 0195)
	line   int32 // the line it was raised at, for a constant's claim, which is refused outside every entry point
	claim  bool  // a definition's own claim its body does not establish: refused wherever it was asked first (ADR 0072)
}

// reshape restarts a buffer whose first store says its elements have another shape.
type reshape struct {
	at    ir.V
	shape Val
	was   Val // the shape of the buffer stored into, which says whose it is (isAnothers)
}

func (e *ev) refuse(f string, a ...any) { panic(refusal{msg: fmt.Sprintf(f, a...), line: e.line}) }

// PlantOpenEndUnbound leaves a quantifier's open end unbound, so a codomain over ℕ is dropped (TestAComparatorIsAPureArrow's
// evaluator witness, arrow_test.go in eval).
var PlantOpenEndUnbound bool

// PlantDiscardInClaim evaluates a discard in a formula, its effect undecided there (TestADiscardInAClaimIsTheUnit).
var PlantDiscardInClaim bool

// PlantStringIndexed lets a String be indexed as a table (TestAStringIsNoTable's evaluator witness, kinds_test.go).
var PlantStringIndexed bool

// PlantFunctionStatementDropped drops a statement whose value is a function (TestAFunctionStatementIsRefused).
var PlantFunctionStatementDropped bool

// PlantArgumentUnplaced reports a kind's error where it is met alone, its calls unnamed (TestAnArgumentsErrorIsItsCalls).
var PlantArgumentUnplaced bool

// kind is what a message calls a value.
func kind(v Val) string {
	switch v := v.(type) {
	case lit: // as the checker names one (emit/check.go): the program wrote it
		switch v.t.Kind {
		case core.KInt:
			return "an integer literal"
		case core.KStr:
			return "a string literal"
		case core.KBool:
			return "a boolean literal"
		case core.KDec:
			return "a float literal"
		}
		return "a value"
	case num:
		return "an integer literal"
	case dyn:
		return "a value"
	case absent:
		return "nothing"
	case tup:
		if len(v.vs) == 0 {
			return "()"
		}
		return fmt.Sprintf("a tuple of %d", len(v.vs))
	case rec:
		return "a record"
	case rule, graph, tab, eitherOf:
		return "a table"
	case mapv, mapLit:
		return "a map"
	case clo, glob:
		return "a function"
	case place:
		return "a place"
	case set:
		return "a set"
	case suchThat:
		return "a set with a condition"
	case seg:
		return "a segment"
	case prop:
		return "a formula"
	}
	return "a value" // and not the compiler's own name for it
}

// emit writes a statement where the program is; after a crash nothing is written.
func (e *ev) emit(s ir.Stmt) {
	if e.logic != nil {
		panic(undecided{"an operation the logic has no meaning for, (" + s.Op.String() + " " + s.Name + ")"})
	}
	if s.Claim != nil {
		s.Claim.Copy = e.copy
	}
	if s.Line == 0 {
		s.Line = e.line
	}
	e.sortStmt(&s)
	e.sizes(&s)
	e.elems(&s)
	e.sortsMade(&s)
	if !e.cur.closed {
		e.cur.Stmts = append(e.cur.Stmts, s)
	}
}

func (e *ev) one(s ir.Stmt) dyn {
	v := e.b.Fresh()
	s.Res = []ir.V{v}
	e.emit(s)
	return dyn{v}
}

// atom is a value as one of the IR's, where the program is.
func (e *ev) atom(v Val) ir.V { return e.lift(v, e.cur) }

func (e *ev) atoms(vs []Val) []ir.V {
	out := make([]ir.V, len(vs))
	for i, v := range vs {
		out[i] = e.atom(v)
	}
	return out
}

// lift is reify (spec/eval.md §1), at the end of r.
func (e *ev) lift(v Val, r *region) ir.V {
	sr := e.cur
	e.cur = r
	defer func() { e.cur = sr }()
	switch v := v.(type) {
	case dyn:
		return e.name(v.v)
	case lit:
		return e.one(ir.Stmt{Op: ir.OConst, Lit: v.t}).v
	case num:
		return e.numeral(v.n)
	case absent:
		return e.one(ir.Stmt{Op: ir.OZero}).v
	case term, prop:
		panic(undecided{termAsValue})
	case tup:
		if len(v.vs) == 0 { // 1 is represented by {0} (data.md §3.6)
			return e.one(ir.Stmt{Op: ir.OConst, Lit: core.Int(0)}).v
		}
		e.refuse("%s is several values where one is wanted%s", e.tupleSaid(v), e.apartBy(v))
	case tab:
		if len(v.cols) == 1 {
			return e.lift(v.cols[0], r)
		}
		return e.lift(e.interleave(v, nil), r)
	case mapv:
		return e.lift(v.v, r)
	case mapLit:
		var as []ir.V
		for _, row := range v.rows {
			as = append(as, e.lift(row[0], r), e.lift(row[1], r))
		}
		return e.one(ir.Stmt{Op: ir.OMap, Args: as}).v
	case graph:
		return e.lift(e.table(v), r)
	case rule:
		return e.lift(e.table(v), r)
	case seg:
		return e.lift(e.table(v), r)
	case frozen:
		return e.one(ir.Stmt{Op: ir.OFreeze, Args: []ir.V{e.lift(v.c, r)}}).v
	case column:
		return e.lift(e.table(v.t).cols[v.i], r)
	case length:
		return e.lift(e.length(v.t), r)
	case word:
		return e.lift(v.x, r)
	case clo, glob:
		e.refuse("a function is a value of staging, and here the program would hold one (closures-direction.md)")
	case place:
		e.refuse("a place leaves its scope (ADR 0205, P1)")
	case set:
		e.refuse("%s is a set, a static value, and has no value at run time", core.ShowSet(v.ty))
	case suchThat:
		e.refuse("a set with a condition is a static value, and has no value at run time")
	}
	e.refuse("%s where one value is wanted", e.kindSaid(v))
	return 0
}

// ---- tables

// element is the shape of a table's elements.
func (e *ev) element(t Val) Val {
	switch t := t.(type) {
	case tab:
		return t.shape
	case graph:
		if len(t.vs) == 0 {
			return dyn{-1}
		}
		return e.joinShape(t.vs)
	case rule:
		var out Val = dyn{-1}
		defer e.mayBeNone(t.n)()
		e.scratch(func() { x := e.ruleAt(t, dyn{e.b.Fresh()}); out = e.addressed(shapeOf(x), x) })
		return out
	}
	return dyn{-1}
}

// joinShape is the shape the elements of a literal have together: an absent slot is its neighbour's.
func (e *ev) joinShape(vs []Val) Val {
	var out Val = dyn{-1}
	e.scratch(func() {
		var cols [][]Val
		var res []ir.V
		w := append([]Val(nil), vs...)
		if len(w) == 1 {
			w = append(w, w[0])
		}
		e.shaping++ // a literal's elements are no choice's arms: `fmt.Println(len(v), b)`'s table of any
		out = e.shapeOf(e.join(w, 0, &cols, &res))
		e.shaping--
	})
	return out
}

// scratch evaluates f and forgets its code, and what its code asked. IN A CLAIM, WHAT THE CLAIM HAS NAMED OF IT AS WELL: the operands are values of the program, and one of the forgotten code is of no function
// (examples/logic/linkrev.oro, whose rule's sort was asked inside an `assert`, stopped the compiler on windows). PlantScratchOperandKept.
func (e *ev) scratch(f func()) {
	sn := e.nloc
	if l := e.prog.led; l != nil {
		n := l.at()
		defer func() { l.back(n) }()
	}
	if c := e.logic; c != nil && !PlantScratchOperandKept {
		n := len(c.args)
		defer func() { c.args = c.args[:n:n] }()
	}
	e.within(&region{Region: &ir.Region{}}, f)
	e.nloc = sn
}

// PlantScratchOperandKept leaves them among the claim's (TestAScratchLeavesAClaimItsOwnOperands).
var PlantScratchOperandKept bool

// table is a static table as one the program has, made where it is wanted, or in front of a loop it was written before (ahead).
func (e *ev) table(t Val) tab {
	if made, ok := e.ahead(t); ok {
		return made
	}
	return e.tableOnce(t)
}

// tableOnce is a static table made here: what alloc asks for, one of its own at each turn.
func (e *ev) tableOnce(t Val) tab {
	switch t := t.(type) {
	case tab:
		return t
	case dyn:
		return tab{shape: dyn{-1}, cols: []Val{t}}
	case graph:
		if literal(t) && e.logic == nil && !e.cur.closed {
			return e.constTable(t)
		}
		shape := e.element(t)
		n := len(atoms(shape))
		cols := make([]Val, n)
		for c := range cols {
			as := make([]ir.V, len(t.vs))
			for i, x := range t.vs {
				as[i] = e.atom(like(shape, x)[c])
			}
			cols[c] = e.one(ir.Stmt{Op: ir.OArray, Args: as})
		}
		return tab{shape: shape, cols: cols}
	case rule:
		return e.tabulate(t)
	case seg:
		return e.tabulate(e.segRule(t))
	}
	e.refuse("%s where a table is wanted", e.kindSaid(t))
	return tab{}
}

// tabulate is a rule's extension, allocated: a column for each atom of its elements.
func (e *ev) tabulate(t rule) tab {
	if v, ok := e.inOrder(t); ok {
		if made, ok := v.(tab); ok {
			return e.freeze(made)
		}
	}
	n := e.atom(t.n)
	shape := e.element(t)
	k := len(atoms(shape))
	if k == 1 {
		body := &region{Region: &ir.Region{Params: e.b.FreshN(1), T: ir.TYield}}
		var arg ir.V
		e.sortIs(body.Params[0], "int")
		defer e.mayBeNone(t.n)()
		e.within(body, func() {
			v := e.ruleAt(t, dyn{body.Params[0]})
			if !e.cur.closed {
				arg = e.atom(atoms(v)[0])
			}
		})
		body.Args = []ir.V{arg}
		if body.closed {
			body.T, body.Args = ir.TUnreachable, nil
		}
		return tab{shape: shape, cols: []Val{e.one(ir.Stmt{Op: ir.OTabulate, Args: []ir.V{n}, Sub: []*ir.Region{body.Region}})}}
	}
	b := e.fresh(dyn{n}, shape)
	if t.into == "" && (t.at == nil || PlantProductsRuleReadsNow) {
		return e.freeze(e.fill(b, dyn{n}, t.f))
	}
	out := e.fillBy(b, dyn{n}, func(i Val) Val { return e.ruleAt(t, i) })
	e.filled(out, dyn{n}, t)
	return e.freeze(out)
}

// fresh is a new buffer of n elements of the shape.
func (e *ev) fresh(n Val, shape Val) tab {
	cols := make([]Val, len(atoms(shape)))
	if len(cols) == 0 { // it panicked, asked its length (printint-2026-12-27)
		e.refuse("a table made of () holds nothing but how long it is, and its entries are all the one value: what each of them does is a loop's to do (`loop i = 0 { i >= n -> (); else -> { …; again(i + 1) } }`)")
	}
	nv := e.atom(n)
	for i := range cols {
		cols[i] = e.one(ir.Stmt{Op: ir.ONew, Args: []ir.V{nv}})
	}
	return tab{shape: shape, cols: cols, live: true}
}

// fill stores the rule f at every index of b.
func (e *ev) fill(b tab, n Val, f Val) tab {
	out := e.fillBy(b, n, func(i Val) Val { return e.apply(f, []Val{i}) })
	e.filled(out, n, f)
	return out
}

// fillBy stores at(i) at every index i of b.
func (e *ev) fillBy(b tab, n Val, at func(i Val) Val) tab {
	body := &region{Region: &ir.Region{Params: e.b.FreshN(1 + len(b.cols))}, many: true} // the rule's body, at every index
	i := dyn{body.Params[0]}
	cols := make([]Val, len(b.cols))
	for k := range cols {
		cols[k] = dyn{body.Params[1+k]}
	}
	sorts := make([]string, len(cols))
	e.sortIs(i.v, "int")
	some := e.mayBeNone(n)
	e.within(body, func() {
		c := e.prim(">=", []Val{i, n}).(dyn)
		th, el := &region{Region: &ir.Region{T: ir.TBreak}}, &region{Region: &ir.Region{T: ir.TContinue}}
		body.T, body.Cond, body.Then, body.Else = ir.TBranch, e.atom(c), th.Region, el.Region
		e.within(th, func() { e.assume(c.v, true); th.Args = e.atoms(cols) })
		e.within(el, func() {
			e.assume(c.v, false)
			v := at(i)
			next := e.put(tab{shape: b.shape, cols: cols, live: true}, i, v)
			for k := range sorts {
				sorts[k] = e.leafSort(next.cols[k])
			}
			el.Args = append([]ir.V{e.atom(e.prim("+", []Val{i, integer(1)}))}, e.atoms(next.cols)...)
			if el.closed {
				el.T, el.Args = ir.TUnreachable, nil
			}
		})
	})
	some()
	args := append([]ir.V{e.atom(integer(0))}, e.atoms(b.cols)...)
	res := e.b.FreshN(len(b.cols))
	e.pendingFor(body)
	e.emit(ir.Stmt{Op: ir.OLoop, Args: args, Res: res, Sub: []*ir.Region{body.Region}})
	out := tab{shape: b.shape, live: true}
	for i, r := range res {
		out.cols = append(out.cols, dyn{r})
		e.sortIs(r, sorts[i])
	}
	return out
}

// filled states what a rule's loop leaves: b[k] = f(k) for k ∈ 0..n - 1, its meaning, which a table made whole says of itself (OTabulate) and a buffer's
// loop said only where f is affine in k (rows-2026-12-06): `var a := array { t[k] : … }` did not give a[i] == t[i] (preorderlaw-2026-12-12), and stated
// only where f reads a table, `var a := array { if k < 3 { 1 } else { 2 } : … }` did not give what a frozen one did (fillrule-2026-12-22). So it is said
// of every f but an affine one. A theorem of the compiler's own loop. PlantFillUnstated.
func (e *ev) filled(b tab, n, f Val) {
	if PlantFillUnstated || e.logic != nil || e.cur.closed || e.prog.normal {
		return
	}
	p, args, _ := e.formula(func() Val {
		k := term{&ir.Expr{K: ir.EVar, X: "k"}}
		dom := ir.All(ir.Cmp("le", ir.Const(0), k.x), ir.Cmp("lt", k.x, e.termOf(n)))
		return prop{&ir.Prop{K: ir.PForall, X: "k", Subs: []*ir.Prop{dom, e.propOf(e.logicCompare("eq", e.elementAt(b, k), e.fillAt(f, k)))}}}
	})
	if p == nil || len(p.Subs) != 2 || ir.AffineFill(p.Subs[1], "k") {
		return
	}
	defer func(was bool) { e.theorem = was }(e.theorem)
	e.theorem = true
	e.assumeThat(p, args, "#filled")
}

// fillAt is the element f gives at k: a rule's, or the loop's own, under its two variables.
func (e *ev) fillAt(f, k Val) Val {
	if c, ok := f.(clo); ok && len(c.lam.Params) == 2 {
		return e.eval(c.lam.Body, &env{[]Val{k, absent{}}, c.env})
	}
	if r, ok := f.(rule); ok {
		return e.ruleAt(r, k)
	}
	return e.apply(f, []Val{k})
}

// filledLoop is filled of the loop D writes for a `var`'s rule (core's localBinder): #i from 0 while #i < n, b[#i] := f(#i).
func (e *ev) filledLoop(t Loop, en *env, v Val) {
	if len(t.Params) != 2 || t.Params[0] != "#i" || e.logic != nil || e.cur.closed {
		return
	}
	b, ok := v.(tab)
	if !ok {
		return
	}
	i, ok := t.Body.(If)
	if !ok {
		return
	}
	c, ok1 := i.C.(App)
	a, ok2 := i.B.(Again)
	if !ok1 || !ok2 || len(c.Args) != 2 || len(a.Args) != 2 {
		return
	}
	set, ok := a.Args[1].(App)
	if !ok || len(set.Args) != 3 {
		return
	}
	n := e.eval(c.Args[1], &env{[]Val{absent{}, absent{}}, en})
	e.filled(b, n, clo{lam: Lam{Params: []string{"#i", "#b"}, Body: set.Args[2]}, env: en})
}

// PlantFillUnstated says nothing of what a rule's loop leaves (TestAVarBeginsAsItsRule).
var PlantFillUnstated bool

// freeze is a buffer's table, read and no more written.
func (e *ev) freeze(b tab) tab {
	if !b.live {
		return b
	}
	out := tab{shape: b.shape}
	for _, c := range b.cols {
		v := e.atom(c)
		out.fresh = append(out.fresh, v)
		out.cols = append(out.cols, e.one(ir.Stmt{Op: ir.OFreeze, Args: []ir.V{v}}))
	}
	return out
}

// strideAt is where component c of element i is in a strided table.
func (e *ev) strideAt(t tab, i Val, c int) Val {
	if t.at != nil {
		c = t.at[c]
	}
	return e.prim("+", []Val{e.prim("*", []Val{integer(int64(len(atoms(t.shape)))), i}), integer(int64(c))})
}

// interleave is a table of products as the one table a host reads, an element's atoms beside each other.
func (e *ev) interleave(t tab, at []int) Val {
	out := e.freeze(tab{shape: dyn{-1}, cols: e.laidOut(t, at).cols, live: true})
	return out.cols[0]
}

// laidOut is a buffer of t's elements so, each atom at its place in C's struct.
func (e *ev) laidOut(t tab, at []int) tab {
	n := e.prim("*", []Val{e.length(t), integer(int64(len(atoms(t.shape))))})
	flat := e.fresh(n, dyn{-1})
	flat.shape, flat.strided, flat.at = t.shape, true, at
	out := e.fillStrided(flat, e.length(t), t)
	out.at = at
	return out
}

// fillFrom stores each element of t, which C wrote, in the buffer b it was laid out of.
func (e *ev) fillFrom(b tab, n Val, t tab) tab {
	body := &region{Region: &ir.Region{Params: e.b.FreshN(1 + len(b.cols))}}
	i, held, was := dyn{body.Params[0]}, b, []ir.V{e.atom(integer(0))}
	held.cols = nil
	for k, c := range b.cols {
		held.cols, was = append(held.cols, dyn{body.Params[1+k]}), append(was, e.atom(c))
	}
	e.within(body, func() {
		cv := e.atom(e.prim(">=", []Val{i, n}))
		th, el := &region{Region: &ir.Region{T: ir.TBreak}}, &region{Region: &ir.Region{T: ir.TContinue}}
		body.T, body.Cond, body.Then, body.Else = ir.TBranch, cv, th.Region, el.Region
		e.within(th, func() {
			e.assume(cv, true)
			for _, c := range held.cols {
				th.Args = append(th.Args, e.atom(c))
			}
		})
		e.within(el, func() {
			e.assume(cv, false)
			next := e.put(held, i, e.at(t, i))
			el.Args = []ir.V{e.atom(e.prim("+", []Val{i, integer(1)}))}
			for _, c := range next.cols {
				el.Args = append(el.Args, e.atom(c))
			}
		})
	})
	out := b
	out.cols = nil
	l := ir.Stmt{Op: ir.OLoop, Args: was, Sub: []*ir.Region{body.Region}}
	for range b.cols {
		v := e.b.Fresh()
		l.Res, out.cols = append(l.Res, v), append(out.cols, dyn{v})
	}
	e.emit(l)
	return out
}

// fillStrided stores each element of t in the strided b.
func (e *ev) fillStrided(b tab, n Val, t tab) tab {
	body := &region{Region: &ir.Region{Params: e.b.FreshN(2)}}
	i, buf := dyn{body.Params[0]}, dyn{body.Params[1]}
	e.within(body, func() {
		c := e.prim(">=", []Val{i, n})
		th, el := &region{Region: &ir.Region{T: ir.TBreak}}, &region{Region: &ir.Region{T: ir.TContinue}}
		cv := e.atom(c)
		body.T, body.Cond, body.Then, body.Else = ir.TBranch, cv, th.Region, el.Region
		e.within(th, func() { e.assume(cv, true); th.Args = []ir.V{e.atom(buf)} })
		e.within(el, func() {
			e.assume(cv, false)
			next := e.put(tab{shape: b.shape, cols: []Val{buf}, live: true, strided: true, at: b.at}, i, e.at(t, i))
			el.Args = []ir.V{e.atom(e.prim("+", []Val{i, integer(1)})), e.atom(next.cols[0])}
		})
	})
	r := e.b.Fresh()
	e.emit(ir.Stmt{Op: ir.OLoop, Args: []ir.V{e.atom(integer(0)), e.atom(b.cols[0])}, Res: []ir.V{r}, Sub: []*ir.Region{body.Region}})
	return tab{shape: b.shape, cols: []Val{dyn{r}}, live: true, strided: true}
}

// put is b with x at i.
func (e *ev) put(b tab, i, x Val) tab {
	e.inDomain(b, i, "a store")
	e.stores(b.shape, x, "a table")
	// A RECORD STORED IN A BUFFER OF BARE VALUES IS ITS SHAPE (data.md §4): a buffer learns its elements' shape from its first
	// store, and a record of one field has one atom, as a bare value has, so it was stored as its field and read back bare:
	// `t[n].x` was `.x` of a value (TestARecordOfOneFieldIsItsField). PlantRecordOfOneWhole.
	if _, leaf := b.shape.(dyn); leaf && !PlantRecordOfOneWhole {
		switch w := e.read(x).(type) {
		case rec:
			panic(reshape{shape: e.shapeOf(w), was: b.shape})
		case tup:
			if len(w.vs) > 0 {
				panic(reshape{shape: e.shapeOf(w), was: b.shape})
			}
		}
	}
	if b.strided {
		c := b.cols[0]
		e.writes(c, "a store")
		for k, v := range like(b.shape, x) {
			at := e.atom(e.strideAt(b, i, k))
			xv := e.atom(v)
			c = e.one(ir.Stmt{Op: ir.OSet, Args: []ir.V{e.atom(c), at, xv}})
		}
		return tab{shape: b.shape, cols: []Val{c}, live: true, strided: true}
	}
	xs := like(b.shape, x)
	if len(xs) != len(b.cols) {
		e.refuse("a table of elements of one shape is given %s", e.kindSaid(x))
	}
	for _, v := range xs {
		if n := len(atoms(v)); n != 1 {
			panic(reshape{shape: e.shapeOf(x), was: b.shape})
		}
	}
	iv := e.atom(i)
	out := tab{shape: b.shape, live: true}
	for _, c := range b.cols {
		e.stands(c)
	}
	for k, c := range b.cols {
		e.writes(c, "a store")
		cv, xv := e.atom(c), e.atom(xs[k])
		out.cols = append(out.cols, e.one(ir.Stmt{Op: ir.OSet, Args: []ir.V{cv, iv, xv}, Wrote: e.said_(":=", []Val{c, i, xs[k]})}))
	}
	return out
}

// PlantHostReadUnmade takes a read of a host's table for no value the host made, as before (TestAVerifiersFailureIsTheCompilers).
var PlantHostReadUnmade bool

// at is a table's element.
func (e *ev) at(t tab, i Val) Val {
	for _, c := range t.cols {
		e.stands(c)
	}
	if t.strided {
		as := atoms(t.shape)
		vs := make([]Val, len(as))
		var of []string // of a host's table of structs, what each field's values are
		if d, ok := t.cols[0].(dyn); ok && !PlantHostReadUnmade {
			if el := core.ArrayElem(strings.TrimPrefix(e.hostTy[d.v], "buffer ")); core.IsRecord(el) {
				of = core.RecordLeafTypes(el)
			}
		}
		for c := range as {
			d := e.one(ir.Stmt{Op: ir.OIndex, Args: []ir.V{e.atom(t.cols[0]), e.atom(e.strideAt(t, i, c))}})
			if c < len(of) && len(of) == len(as) && e.tg.IsHostDouble(of[c]) {
				e.hostTy[d.v] = of[c]
			}
			vs[c] = d
		}
		return with(t.shape, e.ofLeaves(t.shape, vs))
	}
	iv := e.atom(i)
	var vs []Val
	for _, c := range t.cols {
		d := e.one(ir.Stmt{Op: ir.OIndex, Args: []ir.V{e.atom(c), iv}})
		// A READ OF A HOST'S TABLE is a value the host made, at the table's element type: `os.Args()[i]` is a bytestring, which
		// the checks of an argument ask of what made it (hostGiven), and which had reached the verifier given for a String
		// (the book's finding 337). A number or a truth value is the language's own. PlantHostReadUnmade.
		if cd, ok := c.(dyn); ok && !PlantHostReadUnmade {
			el := core.ArrayElem(strings.TrimPrefix(e.hostTy[cd.v], "buffer "))
			if el == "" && e.elemOf != nil {
				el = e.elemOf[cd.v]
			}
			if el != "" {
				if k := e.kindOf(el); k != "int" && k != "bool" && k != "num" {
					e.hostTy[d.v] = el
				}
			}
		}
		if len(t.cols) == 1 { // a read named by its table and index, `t[i]`, as J writes it (core.IndexShow)
			if tn, in := e.shownVal(c), e.shownVal(i); tn != nil && in != nil {
				e.names[d.v] = core.App(core.Name(core.IndexShow), tn, in)
			}
		}
		vs = append(vs, d)
	}
	return with(t.shape, e.ofLeaves(t.shape, vs))
}

func (e *ev) length(t Val) Val {
	switch t := t.(type) {
	case absent: // of no value, none
		return t
	case eitherOf:
		return e.logicChoice(t.p, e.length(t.x), e.length(t.y))
	case rule:
		return t.n
	case graph:
		return integer(int64(len(t.vs)))
	case seg:
		if e.logic != nil && isZero(t.lo) { // said of a length, n for n - 0
			return t.hi
		}
		return e.partLength(t)
	case mapLit:
		return integer(int64(len(t.rows)))
	case dyn, lit:
		if e.sortOf(t) == "string" {
			e.refuse("len(…) is a table's, and a String is text, the free monoid over Unicode scalars, not a table: its length and its indexing are not in the language: utf8_encode gives its bytes (docs/spec/strings.md)")
		}
		if k := e.sortOf(t); (k == "int" || k == "num" || k == "bool") && e.logic == nil && !PlantTwoKindsTogether {
			e.refuse("len(…) is a table's or a map's, and %s is %s", e.nameOf(t), e.setOfVal(t))
		}
	case tab:
		n := e.madeLen(t)
		if n == nil {
			n = e.lenAtom(t.cols[0])
		}
		if k := len(atoms(t.shape)); t.strided && k > 1 {
			return e.prim("/", []Val{n, integer(int64(k))})
		}
		return n
	case mapv:
		if t.shape == nil {
			return integer(0)
		}
		e.stands(t.v) // how many keys a map has is of its contents, where a table's length is fixed
		return e.lenAtom(t.v)
	case tup, rec, clo, glob, set, place:
		e.refuse("len of %s", e.kindSaid(t))
	}
	return e.lenAtom(t)
}

func (e *ev) lenAtom(v Val) Val {
	if e.logic != nil {
		return term{&ir.Expr{K: ir.ELen, L: e.termOf(v)}}
	}
	t := e.atom(v)
	d := e.one(ir.Stmt{Op: ir.OLen, Args: []ir.V{t}})
	e.lenOf[d.v] = t
	return d
}

// segRule is a segment as the rule it is.
func (e *ev) segRule(s seg) rule {
	return rule{n: e.length(s), f: shifted{s.b, s.lo}}
}

// shifted is k ↦ b(lo + k).
type shifted struct{ b, lo Val }

// ---- places

// read is what a place holds.
func (e *ev) read(v Val) Val {
	p, ok := v.(place)
	if !ok {
		return v
	}
	w, ok := e.store[p.l]
	if !ok {
		e.refuse("a place is read out of its scope (ADR 0205, P1)")
	}
	// A BUFFER HANDED ON IS THE HOST'S (ADR 0191): given to a call that may keep it, x ↦ _ taken and not given back, the storage
	// the place holds is no longer the program's to read or write; a claim may still name it (an `ensure`'s x'). A new table in
	// the place is storage of its own, so the mark is on the storage, the version handed on, and not on the place.
	if e.logic == nil && !PlantHandedOnUsed {
		for _, v := range storage(w) {
			if by, handed := e.handed[v]; handed && !by.keeps {
				e.refuse("the buffer %s is used after it has already been handed on, to %s, whose declaration gives it back and does not say it is as it was "+
					"(`ensure %s' == %s`): the host may have written it, which a parameter `inout` says (ADR 0261)", e.bufName(p.l),
					core.ShowName(strings.SplitN(by.call, "#", 2)[0]), by.param, by.param)
			} else if handed {
				e.refuse("the buffer %s is used after it has already been handed on, to %s, whose declaration does not give it "+
					"back (`ensure %s' ↦ _`): the host may keep it (ADR 0191). Give the call a copy, or a table the program does not "+
					"use after", e.bufName(p.l), core.ShowName(strings.SplitN(by.call, "#", 2)[0]), by.param)
			}
		}
	}
	e.outside(p.l, "read")
	e.touch(p.l)
	for _, l := range p.path {
		w = e.get(w, l)
	}
	if s, ok := w.(slot); ok {
		e.staleRead(p.l)
		w = e.load(s)
	}
	if p.of != nil {
		return seg{b: w, lo: p.of.lo, hi: p.of.hi}
	}
	return w
}

func (e *ev) write(v Val, x Val) {
	e.nwrites++
	p, ok := v.(place)
	switch v.(type) {
	case tab, rule, graph:
		e.refuse("`:=` writes a `var`, and what is written here is a table, a value, which never changes (ADR 0018, 0047): make it a buffer " +
			"where it is bound, `var t := …`")
	}
	if !ok {
		e.refuse("`:=` writes a `var`, and the place written here, %s, is none: a name bound with `=` is a value, which never changes "+
			"(ADR 0047). Declare it with `var x := …` where it is bound, or bind the new value to a new name", e.nameOf(v))
	}
	// A CLAIM IS NEVER RUN (ADR 0049): a condition that writes a place it did not make is refused, as the old compiler refused
	// it; decided as a formula, the write was lost and `assert w(n) == 5` passed with n unwritten. A definition's own local cell,
	// made inside the formula, it may write. PlantClaimWriteTaken takes it again.
	if e.logic != nil && p.l <= e.logic.base && !PlantClaimWriteTaken {
		name := "a place"
		if n := e.placeName[p.l]; n != "" {
			name = core.ShowName(n)
		}
		e.refuse("a claim writes a place, %s, and a claim is never run (ADR 0049): what it would write is the program's to write", name)
	}
	if _, ok := e.store[p.l]; !ok {
		e.refuse("a place is written out of its scope (ADR 0205, P1)")
	}

	if p.of != nil { // a window's writes are its buffer's
		s, ok := x.(seg)
		if !ok {
			e.refuse("a part of a buffer is written by its elements, and here by %s", e.kindSaid(x))
		}
		x = s.b
	}
	var at func(v Val, path []string) Val
	at = func(v Val, path []string) Val {
		if len(path) == 0 {
			return x
		}
		return e.override(v, path[0], at(e.get(v, path[0]), path[1:]))
	}
	e.outside(p.l, "written")
	e.touch(p.l)
	e.holdsKind(p, x)
	if s, ok := e.store[p.l].(slot); ok {
		for _, l := range p.path {
			s = s.in(l)
		}
		e.save(s, x)
		return
	}
	e.store[p.l] = at(e.store[p.l], p.path)
}

// inBuffer is x as a buffer where p holds one and x is a table nobody else has. A `var` given a table where it is declared holds it in a buffer, and one given another later held a value: `if n >= len(t) { t := array { … } }` joined a buffer and a value, which is
// a value, and every store after it was into a new copy (ADR 0216), so a table that grows cost its length at each store. A table that something else holds stays a value, copied where it is written. PlantAssignedIsAValue.
// WHERE THE `var` IS DECLARED NO OTHER WAY JOINS IT, and the table stays the value it is: `b := array { n % 10, 1 }` of a lent table was copied into another by a loop, for a program that reads one entry. PlantAssignedAtHome.
func (e *ev) inBuffer(p place, x Val) Val {
	was, ok := e.store[p.l]
	if !ok || p.of != nil || e.logic != nil || e.cur == nil || e.cur.closed || PlantAssignedIsAValue || e.home[p.l] == e.cur && !PlantAssignedAtHome {
		return x
	}
	for _, l := range p.path {
		was = e.get(was, l)
	}
	return e.bufferAs(was, x)
}

// bufferAs is x as a buffer at each part where was is one: a record's parts as a whole table.
func (e *ev) bufferAs(was, x Val) Val {
	if r, ok := x.(rec); ok && !PlantWriteUnforeseen {
		w, ok := was.(rec)
		if !ok || !slices.Equal(w.labels, r.labels) {
			return x
		}
		vs := slices.Clone(r.vs)
		for i := range vs {
			vs[i] = e.bufferAs(w.vs[i], vs[i])
		}
		return rec{r.labels, vs}
	}
	if t, ok := was.(tab); !ok || !t.live {
		return x
	}
	switch t := x.(type) {
	case rule:
		return e.adopt(x)
	case graph:
		if len(t.vs) > 0 {
			return e.adopt(x)
		}
	case tab:
		if _, ok := e.moves(t); ok && !t.live {
			return e.adopt(x)
		}
	}
	return x
}

// PlantAssignedIsAValue leaves a table given to a `var` that holds a buffer a value, as before (TestATableThatGrowsIsNotCopied).
var PlantAssignedIsAValue bool

// PlantAssignedAtHome puts it in a buffer where the `var` was declared too, as before (TestALoopNothingReadsGoes).
var PlantAssignedAtHome bool

func (e *ev) get(v Val, l string) Val {
	switch r := v.(type) {
	case rec:
		for i, n := range r.labels {
			if n == l {
				return r.vs[i]
			}
		}
		e.refuse("a record of %s has no %s (data.md §4.2, X3)", strings.Join(r.labels, ", "), l)
	case absent:
		return r
	case slot:
		return r.in(l)
	}
	// PlantFieldUnsaid says only the two words, as before (TestARefusalIsInTheProgramsWords)
	if PlantFieldUnsaid {
		e.refuse(".%s of %s", l, e.kindSaid(v))
	}
	e.refuse("`.%s` reads a record's field, and %s is %s: what a host's value does is a function of its module's, called with it, `%s(%s, …)`",
		l, e.nameOf(v), e.setShownOf(v), l, e.nameOf(v))
	return nil
}

func (e *ev) override(v Val, l string, x Val) Val {
	if _, none := v.(absent); none {
		return v
	}
	r, ok := v.(rec)
	if !ok {
		e.refuse("%s is no record, to be overridden at %s", e.kindSaid(v), l)
	}
	vs := append([]Val(nil), r.vs...)
	for i, n := range r.labels {
		if n == l {
			vs[i] = x
			return rec{r.labels, vs}
		}
	}
	e.refuse("a record of %s has no %s (data.md §4.2, X3)", strings.Join(r.labels, ", "), l)
	return nil
}

// lent is a tree as the place it names: a state binder, a component of one; any other tree is its value.
func (e *ev) lent(t Exp, en *env) Val {
	switch t := t.(type) {
	case Var:
		return e.unlost(en.at(t.D, t.I))
	case Get:
		if p, ok := e.lent(t.X, en).(place); ok {
			return place{l: p.l, path: append(append([]string(nil), p.path...), t.L)}
		}
	case Out:
		return out{t.Set, t.No}
	case Segment:
		b := e.lent(t.B, en)
		lo, hi := e.eval(t.Lo, en), e.eval(t.Hi, en)
		if p, ok := b.(place); ok {
			if p.of != nil {
				lo, hi = e.prim("+", []Val{p.of.lo, lo}), e.prim("+", []Val{p.of.lo, hi})
			}
			e.segOwes(e.read(place{p.l, p.path, nil}), lo, hi)
			return place{p.l, p.path, &window{lo, hi}}
		}
		e.segOwes(b, lo, hi)
		return e.part(b, lo, hi)
	}
	return e.eval(t, en)
}

// ---- evaluation

func (e *ev) evals(ts []Exp, en *env) []Val { return e.evalsBy(ts, en, (*ev).eval) }

func (e *ev) evalsBy(ts []Exp, en *env, eval func(*ev, Exp, *env) Val) []Val {
	if e.asking() {
		return e.eachOf(len(ts), func(i int) Val { return eval(e, ts[i], en) })
	}
	vs := make([]Val, len(ts))
	for i, t := range ts {
		vs[i] = eval(e, t, en)
	}
	return vs
}

// eval is ⟦t⟧ (spec/eval.md §3).
// eval is ⟦t⟧ in en, at t's line where it has one: the line of the node being evaluated is what a refusal raised in it says
// (set-aside-2026-12-10 §2). A refusal leaves the line as it was at the raise; a recovery that resumes restores its own.
func (e *ev) eval(t Exp, en *env) Val {
	if l := t.at(); l != 0 && l != e.line {
		saved := e.line
		e.line = l
		v := e.evalAt(t, en)
		e.line = saved
		return v
	}
	return e.evalAt(t, en)
}

func (e *ev) evalAt(t Exp, en *env) Val {
	if e.ofText > 0 {
		try := false
		switch t := t.(type) {
		case App:
			_, binds := t.F.(Lam)
			try = !binds // a block of bindings is entered, and each value it binds is asked of alone
		case Loop, Cell, Build:
			try = true
		}
		if try {
			if v, ok := e.textAlone(t, en); ok {
				return v
			}
		}
	}
	switch t := t.(type) {
	case Lit:
		return lit{t.T}
	case Var:
		return e.read(e.unlost(en.at(t.D, t.I)))
	case Glob:
		return e.global(t.Name)
	case Lam:
		return clo{lam: t, env: en}
	case Tuple:
		v := tup{vs: e.evals(t.Xs, &env{[]Val{nil}, en})}
		if v.of = v.variantOf(e); v.of == "" { // written, so its first part is a value of the program, whatever is known of it
			v.of = plainProduct
		}
		if t.rel {
			return e.owing(v)
		}
		return v
	case If:
		if v, ok := e.cases(t, en, func() Val { return e.eval(t.A, en) }, func() Val { return e.eval(t.B, en) }); ok {
			return v
		}
		return e.chosen(t, e.eval(t.C, en), func() Val { return e.eval(t.A, en) }, func() Val { return e.eval(t.B, en) })
	case Native:
		return t.F(e, en)
	case Loop:
		e.rounds++
		v := e.loop(t, en)
		e.rounds--
		e.filledLoop(t, en, v)
		return v
	case Again:
		e.refuse("`again` is a jump, and stands only in a tail")
	case Rec:
		return rec{t.Labels, e.evals(t.Xs, en)}
	case Get:
		if p, ok := e.placeAt(t, en); ok { // a component of a place, read alone
			return e.read(p)
		}
		return e.get(e.eval(t.X, en), t.L)
	case With:
		x := e.eval(t.X, en)
		return e.override(x, t.L, e.eval(t.V, en))
	case Cell:
		return e.scoped(func() Val {
			in := e.begun(t.Init, en, func() *env { return e.cell(t, en) })
			return e.eval(t.Body, in)
		})
	case Borrow:
		var vs []Val
		for _, x := range t.Xs {
			v := e.lent(x, en)
			// A PLACE LENT TO A DEFINITION THAT WRITES IT HOLDS A BUFFER, as one lent to a host does (own): a value it holds is
			// adopted first, copied where a name still holds it (mapvalue-2026-12-07's finding). PlantBorrowUnowned lends it as
			// it is: a definition's store then writes the value a name still reads, which P3 refuses.
			if p, ok := v.(place); ok && len(p.path) == 0 && p.of == nil && !PlantBorrowUnowned {
				e.ownBuffer(p)
			}
			vs = append(vs, v)
		}
		return e.eval(t.Body, &env{vs, en})
	case Build:
		return e.building(t, func() Val {
			in := e.begun(t.N, en, func() *env { return &env{[]Val{e.newBuffer(t, en)}, en} })
			return e.eval(t.Body, in)
		})
	case Adopt:
		return e.eval(t.Body, &env{[]Val{e.adopt(e.apartFrom(e.eval(t.X, en), t.X, en, t.Body))}, en})
	case Assign:
		if e.slotPut(t, en) {
			return unit()
		}
		p := e.lent(t.P, en)
		if a, ok := t.X.(App); ok {
			if g, ok := a.F.(Glob); ok && g.Name == core.RemovedName {
				if _, ok := p.(place); !ok {
					e.refuse("`remove` takes an entry out of a map a `var` holds, and what is given here, %s, is a value, which never changes: a name bound with `=`, or a parameter without `inout` (ADR 0047)", e.kindSaid(e.read(p)))
				}
			}
		}
		if _, ok := p.(place); !ok && t.Said != "" && !strings.Contains(t.Said, "#") && !PlantTableUnnamed {
			e.refuse("`:=` writes a `var`, and the place written here, %s, is none: a name bound with `=` is a value, which never changes "+
				"(ADR 0047). Declare it with `var x := …` where it is bound, or bind the new value to a new name", t.Said)
		}
		x := e.eval(t.X, en)
		if q, ok := p.(place); ok {
			x = e.inBuffer(q, x)
		}
		e.write(p, x)
		if q, ok := p.(place); ok && !e.cur.closed {
			e.stored(q, x, t.node, t.X.at())
		}
		return unit()
	case Ignore:
		// IN A FORMULA A DISCARD IS THE UNIT (ignore is !_A): its value is nothing the claim reads, and its effect is the
		// program's, made where the program runs it. A codomain owed at a call, ∀ w ∈ 0..9 : f(w) ∈ 0..9, of a λ that prints
		// and answers w, was undecided for the print (TestACallOfAnUnknownFunctionIsMade). PlantDiscardInClaim evaluates it.
		if e.logic != nil && !PlantDiscardInClaim {
			return unit()
		}
		e.discarding(t.X, en, false)
		return unit()
	case Require:
		v := e.eval(t.X, en)
		defer func(was asked) { e.on = was }(e.mark(t.No, t.Set, t.Name))
		return e.in(v, t.Set, t.Def, t.Name)
	case Where:
		e.where(t, en)
		return e.eval(t.Body, en)
	case Claim:
		return e.claimed(t, en)
	case The:
		return e.the(t, en)
	case Notation:
		return e.notation(t, en)
	case Written:
		return e.written(t, en)
	case Round:
		return e.round(t, en)
	case Segment:
		b, lo, hi := e.eval(t.B, en), e.eval(t.Lo, en), e.eval(t.Hi, en)
		e.segOwes(b, lo, hi)
		return e.part(b, lo, hi)
	case MapLit:
		var rows [][2]Val
		for _, r := range t.Rows {
			k := e.eval(r[0], en)
			rows = append(rows, [2]Val{k, e.eval(r[1], en)})
		}
		e.rowsOneSort(rows)
		e.keysApart(rows)
		return mapLit{rows}
	case Spread:
		return word{e.eval(t.X, en)}
	case Zero:
		if e.p.Defs[core.ZeroName] != nil {
			return e.eval(t.Call, en)
		}
		return e.zero(t.Set)
	case Out:
		return out{t.Set, t.No}
	case App:
		// A CHOICE UNDER AN APPLICATION DISTRIBUTES (the book's 5.10): (if c { f } else { g })(x̄) is
		// if c { f(x̄) } else { g(x̄) }, each path evaluating c, its arm, the arguments and the call once, in that order. A function
		// is a value of staging, so the choice of one is no value the program holds, and the join refused it.
		// PlantChoiceAppliedWhole applies the choice whole again.
		//
		// A CHOICE OF PRODUCTS IS JOINED, and what takes it apart runs once after it. `(p, q) = if c { … } else { … }` is such an application too, a product being held under one binder, and the function
		// it is given is the rest of the block: each such line had doubled what follows it, and twelve were 16,387 lines of Go (pairsjoined-2026-12-30). PlantPairsArmsCopied.
		if i, ok := t.F.(If); ok && e.logic == nil && !PlantChoiceAppliedWhole && (PlantPairsArmsCopied || i.jumps() || !e.ofProducts(i)) {
			arm := func(f Exp) func() Val {
				return func() Val { return e.eval(App{jump: t.jump, F: f, Args: t.Args, node: t.node}, en) }
			}
			return e.branch(e.eval(i.C, en), arm(i.A), arm(i.B))
		}
		if g, ok := t.F.(Glob); ok {
			if s, ok := e.setMade(g.Name, t.Args, en); ok {
				return s
			}
		}
		if g, ok := t.F.(Glob); ok && g.Name == core.StartName && e.logic == nil {
			return e.started(t, en)
		}
		// A PROOF CALLED IS USED (ADR 0268 item 1): what it needs owed and what it concludes known, and nothing run.
		if g, ok := t.F.(Glob); ok && e.logic == nil && e.prog.logicKind(g.Name) == "lemma" {
			e.useLemma(g.Name, e.terms(t.Args, en))
			return tup{}
		}
		was := e.cur.closed
		if v, ok := e.slotAt(t, en); ok {
			return v
		}
		f, as := e.called(t, en)
		// A CALL WHOSE ARGUMENT NEVER RETURNS IS THAT (ADR 0090, k ∘ h = h at an application's head and at its arguments): nothing of the call's is owed, for nothing reaches it.
		// `pow(b, positive(p - 1), p)` in the arm where p is 1 asked pow's `where` of no value, and the program was refused (golibrsa-2026-12-13)
		if !was && e.cur.closed && e.logic == nil && !PlantCallPastACrash {
			return nil
		}
		e.functionStatement(t, as)
		// A LITERAL IS NO TABLE AND NO FUNCTION: the evaluator applies a rule whose value is a literal, k ↦ c, by apply, and `3[0]` went the same way and was 3
		if l, ok := f.(lit); ok && len(as) == 1 && l.t.Kind != core.KStr && e.logic == nil && !PlantTwoKindsTogether {
			e.refuse("%s is read as a table or called, and it is %s", e.nameOf(f), e.setOfVal(f))
		}
		at, path := e.node, e.path
		e.node, e.path = t.node, along(e.path, t.node)
		v := e.apply(f, as)
		e.node, e.path = at, path
		return v
	}
	e.refuse("a tree the evaluator does not know: %T", t)
	return nil
}

// ofProducts says a tree's value is a product's, read off what one of its ends is; a variant is none, since what takes it apart is decided by its constructor in each arm.
func (e *ev) ofProducts(x Exp) bool {
	switch t := x.(type) {
	case Tuple:
		if len(t.Xs) == 0 {
			return false
		}
		tag, ok := t.Xs[0].(Lit)
		return !t.rel && !(ok && e.prog.tagOf[tag.T] != "")
	case If:
		return e.ofProducts(t.A) || e.ofProducts(t.B)
	case App:
		if l, ok := t.F.(Lam); ok {
			return e.ofProducts(l.Body)
		}
		// a pattern's rest: the value is the continuation's
		if len(t.Args) == 1 {
			if l, ok := t.Args[0].(Lam); ok {
				switch t.F.(type) {
				case If, App, Tuple:
					return e.ofProducts(l.Body)
				}
			}
		}
	case Cell:
		return e.ofProducts(t.Body)
	case Where:
		return e.ofProducts(t.Body)
	}
	return false
}

// PlantPairsArmsCopied puts what follows a choice of products into each of its arms, as before (TestAChoiceOfPairsIsJoined).
var PlantPairsArmsCopied bool

// PlantCallPastACrash applies a function to an argument that never returned (TestACallPastACrashIsTheCrash).
var PlantCallPastACrash bool

// cell is the environment a state binder's scope runs in.
func (e *ev) cell(t Cell, en *env) *env {
	v := e.apartFrom(e.eval(t.Init, en), t.Init, en, t.Body)
	e.nloc++
	if _, static := e.prog.staticAt[e.nloc]; !static {
		v = e.ownFirst(v, t.Body)
	}
	if t.Name != "" {
		if e.placeName == nil {
			e.placeName = map[int]string{}
		}
		e.placeName[e.nloc] = t.Name
	}
	e.store[e.nloc] = v
	if e.home == nil {
		e.home = map[int]*region{}
	}
	e.home[e.nloc] = e.cur
	e.opens(e.nloc, t.Body)
	if e.cur == nil || !e.cur.closed {
		e.stored(place{l: e.nloc}, v, 0, t.Init.at())
	}
	e.whole(e.nloc)
	if s, ok := e.prog.staticAt[e.nloc]; ok && e.logic == nil && !e.given_ {
		e.begin(s, v)
		e.store[e.nloc] = s
	}
	return &env{[]Val{place{l: e.nloc}}, en}
}

// whole notes a place that is for the whole run: of a block of the entry point's own that runs once. And whether it is bound
// where the code runs once per run at all, staging aside (slotOK): no loop's or rule's body around it (many), and no function a
// host is given (fn) or keeps (kept), whose body runs at each of its calls; a definition's body is staged at each call, each its
// own.
func (e *ev) whole(l int) {
	if e.run == nil {
		e.run, e.slotOK = map[int]bool{}, map[int]bool{}
	}
	ok := !e.cur.many && !e.cur.fn && !e.cur.kept
	for _, r := range e.outer {
		ok = ok && !r.many && !r.fn && !r.kept
	}
	once := ok && e.defs == 0 && len(e.cur.Params) == 0
	for _, r := range e.outer {
		once = once && (len(r.Params) == 0 || r == e.outer[0])
	}
	e.run[l] = once
	e.slotOK[l] = ok
}

// scoped evaluates a scope: at its end its places are gone but those a function of its value reaches (outlive), and a buffer in its value is the table it holds.
func (e *ev) scoped(f func() Val) Val {
	first := e.nloc + 1
	v := f()
	if e.cur.closed {
		return absent{}
	}
	on := e.outlive(v, first)
	v = e.leave(v, first, on)
	for id := first; id <= e.nloc; id++ {
		if !on[id] {
			delete(e.store, id)
		}
	}
	return v
}

// leave is a value as it leaves a scope: a live buffer in it frozen, but where its place goes on.
func (e *ev) leave(v Val, first int, on map[int]bool) Val {
	if e.holdsStorage(v, on) {
		return v // a buffer still, its place going on
	}
	switch v := v.(type) {
	case tab:
		return e.freeze(v)
	case mapv:
		if v.live {
			return mapv{v.shape, e.one(ir.Stmt{Op: ir.OFreeze, Args: []ir.V{e.atom(v.v)}}), false, v.cap}
		}
		return v
	case tup:
		vs := make([]Val, len(v.vs))
		for i, x := range v.vs {
			vs[i] = e.leave(x, first, on)
		}
		return v.with(vs)
	case rec:
		vs := make([]Val, len(v.vs))
		for i, x := range v.vs {
			vs[i] = e.leave(x, first, on)
		}
		return rec{v.labels, vs}
	case place:
		if v.l >= first {
			e.refuse("a place leaves its scope (ADR 0205, P1)")
		}
	}
	return v
}

// constTable is a table of constants as the program holds it: made where it is read, once per run of that point; and where that
// point may run more than once, a loop's body or a rule's, made once in front of the outermost such loop, where everything it
// depends on (constants) is already made. Made at each read, a literal table read in a loop was allocated at each turn (the JSON
// tree on windows, 2.3x the old compiler's); made at the function's top whatever reads it (7e59053e), the window procedure built
// every command's tables at every message, each read only in its command's arm (trp.exe 36,864 → 45,056 bytes).
func (e *ev) constTable(g graph) tab {
	// A TABLE THAT IS STATIC DATA IS A CONSTANT (ADR 0209), read where it is read as an integer literal is: its read costs
	// nothing, and made elsewhere it was a value the blocks around its read took as an argument (the JSON tree 1.10 → 1.18×
	// against the old compiler, read in front of its loop)
	if e.static(g) && !PlantConstTableAtTop {
		return e.materialize(g)
	}
	// the outermost region around the read that may run more than once, if any
	var top *region
	for _, r := range append(append([]*region(nil), e.outer...), e.cur) {
		if r.many {
			top = r
			break
		}
	}
	if top == nil && !PlantConstTableAtTop {
		return e.materialize(g) // the point runs once: made there, in the arm that reads it
	}
	// a function a host is given is its own top: made where it is read
	if e.cur.fn {
		return e.materialize(g)
	}
	for _, r := range e.outer {
		if r.fn {
			return e.materialize(g)
		}
	}
	if PlantConstTableAtTop {
		top = nil
	}
	key := constKey{top, &g.vs[0], len(g.vs)}
	if t, ok := e.consts_[key]; ok {
		return t
	}
	r := &region{Region: &ir.Region{}}
	cur := e.cur
	e.cur = r
	shape := e.element(g)
	cols := make([]Val, len(atoms(shape)))
	for c := range cols {
		cols[c] = e.sortedColumn(g, shape, c)
	}
	e.cur = cur
	// placed in front of the loop when the loop is made (pendingFor), or under the fault at the body's top (top): a region being
	// written is truncated to a length where code is undone, so nothing is placed in one while it is written
	if top == nil {
		e.hoisted = append(e.hoisted, r.Stmts...)
	} else {
		top.pending = append(top.pending, r.Stmts...)
	}
	t := tab{shape: shape, cols: cols}
	if e.consts_ == nil {
		e.consts_ = map[constKey]tab{}
	}
	e.consts_[key] = t
	return t
}

// pendingFor emits, in front of the loop whose body is body, the tables of constants made for it.
func (e *ev) pendingFor(body *region) {
	for _, s := range body.pending {
		e.emit(s)
	}
	body.pending = nil
}

type constKey struct {
	top *region
	at  *Val
	n   int
}

// PlantConstTableAtTop makes every table of constants at its function's top, as 7e59053e did: TinyRetroPad's window procedure then
// builds every command's tables at every message (TestAConstantTableIsMadeWhereItIsRead).
var PlantConstTableAtTop bool

// column is a table of constants' c-th column. Where every element is an integer constant it is STATIC DATA (consttables-research):
// the program's one copy, read where it is read, made never and released never, named by its integers; otherwise the table made of
// its elements.
func (e *ev) column(g graph, shape Val, c int) Val {
	if xs, ok := e.staticInts(g, shape, c); ok && !e.anew { // one a header says is new is no part of the pool (made)
		h := fnv.New64a()
		for _, x := range xs {
			fmt.Fprintf(h, "%d,", x)
		}
		d := e.one(ir.GlobalTable(fmt.Sprintf("tbl%x", h.Sum64()), xs))
		e.b.Declare(d.v, "array int")
		return d
	}
	as := make([]ir.V, len(g.vs))
	for i, x := range g.vs {
		as[i] = e.atom(like(shape, x)[c])
	}
	return e.one(ir.Stmt{Op: ir.OArray, Args: as})
}

// staticInts are a table's c-th column as static data's integers, where every element is an integer the target's word holds, or its unsigned
// word, so no printer meets an element of ℤ. Every target's word was asked, JavaScript's ±(2⁵³ − 1) the narrowest, and a table of 64 bits, the powers of ten a double's digits are read off by, was
// made at each call that read it (f64text-2026-12-23). PlantStaticWordNarrowest.
func (e *ev) staticInts(g graph, shape Val, c int) ([]*big.Int, bool) {
	if PlantNoStaticTables || len(g.vs) == 0 {
		return nil, false
	}
	xs := make([]*big.Int, 0, len(g.vs))
	lo, hi := new(big.Int), new(big.Int)
	for _, x := range g.vs {
		a := like(shape, x)[c]
		// A SLOT NO CONSTRUCTOR SELECTS IS ⊥, and any value refines ⊥: a variant's payload slot under another tag is never read,
		// its tag deciding, so it is 0 in static data. Not, a table of a variant's constants (a parsing machine's program) was
		// no static data and was made where it was read, at every round of the machine (jsongrammar). PlantAbsentNotStatic.
		if _, bot := a.(absent); bot && !PlantAbsentNotStatic {
			xs = append(xs, new(big.Int))
			continue
		}
		var n *big.Int
		switch a := a.(type) {
		case lit:
			if a.t.Kind != core.KInt {
				return nil, false
			}
			n = big.NewInt(a.t.Int)
		case num:
			n = a.n
		default:
			return nil, false
		}
		if PlantStaticWordNarrowest && n.BitLen() > 53 {
			return nil, false
		}
		if lo.Cmp(n) > 0 {
			lo = n
		}
		if hi.Cmp(n) < 0 {
			hi = n
		}
		xs = append(xs, n)
	}
	return xs, hi.BitLen() <= 53 && lo.BitLen() <= 53 || e.tg.Word.Contains(lo, hi) || e.tg.Word.Unsigned && e.tg.Word.ContainsU(lo, hi)
}

// PlantStaticWordNarrowest makes a table of constants past ±(2⁵³ − 1) where it is read, on every target, as before (TestATableOfWordsIsStaticData).
var PlantStaticWordNarrowest bool

// PlantAbsentNotStatic keeps a column holding a slot no constructor selects out of static data, as before
// (TestATableOfAVariantsConstantsIsStatic).
var PlantAbsentNotStatic bool

// A TABLE BY A RULE IS ITS GRAPH WHERE IT IS READ AT A RUN-TIME INDEX (jsongrammar-2026-12-17): a table is a function on
// [0, n), and where n is known and the rule's value at each k is a constant, the function is its graph {(k, f(k))}, read as a
// table of constants is, one load. Applied to the run's index instead, the rule is staged over an unknown k: `cat(a, b)`'s
// `if k < len(a)` became a search over the concatenation, 2.5 times a parsing machine's run and 6.5 s of its compile in the
// prover. Only where the rule chooses or loops (controls): arithmetic alone is computed at i. Tried at each k under a snapshot,
// and given up, its code undone, where a value is not static, code other than obligations was written, or n is past
// ruleGraphMost; one value at every k is that value. PlantRuleReadAsRule reads every rule as its rule.
func (e *ev) ruleGraph(t rule) (g graph, one Val, ok bool) {
	nl, isLit := t.n.(lit)
	if !isLit || nl.t.Kind != core.KInt || nl.t.Int <= 0 || nl.t.Int > ruleGraphMost {
		return graph{}, nil, false
	}
	// A STATIC TABLE IS A VALUE, its graph computed once (call-by-need): a rule is its λ, the environment it was made in and what its
	// places held there (ADR 0253), and where its graph wrote nothing down, the same rule has the same graph wherever it is read.
	// Recomputed, a table made of tables made of tables (lib/grammar's cat of cats) cost each level every level beneath it, and peg's
	// grammar of grammars passed staging's step limit. PlantRuleGraphForgotten computes it at each read.
	key, keyed := ruleKey{}, false
	if c, isClo := t.f.(clo); isClo && e.logic == nil && !PlantRuleGraphForgotten {
		key, keyed = ruleKey{c.lam.id, c.env, t.at, nl.t.Int, t.into}, true
		if m, hit := e.graphs[key]; hit {
			return m.g, m.one, true
		}
		// A CONSTANT'S TABLE IS THE PROGRAM'S: its rule stands in no environment, so what it is depends on nothing of whoever reads it. An evaluator is made for each definition decided and for each
		// attempt at an entry, and the powers of ten that a double is written by were computed seven times in a compile (constgraph-2026-12-28). PlantConstantGraphEach.
		if m, hit := e.prog.graphs[key]; hit && !PlantConstantGraphEach {
			return m.g, m.one, true
		}
	}
	GraphsComputed.Inc()
	defer func() {
		if ok && keyed {
			if e.graphs == nil {
				e.graphs = map[ruleKey]ruleMemo{}
			}
			e.graphs[key] = ruleMemo{g, one}
			if key.env == nil && key.at == nil {
				if e.prog.graphs == nil {
					e.prog.graphs = map[ruleKey]ruleMemo{}
				}
				e.prog.graphs[key] = ruleMemo{g, one}
			}
		}
	}()
	start := e.snap()
	vs := make([]Val, nl.t.Int)
	same := true
	for k := range vs {
		v := e.entryAt(t, integer(int64(k)))
		// what is written may be obligations alone, an inner table's index at a known k, owed as a read at k owes them
		obligations := true
		for _, st := range e.cur.Stmts[start.stmts:] {
			obligations = obligations && st.Op == ir.ORequire
		}
		if !static(v) || !obligations {
			e.undo(start)
			return graph{}, nil, false
		}
		if len(e.cur.Stmts) > start.stmts {
			keyed = false // obligations written: owed again at the next read
		}
		vs[k] = v
		same = same && (k == 0 || sameValue(vs[0], v))
	}
	if same {
		return graph{}, vs[0], true
	}
	return graph{vs}, nil, true
}

// entryAt is a rule's value at a known index, as a value and not as code: the calls it makes are given their constants. Given run-time values in their place, as a block's are on LLVM (general), a table
// whose rule calls a definition was no graph there, its rule staged at the read, and the prover asked of powers of ten it did not know (f64text-2026-12-23). PlantEntryIsCode.
func (e *ev) entryAt(t rule, i Val) Val {
	was := e.valued
	e.valued = !PlantEntryIsCode
	defer func() { e.valued = was }()
	return e.ruleAt(t, i)
}

// PlantEntryIsCode computes a table's entries as the program's code is written, as before (TestATableOfWordsIsStaticData).
var PlantEntryIsCode bool

// controls says a rule's body chooses or loops: applied at an unknown k it would be staged as control, a search over its arms,
// where its graph is one load. A body of arithmetic alone is computed at i, as chapter 14 has a fused table: `array { k * k : k }`
// read at i is i * i, which a load of squares would not beat. A rule given by a definition's name keeps its rule.
func (e *ev) controls(f Val) bool {
	c, ok := f.(clo)
	if !ok {
		return false
	}
	if PlantRuleGraphAlways {
		return true
	}
	found := false
	walkExp(c.lam.Body, 0, func(x Exp, _ int) bool {
		switch x := x.(type) {
		case If, Loop:
			found = true
		case Glob: // what it calls chooses for it: PlantCalledChoiceUnseen
			if !PlantCalledChoiceUnseen && !found {
				found = e.chooses(x.Name)
			}
		}
		return !found
	})
	return found
}

// chooses is whether the program's definition n chooses or loops, or calls one that does.
func (e *ev) chooses(n string) bool {
	if yes, was := e.prog.choosing[n]; was {
		return yes
	}
	if e.prog.choosing == nil {
		e.prog.choosing = map[string]bool{}
	}
	e.prog.choosing[n] = false // one that calls itself is the logic's
	d := e.p.Defs[n]
	if d == nil || d.Kind != core.KFn || e.p.Logic[n] != "" {
		return false
	}
	found := false
	walkExp(e.rd.exp(d), 0, func(x Exp, _ int) bool {
		switch x := x.(type) {
		case If, Loop:
			found = true
		case Glob:
			found = found || e.chooses(x.Name)
		}
		return !found
	})
	e.prog.choosing[n] = found
	return found
}

// PlantCalledChoiceUnseen takes a rule that chooses in a definition it calls for arithmetic, as before (TestATableOfWordsIsStaticData).
var PlantCalledChoiceUnseen bool

// ruleGraphMost is the longest table by a rule held as its graph where it is read at a run-time index.
const ruleGraphMost = 1 << 12

// PlantRuleReadAsRule reads a table by a rule at a run-time index as its rule, as before (TestATableByARuleIsItsGraph).
var PlantRuleReadAsRule bool

// PlantRuleGraphAlways holds a rule of arithmetic alone as its graph too: `array { k * k : k }` read at i is then a load of squares
// (TestATableByARuleIsItsGraph).
var PlantRuleGraphAlways bool

// static says every column of a table of constants is static data.
func (e *ev) static(g graph) bool {
	shape := e.element(g)
	for c := range atoms(shape) {
		if _, ok := e.staticInts(g, shape, c); !ok {
			return false
		}
	}
	return true
}

// PlantNoStaticTables makes every table of constants where it is read, as before consttables-research.
var PlantNoStaticTables bool

// materialize is a table of constants made where it is read.
func (e *ev) materialize(g graph) tab {
	shape := e.element(g)
	cols := make([]Val, len(atoms(shape)))
	for c := range cols {
		cols[c] = e.sortedColumn(g, shape, c)
	}
	out := tab{shape: shape, cols: cols}
	if n, ok := tableOf(out); ok {
		if e.literalOf == nil {
			e.literalOf = map[ir.V]graph{}
		}
		e.literalOf[n] = g
	}
	return out
}

// top puts what was hoisted at the top of a function's body.
func (e *ev) top(body *ir.Region) {
	body.Stmts = append(e.hoisted, body.Stmts...)
	e.hoisted = nil
}

// newBuffer is a fresh buffer or map.
func (e *ev) newBuffer(t Build, en *env) Val {
	n := e.eval(t.N, en)
	shape, ok := e.shape[t.id]
	if t.Map {
		return mapv{shape, e.one(ir.Stmt{Op: ir.ONewMap, Args: []ir.V{e.atom(n)}}), true, n}
	}
	if !ok {
		shape = dyn{unfoundOf(t.id)}
	}
	return e.fresh(n, shape)
}

// building evaluates a buffer's scope, again if a store says its elements have another shape.
func (e *ev) building(t Build, f func() Val) (v Val) {
	// WHAT A STORE SAID IS OF THIS BUFFER, not of the place in the source that makes it: a definition opened in two calls makes one of numbers and one of a variant's values there
	if was, had := e.shape[t.id]; !PlantShapeOfThePlace {
		delete(e.shape, t.id)
		defer func() {
			if delete(e.shape, t.id); had {
				e.shape[t.id] = was
			}
		}()
	}
	e.builds = append(e.builds, t.id)
	defer func() { e.builds = e.builds[:len(e.builds)-1] }()
	for {
		again := false
		func() {
			gone := len(e.log)
			cur, st, ren, outer, held, s := e.cur, copyStore(e.store), e.ren, len(e.outer), e.during, e.snap()
			defer func() {
				if x := recover(); x != nil {
					r, ok := x.(reshape)
					if ok && e.isAnothers(t.id, r.was) {
						panic(x)
					}
					old, known := e.shape[t.id]
					if !ok || known && len(atoms(old)) == len(atoms(r.shape)) && !saysAddress(old, r.shape) {
						panic(x)
					}
					if known && !refines(r.shape, old) {
						what := "a table"
						if t.Map {
							what = "a map"
						}
						e.refuse("%s holds %s, and what is stored in it here is %s: it holds values of one set (data.md)", what, e.shapeSaid(old), e.shapeSaid(r.shape))
					}
					e.cur, e.store, e.ren, e.outer = cur, st, ren, e.outer[:outer]
					e.back(held)
					e.undo(s)
					e.forget(gone)
					e.shape[t.id] = r.shape
					again = true
				}
			}()
			v = f()
		}()
		if !again {
			return v
		}
	}
}

// isAnothers says that a store into a table or a map of shape was is into another buffer's than id's. The innermost scope took what any store said for its own, so an address put in the outer of two tables made the inner,
// `array { 0 : _ ∈ 0..3 }`, a table of addresses (servers-2026-12-26 §5). PlantInnermostTakesTheShape.
func (e *ev) isAnothers(id int, was Val) bool {
	if PlantInnermostTakesTheShape || was == nil {
		return false
	}
	if d, ok := was.(dyn); ok && d.v <= -1000 {
		return d.v != unfoundOf(id)
	}
	for _, o := range e.builds {
		if s, ok := e.shape[o]; ok && o != id && reflect.DeepEqual(s, was) {
			return !reflect.DeepEqual(e.shape[id], was)
		}
	}
	return false
}

// PlantInnermostTakesTheShape has the innermost buffer's scope take what a store into any buffer says of its elements (TestAnAddressInTheOuterOfTwoTables).
var PlantInnermostTakesTheShape bool

// PlantShapeOfThePlace keeps a buffer's shape for whatever the same place in the source makes next, as before (TestADefinitionsTableIsOfItsCallsSet).
var PlantShapeOfThePlace bool

// PlantAdoptShares takes a frozen table a name holds as the buffer's storage, no copy (cmd/build's
// TestAResultThatIsItsParameterIsACopy).
var PlantAdoptShares bool

// PlantMapCopyShares takes a frozen map a name holds as the buffer itself, no copy: the copy's inserts are then the source's
// (cmd/build's TestAMapValueIntoAVarIsACopy).
var PlantMapCopyShares bool

// adoptCopy is adopt with no move: a table's contents in a fresh buffer, a live table or map as it is.
func (e *ev) adoptCopy(v Val) Val {
	if t, ok := v.(tab); ok && !t.live {
		n := e.length(v)
		return e.fill(e.fresh(n, e.element(e.tableLike(v))), n, v)
	}
	return e.adopt(v)
}

// wholeCopy is a table in storage nobody else has, to its last row: a host given a table of tables writes the rows it finds.
func (e *ev) wholeCopy(v Val) Val {
	if g, ok := v.(graph); ok {
		if len(g.vs) == 0 {
			return v // nothing to write
		}
		if _, rows := e.element(v).(tab); !rows || PlantRowsShared {
			return e.adoptCopy(v) // a table of constants is the program's one copy (ADR 0209)
		}
		vs := make([]Val, len(g.vs))
		for i, x := range g.vs {
			vs[i] = e.wholeCopy(x)
			if b, ok := vs[i].(tab); ok {
				vs[i] = e.freeze(b)
			}
		}
		return graph{vs: vs}
	}
	t, ok := v.(tab)
	if !ok {
		return e.adoptCopy(v)
	}
	el := e.element(v)
	if _, rows := el.(tab); !rows || PlantRowsShared {
		return e.adoptCopy(v) // a live one is its own already
	}
	n := e.length(v)
	return e.fillBy(e.fresh(n, el), n, func(i Val) Val {
		row := e.wholeCopy(e.at(t, i))
		if b, ok := row.(tab); ok {
			return e.freeze(b)
		}
		return row
	})
}

// PlantRowsShared copies a table of tables' rows by their references alone (TestACellsTableIsItsOwn).
var PlantRowsShared bool

// PlantBorrowUnowned lends a definition the place as it holds its value, a frozen table included.
var PlantBorrowUnowned bool

// heldBy is as, the parameters of l bound to them. A NAME THAT IS USED AGAIN HOLDS ITS TABLE (mapvalue-2026-12-07's finding): a buffer that takes it is a copy, never its storage, whatever way the table comes to it: `before = made(); var after := id(before)`, before read
// after. It was asked of what is written after the `:=`, so a definition that handed the table back, a record's part and a function's tail had it moved, and P3 refused the program. PlantAdoptHeldMoved moves it.
func heldBy(l Lam, as []Val) []Val {
	if PlantAdoptHeldMoved {
		return as
	}
	out, own := as, false
	for i, a := range as {
		if i < len(l.again) && l.again[i] {
			if b, is := named(a); is {
				if !own {
					out, own = append([]Val(nil), as...), true
				}
				out[i] = b
			}
		}
	}
	return out
}

// named is v with each fresh table in it held by a name, and whether there is one.
func named(v Val) (Val, bool) {
	each := func(vs []Val) ([]Val, bool) {
		var out []Val
		for i, x := range vs {
			if y, is := named(x); is {
				if out == nil {
					out = append([]Val(nil), vs...)
				}
				out[i] = y
			}
		}
		return out, out != nil
	}
	switch t := v.(type) {
	case tab:
		if len(t.fresh) > 0 && !t.named {
			t.named = true
			return t, true
		}
	case tup:
		if vs, is := each(t.vs); is {
			t.vs = vs
			return t, true
		}
	case rec:
		if vs, is := each(t.vs); is {
			t.vs = vs
			return t, true
		}
	}
	return v, false
}

// PlantAdoptHeldMoved moves a table a name still holds into the adopting buffer, as before: a read of the name after the
// buffer's store is refused by P3 (cmd/build's TestAMapValueIntoAVarIsACopy).
var PlantAdoptHeldMoved bool

// moves is where the statements begin that end t's buffer, and whether nothing has read the table since: after them stand claims of it alone, what the function that made it ensures. A function with an `ensure` gave a table that was
// copied into the `var` that took it. PlantPromisedIsCopied.
func (e *ev) moves(t tab) (int, bool) {
	k, n := len(t.fresh), len(e.cur.Stmts)
	for ; n > 0 && e.cur.Stmts[n-1].Op == ir.ORequire && !PlantPromisedIsCopied; n-- {
	}
	if k == 0 || k != len(t.cols) || n < k || t.named {
		return 0, false
	}
	for i, c := range t.cols {
		s := e.cur.Stmts[n-k+i]
		if d, ok := c.(dyn); !ok || s.Op != ir.OFreeze || s.Res[0] != d.v {
			return 0, false
		}
	}
	return n - k, true
}

// PlantPromisedIsCopied copies a table whose maker promises something of it, as before (TestATableThatGrowsIsNotCopied).
var PlantPromisedIsCopied bool

// adopt is a buffer that begins with a table's contents: the table's own storage where nothing else holds it, else a copy.
func (e *ev) adopt(v Val) Val {
	switch t := v.(type) {
	case tab:
		if at, ok := e.moves(t); ok {
			out, is := tab{shape: t.shape, live: true}, map[ir.V]ir.V{}
			for i, x := range t.fresh {
				out.cols = append(out.cols, dyn{x})
				is[e.cur.Stmts[at+i].Res[0]] = x
			}
			said := e.cur.Stmts[at+len(t.fresh):]
			e.cur.Stmts = e.cur.Stmts[:at]
			for _, s := range said { // of the table's contents, which the buffer has until it is written
				s.Args = slices.Clone(s.Args)
				for i, a := range s.Args {
					if b, ok := is[a]; ok {
						s.Args[i] = b
					}
				}
				e.cur.Stmts = append(e.cur.Stmts, s)
			}
			return out
		}
		if t.live {
			return t
		}
		if PlantAdoptShares {
			t.live = true
			return t
		}
	case mapv:
		// A MAP VALUE INTO A BUFFER IS ITS COPY (ADR 0216, hamza 2026-12-07: "if passed linear you can modify it, if not you
		// can't and it will be copied"): a live map is the buffer already, as a live table is; a value, its pairs in a fresh
		// map buffer, the identity on the abstraction, at its source's capacity
		if t.live {
			return t
		}
		if PlantMapCopyShares {
			t.live = true
			return t
		}
		return mapv{t.shape, e.one(ir.Stmt{Op: ir.OCopyMap, Args: []ir.V{e.atom(t.v)}}), true, t.cap}
	case mapLit:
		e.refuse("a map literal into a buffer: write `var m := map(c)` and insert its rows")
	}
	n := e.length(v)
	b := e.fresh(n, e.element(e.tableLike(v)))
	if set, ok := ofOneZero(v); ok && !PlantZeroRuleFilled {
		return e.ofZeros(b, set)
	}
	return e.fill(b, n, v)
}

// PlantZeroRuleFilled fills a table made of zeros with them wherever it is no `var`'s own first value, a record's part or one assigned (TestARecordsZerosAreTheHosts).
var PlantZeroRuleFilled bool

// ofOneZero is what a buffer of v's contents is claimed to be (madeOf) where v is a rule whose every element is the zero of one sort: a fresh buffer holds it already, as `var t := array { 0 : … }` does by D (core's localBinder).
func ofOneZero(v Val) (string, bool) {
	r, ok := v.(rule)
	if !ok {
		return "", false
	}
	c, ok := r.f.(lit)
	if !ok {
		return "", false
	}
	switch t := c.t; {
	case t.Kind == core.KInt && t.Int == 0:
		return core.ZerosSet, true
	case t.Kind == core.KBool && t.Int == 0:
		return "buffer bool", true
	case t.Kind == core.KDec && t.Dec.P.Sign() == 0:
		return "buffer f64", true
	}
	return "", false
}

// ofZeros is a fresh buffer of one column as one made of the zero that set says.
func (e *ev) ofZeros(w tab, set string) tab {
	m := madeOf[set]
	d, ok := w.cols[0].(dyn)
	if ok {
		e.b.OwesElement(d.v, m.elem, m.said, e.line)
	}
	e.sorts[m.leaf] = m.sort
	w.shape = dyn{m.leaf}
	if ok && set == core.ZerosSet && !PlantZerosOfNoSort {
		e.sortIs(d.v, zerosSort)
	}
	return w
}

func (e *ev) tableLike(v Val) Val {
	switch v := v.(type) {
	case dyn:
		return tab{shape: dyn{-1}, cols: []Val{v}}
	case seg:
		return e.tableLike(v.b)
	case shifted:
		return e.tableLike(v.b)
	}
	return v
}

// the is a claim a program or the compiler makes of a value.
// PlantBinderSetUnbound reads a binder's claim on a name that is no set as no claim, as before (TestABindersSetIsOwed).
var PlantBinderSetUnbound bool

func (e *ev) the(t The, en *env) Val {
	v := e.eval(t.X, en)
	if l, ok := t.Set.(Lit); ok && l.T.Kind == core.KStr {
		defer func(was asked) { e.on = was }(e.mark(t.No, l.T.Str, "the value"))
	}
	// A TABLE MADE OF A ZERO HOLDS VALUES OF THE ZERO'S SET (madeOf, onekind.go): of `0`, any set of numbers, the stores saying which
	if l, ok := t.Set.(Lit); ok && l.T.Kind == core.KStr && e.logic == nil {
		if m, ok := madeOf[l.T.Str]; ok {
			w, ok := e.read(v).(tab)
			if ok && !ir.PlantZerosOfAnyKind {
				if _, leaf := w.shape.(dyn); !leaf {
					e.refuse("this table is made of %s, and its elements are %s: make it of a value of that set", m.said, e.kindSaid(w.shape))
				}
				if d, ok := w.cols[0].(dyn); ok {
					e.b.OwesElement(d.v, m.elem, m.said, e.line)
				}
				e.sorts[m.leaf] = m.sort
				w.shape = dyn{m.leaf}
				v = w
			}
			if l.T.Str == core.ZerosSet {
				if ok && !PlantZerosOfNoSort {
					if d, is := w.cols[0].(dyn); is {
						e.sortIs(d.v, zerosSort)
					}
				}
				return v
			}
		}
		if parts, ok := strings.CutPrefix(l.T.Str, core.ZeroPartsSet); ok {
			return e.zeroParts(v, parts)
		}
	}
	if l, ok := t.Set.(Lit); ok && l.T.Kind == core.KStr {
		// A SET'S NAME DENOTES A SET (ADR 0073), a binder's as a header's: `x ∈ Nosuch = e` compiled, its claim read by nobody
		// (specj-2026-12-12). PlantBinderSetUnbound.
		if u := e.tg.UnboundSet(l.T.Str, e.p.Sums); u != "" && !PlantBinderSetUnbound {
			if r, ok := core.MapKeyRange(l.T.Str); ok {
				e.refuse("the claim ∈ a map whose keys are in %s: a map's keys are claimed of Int or of String alone (maps.md)", core.ShowSet(r))
			}
			e.refuse("the claim ∈ %s names %s, which is no set: not one of the language's and not declared by target %s "+
				"(spec/typevalues.md §1a)", core.ShowSet(l.T.Str), core.ShowName(u), e.tg.Name)
		}
		if l.T.Str == zerosOfPoint { // what the table is made of, which types it: what is stored in it is claimed above, and the host may write its own there (ir/hostwrites.go)
			defer e.b.MadeOfZeros(e.b.SortsOwed())
		}
		return e.in(v, l.T.Str, core.ClaimDef, "the value")
	}
	if _, ok := t.Set.(Var); ok { // a set the definition is given (core/desugar.go)
		ty, why := e.givenSet(e.eval(t.Set, en))
		if why != "" {
			e.refuse("the claim names what the definition is given, and that is %s", why)
		}
		defer func(was asked) { e.on = was }(e.mark(t.No, ty, "the value"))
		return e.in(v, ty, core.ClaimDef, "the value")
	}
	return v
}

// givenSet is a static set's spelling, or what the value is where it is none.
func (e *ev) givenSet(v Val) (string, string) {
	switch s := e.read(v).(type) {
	case set:
		return s.ty, ""
	case tup: // a range, its ends (ADR 0213)
		if len(s.vs) == 2 {
			lo, ok1 := intOf(s.vs[0])
			hi, ok2 := intOf(s.vs[1])
			if ok1 && ok2 {
				if lo.Cmp(hi) > 0 {
					return "", "∅, a range whose ends cross"
				}
				return "int " + lo.String() + " " + hi.String(), ""
			}
			return "", "a pair, or a range whose ends are known only when the program runs"
		}
	}
	return "", kind(v) + ", which is no set"
}

// PlantRoundedOntoNoSet says of a rounding onto a name that is no set what a later one could not do with it, as before (TestARoundingNamesASet).
var PlantRoundedOntoNoSet bool

// PlantRoundedConstantOfNoClaim gives a constant's rounding no value in a claim, as before: `array { round(F32, 1) : _ ∈ 0..2 }` given to a function that compares its elements was not decided (TestARoundedConstantIsReadInAClaim).
var PlantRoundedConstantOfNoClaim bool

// roundedHere is a constant's rounding, a constant: in what is computed on a grid, where the code would make the same number; in a claim onto the floats too, the element of the set nearest it, which is what the code computes (numbers.md §3).
// One outside the set is no element of it, and is left to who decides the rounding.
func (e *ev) roundedHere(set_, mode string, x Val) (Val, bool) {
	if e.logic == nil {
		return rounded(set_, mode, x)
	}
	if PlantRoundedConstantOfNoClaim {
		return nil, false
	}
	if v, ok := rounded(set_, mode, x); ok {
		return v, true
	}
	q, ok := ratOf(x)
	g, isFloat := core.FloatGrid(set_)
	if !ok || !isFloat || mode == "sat" {
		return nil, false
	}
	r := g.Round(q, mode)
	if lo, hi, ends := core.F64Range(set_); !g.InRange(r) || ends && (r.Cmp(lo.Rat()) < 0 || r.Cmp(hi.Rat()) > 0) {
		return nil, false
	}
	return numeral(r), true
}

func (e *ev) round(t Round, en *env) Val {
	if !emit.PlantRoundedNameUnread { // the set is what its name denotes, a target's or a module's of it too, `glsl.F32`
		t.Set = e.prog.denotes(t.Set)
	}
	// and is asked here, before a second rounding is refused for what this one gives (raylib's wall 61)
	if u := e.tg.UnboundSet(t.Set, e.p.Sums); u != "" && !PlantRoundedOntoNoSet {
		e.refuse("round(%s, …) names %s, which is no set: not one of the language's and not declared by target %s "+
			"(spec/typevalues.md §1a)", core.ShowSet(t.Set), core.ShowName(u), e.tg.Name)
	}
	s := ir.Stmt{Op: ir.ORound, Type: t.Set, Name: t.Mode, Scoped: t.Scoped}
	if q, ok := t.X.(App); ok {
		if g, ok := q.F.(Glob); ok && g.Name == core.QuoName && len(q.Args) == 2 {
			vs := e.evals(q.Args, en)
			e.noHostDouble(vs...)
			if c, ok := quotient(vs[0], vs[1]); ok {
				if v, ok := e.roundedHere(t.Set, t.Mode, c); ok {
					return e.foldedOf(v, core.App(core.Name(core.RoundName), core.Str(t.Set), e.said_(core.QuoName, vs), core.Str(t.Mode)))
				}
			}
			s.Args = e.atoms(vs)
			s.Src = core.App(core.Name(core.RoundName), core.Str(t.Set), e.said_(core.QuoName, vs), core.Str(t.Mode))
			return e.one(s)
		}
	}
	x := e.eval(t.X, en)
	e.noHostDouble(x)
	if v, ok := e.roundedHere(t.Set, t.Mode, x); ok {
		return e.foldedOf(v, core.App(core.Name(core.RoundName), core.Str(t.Set), e.said_("", []Val{x}).Kids[1], core.Str(t.Mode)))
	}
	s.Args = []ir.V{e.atom(x)}
	s.Src = core.App(core.Name(core.RoundName), core.Str(t.Set), e.said_("", []Val{x}).Kids[1], core.Str(t.Mode))
	return e.one(s)
}

// global is what a name is: a definition's value, a primitive, a set.
func (e *ev) global(n string) Val {
	e.prog.unrefused(n)
	if n == core.AnyName {
		return absent{}
	}
	if s, ok := core.SetNamed(n); ok { // a family's set, in its member (family.go)
		return set{s}
	}
	if strings.HasPrefix(n, core.MakerPrefix) || strings.HasPrefix(n, core.ObjectPrefix) {
		return glob{n}
	}
	if p, ok := e.tg.Prims.Get(n); ok {
		if len(p.Args) == 0 && len(p.Static) == 0 && (p.Form != "" || p.CSym != "") && p.Kind != "stmt" {
			return e.reflect(p, e.b.Call(e.cur.Region, n, p, nil))
		}
		return glob{n}
	}
	if n == "elems" && e.p.Defs[n] == nil { // a set former's argument, whose names no module resolved
		n = core.ElemsName
	}
	switch n {
	case core.ElemsName:
		if e.logic == nil {
			e.refuse("elems(t) is the set of t's elements, and stands in a claim: in a computation a set has no representation (ADR 0049)")
		}
		return glob{n}
	case core.SuchName:
		if e.logic == nil {
			e.refuse("a set with a condition, { x ∈ S : φ }, is given to a law, in a claim: in a computation a set has no representation (ADR 0049)")
		}
		return glob{n}
	case core.QedName, core.QuoName, core.IncludedName, "inf", "sup", "..", "array", "map", core.TableName, "len", "alloc", "abandon",
		core.ReceiveName, core.PassName, core.SelfName, core.SendName, core.WatchName, core.AfterName:
		return glob{n}
	case "+inf", "-inf": // a quantifier's open end, ℕ's +inf (core.quantifierSet), which the logic reads (openEnd)
		if !PlantOpenEndUnbound {
			return glob{n}
		}
	}
	switch e.prog.logicKind(n) {
	case "spec": // a symbol of the logic, with its equation (lemma.go)
		return glob{n}
	case "lemma":
		e.refuse("%s is a theorem with its proof, and no value: it is used by its call, `%s(…)` (ADR 0268)", core.ShowName(n), core.ShowName(n))
	}
	if d := e.p.Defs[n]; d != nil {
		e.depth++
		if e.depth > 5000 {
			e.refuse("%s does not end", core.ShowName(n))
		}
		v := e.eval(e.rd.exp(d), nil)
		if strings.HasSuffix(n, "#tag") {
			v = e.tagged(n, v)
		}
		if c, ok := v.(clo); ok && c.env == nil {
			c.def = n
			v = c
		}
		v = e.ofVariant(n, v)
		e.depth--
		return v
	}
	if n == core.ZeroName {
		return glob{n}
	}
	if e.logic != nil && (n == "Int" || n == core.NatSet) {
		if n == core.NatSet {
			return tup{vs: []Val{integer(0), glob{"+inf"}}}
		}
		return set{n}
	}
	if n == core.NatSet {
		return set{"int 0 +inf"}
	}
	if _, ok := e.tg.Prims.Get("go." + n); ok && e.logic != nil {
		return glob{"go." + n}
	}
	if e.logic != nil && logicName(n) {
		return glob{n}
	}
	if _, ok := e.tg.Types[n]; ok {
		return set{n}
	}
	if _, ok := e.tg.Aliases[n]; ok { // a target's set by a name of its own
		return set{e.tg.SetIn("", n)}
	}
	// a language's set named in a term, `F64`, is the target's type of its core word (core's scope, LangSetWord)
	if w := core.LangSetWord(n); w != "" && !core.PlantLangSetUnbound {
		if _, ok := e.tg.Types[w]; ok {
			return set{w}
		}
	}
	if e.textAt != "" { // a name that a notation's text writes
		e.refuse("the notation's text is refused%s: %s is not bound: it is not a parameter, not a definition, and not a primitive on this target", e.textAt, core.ShowName(n))
	}
	if core.LanguageSignature[n] {
		e.refuse("%s is not bound: it is the language's, which a claim may say anywhere, and this target has no realization of it for what is computed (`realize`, ADR 0088)", core.ShowName(n))
	}
	if e.asked != nil {
		if _, ok := e.asked.Prims.Get(n); ok {
			e.refuse("%s is the host's, which only the program's run calls, and a notation's text is read while compiling (ADR 0251)", core.ShowName(n))
		}
	}
	if q := map[string]string{core.ForallName: "∀", core.ExistsName: "∃"}[n]; q != "" && !PlantQuantifierUnbound {
		e.refuse("`%s … : φ` is a formula: a `where`, an `ensure`, an `invariant` or an `assert` states it, and no program computes it. A loop finds it out, one entry after another", q)
	}
	e.refuse("%s is not bound: it is not a parameter, not a definition, and not a primitive on this target", core.ShowName(n))
	return nil
}

// call is an application's function and its arguments, in that order: at a parameter that is a place, the place.
func (e *ev) call(t App, en *env) (Val, []Val) {
	g, named := t.F.(Glob)
	var f Val
	if named {
		f = e.callee(g.Name)
		if n, ok := e.shorter(g.Name, f, len(t.Args)); ok {
			g.Name = n
			f = e.callee(n)
		}
	} else {
		f = e.eval(t.F, en)
	}
	if p, ok := e.tg.Prims.Get(g.Name); named && ok && p.Kind == "table-set" && len(t.Args) == 3 {
		if f, as, ok := e.component(t, en); ok {
			return f, as
		}
	}
	n, place := e.gaps(f, len(t.Args))
	modes := e.partsModes(f, n, e.modes(g.Name, f))
	as := gapped(n)
	refused := false
	first := 0
	if named && e.ofAPlace(g.Name, t, en) { // the place is read last, and the order of the others is as written
		first = 1
	}
	for j := range t.Args {
		i := (j + first) % len(t.Args)
		a, at := t.Args[i], place(i)
		_, ok := e.tried(func() Val {
			// AN ARGUMENT'S ERROR IS REPORTED AT ITS CALL (ADR 0195): a value of another kind met while an argument is evaluated is
			// that argument's, of the innermost call it is an argument of, `in argument 1 of f: in argument 2 of concat: …`
			if named && !PlantArgumentUnplaced {
				defer func() {
					if x := recover(); x != nil {
						if r, ok := x.(refusal); ok && r.sort && !r.placed {
							r.msg, r.placed = fmt.Sprintf("in argument %d of %s: %s", i+1, core.ShowName(g.Name), r.msg), true
							panic(r)
						}
						panic(x)
					}
				}()
			}
			if modes != nil && modes(at) {
				as[at] = e.lent(a, en)
			} else if l, ok := t.F.(Lam); ok && i < len(l.Params) && strings.HasPrefix(l.Params[i], "#_") {
				as[at] = e.discarding(a, en, true) // a statement: its value is discarded (ADR 0054)
			} else {
				if g, ok := t.F.(Glob); ok && (g.Name == "inf" || g.Name == "sup") { // of a range whose ends are known, and it says which is not
					as[at] = e.eval(a, en)
				} else {
					as[at] = e.argOrSet(a, en)
				}
			}
			return nil
		})
		refused = refused || !ok
	}
	if refused {
		panic(already{})
	}
	as = e.parts(f, as)
	if m, bs, is := e.memberOf(f, as); named && is {
		f, as = m, bs
		g.Name, _ = e.familyCalled(m)
	}
	e.apart(g.Name, as)
	if p, ok := e.tg.Prims.Get(g.Name); ok && named && e.logic == nil {
		e.readApart(g.Name, as)
		e.shared(g.Name, p, as, t.Args)
	}
	if named {
		if n, bs, ok := e.restricted(g.Name, as); ok {
			g.Name, as, f = n, bs, e.callee(n)
		}
		if k, ok := e.p.Variadic[g.Name]; ok && len(as) >= k {
			as = e.gather(as, k)
		}
		e.spreadsTaken(g.Name, as)
		if d, ok := e.p.Borrows[g.Name]; ok {
			if _, own := f.(clo); !own || !e.borrowing(f) {
				return threaded{f, d, g.Name}, as
			}
		}
		if d, ok := e.p.Cells[g.Name]; ok {
			return celled{f, d, g.Name}, as
		}
	} else {
		e.spreadsTaken(g.Name, as)
	}
	return f, as
}

// A STORE IS INTO WHAT ITS PLACE HOLDS THEN (spec/eval.md §3: ⟦b[i] := e⟧ = i, V ← …; σ(ℓ) := store(σ(ℓ), i, V)): ofAPlace says t stores an entry into what a place holds, whose index and value are evaluated before the
// place is read. Read first, the place's contents were the ones before: what the value itself wrote there, `t[0] := { t := array { 5, 6, 7 }; 3 }`, or a message run by the call it is, was written over with what
// had been (storeorder-2027-01-01). PlantStoreReadsFirst.
func (e *ev) ofAPlace(name string, t App, en *env) bool {
	p, ok := e.tg.Prims.Get(name)
	if !ok || PlantStoreReadsFirst || len(t.Args) == 0 || p.Kind != "table-set" && p.Kind != "map-insert" && p.Kind != "map-remove" {
		return false
	}
	_, ok = e.placeAt(t.Args[0], en)
	return ok
}

// PlantStoreReadsFirst reads a store's place before its index and its value, as before (TestAStoreIsIntoWhatItsPlaceHoldsThen).
var PlantStoreReadsFirst bool

// A SPREAD IS A VARIADIC CALL'S LIST (spec/variadic.md §3, ADR 0046): `xs...` passes a table as the list of a variadic call,
// and stands only as the one argument after its fixed ones, which gather takes. One left among a call's arguments was written
// where no list stands: refused, as the old compiler's loader refused it, where the evaluator had read it as xs (`go.text(s...)`
// as `go.text(s)`; reducerdel-2026-12-06 §4b). PlantSpreadAnywhere reads it as xs again.
func (e *ev) spreadsTaken(name string, as []Val) {
	if PlantSpreadAnywhere {
		return
	}
	for _, a := range as {
		if _, ok := a.(word); ok {
			at := "a call"
			if name != "" {
				at = core.ShowName(name) + "'s call"
			}
			e.refuse("in %s: `xs...` passes a table as a variadic call's list, and stands only as that call's argument after its "+
				"fixed ones (spec/variadic.md)", at)
		}
	}
}

// PlantSpreadAnywhere reads a spread outside a variadic call's list as its table (TestAVariadicCallIsTheWordItsArgumentsSpell).
var PlantSpreadAnywhere bool

// component is a store into a component of an element, `t[i][k] := x`: the element with that component x, stored whole.
func (e *ev) component(t App, en *env) (Val, []Val, bool) {
	in, ok := t.Args[0].(App)
	if !ok || len(in.Args) != 1 {
		return nil, nil, false
	}
	if _, ok := in.F.(Var); !ok {
		return nil, nil, false
	}
	b := e.read(e.eval(in.F, en))
	if _, ok := b.(tab); !ok {
		return nil, nil, false
	}
	i, k, x := e.eval(in.Args[0], en), e.eval(t.Args[1], en), e.eval(t.Args[2], en)
	if _, ok := e.placeAt(in.F, en); ok && !PlantStoreReadsFirst {
		b = e.read(e.eval(in.F, en))
	}
	was := e.apply(b, []Val{i})
	// A ROW IS A VALUE (the book's finding 318): an element of a table of tables is a table, which never changes, and may be held elsewhere too; `g[1][2] := 5` wrote into its storage as
	// a buffer's, which W7 refused under -checked, and without it a bound true of the row was given as the reason. Its meaning, g := g[1 ↦ g[1][2 ↦ 5]], is decided for a table of tuples
	// alone (spec/local.md); for a row it waits for a program (tables.md), and is refused saying so. PlantRowStoredInPlace.
	// What is read out of a table is an element, never a buffer. A table is a row; an element held as an unknown is a row or a number, which the evaluator does
	// not tell apart before the function's types are inferred, and neither has a cell to write. A tuple's component is written, and a map element inserted into.
	if !PlantRowStoredInPlace {
		switch was.(type) {
		case tab:
			e.refuse("a store into one cell of a row of a table of tables is not built: a row is a table, a value; store the row, `g[i] := …`")
		case dyn:
			e.refuse("a store into one cell of an element of a table, which is a value: a row of a table of tables, whose store is not built, or a number, " +
				"which has no cells; store the element, `g[i] := …`")
		}
	}
	return e.callee(t.F.(Glob).Name), []Val{b, i, e.storeInto(was, k, x)}, true
}

// PlantRowStoredInPlace stores into a row of a table of tables as into a buffer, as before (TestAStoreIntoARowIsRefusedSayingSo).
var PlantRowStoredInPlace bool

// restricted is a call of a declaration at parts of buffers, b[lo:hi]: its variant over (b, lo, hi) in the part's place (ADR 0132), the
// one at the most parts, of one buffer first where they are of one.
func (e *ev) restricted(name string, as []Val) (string, []Val, bool) {
	sas := e.p.Segments[name]
	if len(sas) == 0 {
		return "", nil, false
	}
	part := func(i int) (b, lo, hi Val, ok bool) {
		if i >= len(as) {
			return
		}
		switch a := as[i].(type) {
		case place:
			if a.of != nil {
				return place{l: a.l, path: a.path}, a.of.lo, a.of.hi, true
			}
		case seg:
			return a.b, a.lo, a.hi, true
		}
		return
	}
	var best *core.SegmentArg
	for k := range sas {
		sa := &sas[k]
		ok := true
		for _, i := range sa.Index {
			_, _, _, is := part(i)
			ok = ok && is
		}
		if !ok {
			continue
		}
		if sa.Same {
			a, _, _, _ := part(sa.Index[0])
			b, _, _, _ := part(sa.Index[1])
			if !same(a, b, 1<<30) {
				continue
			}
		}
		if best == nil || len(sa.Index) > len(best.Index) || len(sa.Index) == len(best.Index) && sa.Same && !best.Same {
			best = sa
		}
	}
	if best == nil {
		return "", nil, false
	}
	var out []Val
	for i, a := range as {
		at := -1
		for k, j := range best.Index {
			if i == j {
				at = k
			}
		}
		b, lo, hi, _ := part(i)
		switch {
		case at < 0:
			out = append(out, a)
		case best.Same && at > 0:
			out = append(out, lo, hi)
		default:
			out = append(out, b, lo, hi)
		}
	}
	return best.Variant, out, true
}

// callee is what a called name is, a primitive left to its call.
func (e *ev) callee(n string) Val {
	e.prog.unrefused(n)
	if _, ok := e.tg.Prims.Get(n); ok {
		return glob{n}
	}
	return e.global(n)
}

// shorter is the host's function a call of n arguments is, where f takes more and its last may be left out (ADR 0280): the call's length says which it is.
func (e *ev) shorter(name string, f Val, n int) (string, bool) {
	takes := 0
	switch f := f.(type) {
	case glob:
		p, _ := e.tg.Prims.Get(f.name)
		takes = len(p.Args)
	case clo: // one that fails, whose declaration is a definition over its raw call
		takes = len(f.lam.Params)
	}
	if n >= takes || PlantArgumentsAllAsked {
		return "", false
	}
	s := core.ShorterName(name, n)
	if _, ok := e.tg.Prims.Get(s); ok {
		return s, true
	}
	_, ok := e.p.Defs[s]
	return s, ok
}

// PlantArgumentsAllAsked asks every argument of a call, as before (TestACallLeavesOutItsLastArguments).
var PlantArgumentsAllAsked bool

// borrowing says whether a definition's body is a scope of the places it is lent.
func (e *ev) borrowing(f Val) bool {
	c, ok := f.(clo)
	if !ok {
		return false
	}
	_, ok = c.lam.Body.(Borrow)
	return ok
}

// modes says which parameters of a call take a place.
func (e *ev) modes(name string, f Val) func(int) bool {
	var lent map[int]bool
	if c, ok := f.(clo); ok {
		if len(c.into) > 0 {
			return func(i int) bool { return i < len(c.into) && c.into[i] }
		}
		if b, ok := c.lam.Body.(Borrow); ok {
			lent = map[int]bool{}
			for _, x := range b.Xs {
				if v, ok := x.(Var); ok && v.D == 0 {
					lent[v.I] = true
				}
			}
		}
	}
	if name != "" {
		if d, ok := e.p.Borrows[name]; ok {
			b := d
			prev := lent
			return func(i int) bool { return prev[i] || b.At(i) || e.cellAt(name, i) }
		}
		if sig := e.p.Sigs[name]; sig != nil {
			for i, p := range sig.Params {
				if len(p.Type) > 5 && p.Type[:5] == "cell " {
					if lent == nil {
						lent = map[int]bool{}
					}
					lent[i] = true
				}
			}
		}
		if _, ok := e.p.Cells[name]; ok {
			prev := lent
			return func(i int) bool { return prev[i] || e.cellAt(name, i) }
		}
	}
	if lent == nil {
		return nil
	}
	return func(i int) bool { return lent[i] }
}

func (e *ev) cellAt(name string, i int) bool {
	d, ok := e.p.Cells[name]
	return ok && (d.At(i) || keptAt(d, i) != "")
}

// gather is a variadic call's trailing arguments as the list they spell (spec/variadic.md).
func (e *ev) gather(as []Val, k int) []Val {
	out := append([]Val(nil), as[:k]...)
	if len(as) == k+1 {
		if w, ok := as[k].(word); ok {
			return append(out, w.x)
		}
	}
	for _, a := range as[k:] {
		if _, ok := a.(word); ok && !PlantSpreadAnywhere {
			e.refuse("`xs...` is the whole list of a variadic call, so it stands alone after the fixed arguments (spec/variadic.md)")
		}
	}
	return append(out, graph{append([]Val(nil), as[k:]...)})
}

// apply is a function's value at arguments.
func (e *ev) apply(f Val, as []Val) Val {
	if e.steps++; e.steps > 20_000_000 || e.mostSteps > 0 && e.steps > e.mostSteps {
		e.refuse("staging does not end: the step limit")
	}
	// A STRING IS TEXT, NO TABLE (state.md §3, the book's finding 1): its indexing, as its length, is not in the language
	if len(as) == 1 && e.sortOf(f) == "string" && !PlantStringIndexed {
		if k, ok := as[0].(clo); ok && eliminator(k) { // nor a variant: an `Option` it was given for
			e.noVariant(f)
		}
		e.refuse("an index is a table's, and a String is text, the free monoid over Unicode scalars, not a table: its length and its indexing are not in the language: utf8_encode gives its bytes (docs/spec/strings.md)")
	}
	if v, ok := e.ran(f, as); ok {
		return v
	}
	switch f := f.(type) {
	case choice:
		return e.branch(f.c, func() Val { return e.apply(f.a, as) }, func() Val { return e.apply(f.b, as) })
	case clo:
		if e.tg.Orders != nil && e.tg.IsDefinition(f.def) {
			defer e.oneThing()()
		}
		as = e.parts(f, e.withGaps(f, as))
		if m, bs, is := e.memberOf(f, as); is {
			return e.apply(m, bs)
		}
		if len(f.lam.Params) != len(as) {
			e.refuse("a function of %d argument(s) is given %d", e.writtenArity(f), len(as))
		}
		if v, ok := e.step(f, as); ok {
			return v
		}
		e.named(as)
		e.depth++
		if e.depth > 5000 { // said by what is applied again and again, as written
			e.refuse("staging does not end: the depth limit, applying %s", e.nameOf(f))
		}
		believed, promises := e.believed, e.promises
		if f.given && !PlantArgumentBelieved { // a call's own function, whose claims are the call's
			e.believed, e.promises = false, false
			defer func() { e.believed, e.promises = believed, promises }()
		}
		now, nowPromises := e.believed, e.promises
		if f.domT != nil && e.logic == nil && !believed {
			e.owesElements(f.domOf, f.domParam, f.domT, as)
		}
		// ITS DOMAIN IS THE CALL'S, AND A THEOREM OF A BODY PROVEN WHOLE: the proof is of the header, `c ∈ fn(u ∈ S, v ∈ S) (Int)`, and applies c inside S for every c there is. It was owed again at each copy of the body,
		// of what the copy's tables hold: found again of the invariants of integers, and of rows with a condition not at all.
		if believed && !PlantDomainOwedAgain {
			e.believed, e.promises = believed, promises
		}
		if f.dom != nil {
			as = append([]Val(nil), as...)
			for j, ty := range f.dom {
				if ty == "" {
					continue
				}
				as[j] = e.embedded(as[j], ty) // 'some of itself, before it is asked, as at a definition's parameter
				if e.logic == nil {
					as[j] = e.intoSet(as[j], ty, f.domOf, fmt.Sprintf("%s(%d)", f.domParam, j+1))
				}
			}
		}
		if f.says != nil && e.logic == nil {
			e.owesApplied(f, as)
		}
		e.believed, e.promises = now, nowPromises
		given := as
		e.underClause(f)
		left := e.left
		e.leavingAt(f.def, func() { as = heldBy(f.lam, e.header(f, as)) })
		defer e.lends(f, given)()
		loose := e.left > left && !PlantLeftCallBelieved // its `where` is not known to hold, so nothing proven of the definition is
		before := e.before(f, as)
		e.binds(f, as)
		if f.def != "" && f.def != e.entryOf {
			e.defs++
			none := e.perhapsNone
			e.perhapsNone = false
			defer func() { e.perhapsNone = none }()
		}
		if f.def != "" && !e.given_ {
			e.prog.applied[f.def] = true
		}
		var v Val
		closed := false
		if f.def != "" && f.def != e.entryOf {
			promised := !loose && e.logic == nil && e.prog.takesFunction(f.def) && e.prog.whole(f.def)
			whole := promised || !loose && e.logic == nil && (!e.inRun || e.prog.saysOfEach(f.def) || PlantNotationProven) && e.prog.shared(f.def)
			as := as
			if whole && !PlantClaimsTableRun {
				as = e.ownRules(given, as)
			}
			value, isValue := e.ofConstants(f, as)
			as = e.general(f.def, as)
			if isValue {
				v = value
			} else if e.prog.theory && ir.CalledTerm(e.tg, f.def) {
				v = e.termCall(f.def, as)
			} else if k, ok := e.closedCall(f, as, whole, promised); ok {
				v, closed = k, true
			} else {
				memo := e.fromMemo
				if whole && !e.takes() {
					e.believed, e.promises = true, promised
				}
				if whole && e.prog.led != nil && (e.prog.led.stored[f.def] || e.prog.led.memo[f.def]) {
					e.fromMemo = true
				}
				ends := e.copyOf(f.def, as)
				v = e.block(f.def, func() Val { return e.eval(f.lam.Body, &env{as, f.env}) })
				ends()
				e.believed, e.promises, e.fromMemo = now, nowPromises, memo
			}
			e.defs--
		} else {
			v = e.eval(f.lam.Body, &env{as, f.env})
		}
		e.depth--
		// A RELEVANT VALUE A DEFINITION GIVES is that definition's result, as a message names it: the outermost, the call the
		// discarding statement wrote, each return naming it again on the way out (the book's finding 313: `the result of
		// result.err_map` where the program wrote os.WriteFile). PlantRelevantInnermost keeps the first.
		if t, ok := v.(tup); ok && f.def != "" && t.rel != nil && (t.rel.from == "" || !PlantRelevantInnermost) {
			t.rel = &relevance{f.def}
			v = t
		}
		if e.logic != nil && f.def != "" && f.def != e.entryOf {
			v = e.promised(f, as, v)
		}
		if f.cod != "" && e.logic == nil && !e.cur.closed {
			v = e.intoSet(v, f.cod, f.domOf, f.domParam+"(…)")
		}
		return e.answers(f, as, before, e.ofVariant(f.def, v), closed, loose)
	case glob:
		if e.prog.logicKind(f.name) == "spec" && len(e.prog.familyAt(f.name)) > 0 {
			m, bs, _ := e.memberOf(f, e.parts(clo{def: f.name}, e.withGaps(f, as)))
			return e.apply(m, bs)
		}
		return e.prim(f.name, as)
	case threaded:
		return e.lendCall(f, as)
	case celled:
		return e.cellCall(f, as)
	case tup:
		if len(as) == 1 {
			// A `case` TAKES APART ONE VARIANT (ADR 0196): its eliminator's arity is the variant's tag and slots, so a value of
			// another shape is of another set, whatever the arms say. The evaluator said only the arities (stepfive §(d)(i)).
			if k, ok := as[0].(clo); ok && eliminator(k) && len(k.lam.Params) != len(f.vs) && !PlantCaseShapeUnsaid {
				e.refuse("a `case` takes apart a value of one variant, and this one is given %s, of another variant's shape: two "+
					"variants are two sets, whatever their shapes (ADR 0196)", e.kindSaid(f))
			}
			// A VARIANT HAS NO COMPONENTS A PROGRAM MAY ASK FOR: its tag and its slots are how it is held (ADR 0042), and `'some(n)[0]`
			// answered the tag. PlantVariantProjected.
			at := e.read(as[0])
			_, isNum := intOf(at)
			_, isDyn := at.(dyn)
			if e.variantTuple(f) && (isNum || isDyn) && !PlantVariantProjected {
				e.refuse("%s is taken apart by `case`, and is no function: which payload it has is its tag's to say", e.armSaid(f))
			}
			// A PRODUCT'S COMPONENT is asked for by a number written out: each is of a set of its own, so an index known only at run time
			// would have no set (data.md §3.2)
			if isDyn && !PlantVariantProjected {
				e.refuse("a tuple's component is asked for by a number written out, p[0], and %s is known only when the program runs: "+
					"where every component is of one set, a table, array { … }, is read so (data.md §3.2)", e.showVal(as[0]))
			}
			if l, ok := as[0].(lit); ok && l.t.Kind == core.KInt { // a component by its place
				if l.t.Int < 0 || l.t.Int >= int64(len(f.vs)) {
					e.refuse("%s has %d components, and none numbered %d: they are from 0", e.tupleSaid(f), len(f.vs), l.t.Int)
				}
				return f.vs[l.t.Int]
			}
			// A PRODUCT IS TAKEN APART BY A PATTERN OF ITS ARITY: (x₁, …, xₙ) is λk. k x₁ … xₙ, and `(a, b) = p` applies p to
			// λ(a, b), so a pattern of m names over n components is the eliminator at the wrong arity. Said as the pattern it is
			// (reducerdel-2026-12-06 §4b: `(n, e) = fmt.Sscan(s, out Int)`, three values, was "a function of 2 argument(s) is
			// given 3"). PlantPatternArityUnsaid says it as the function's arity again.
			if k, ok := as[0].(clo); ok && len(k.lam.Params) != len(f.vs) && !PlantPatternArityUnsaid {
				e.refuse("a pattern of %d name(s) takes apart a value of %d components: a product is its components, each "+
					"named once (products.md)", len(k.lam.Params), len(f.vs))
			}
			return e.apply(as[0], f.vs)
		}
	case absent:
		return absent{}
	case term:
		if len(as) == 1 {
			return term{&ir.Expr{K: ir.EAt, L: f.x, R: e.termOf(as[0])}}
		}
	case rule, graph, tab, seg, shifted, mapv, mapLit, dyn:
		if len(as) == 1 {
			// a `case` on what is no variant: a host's value, a table (emit/check.go's caseOnNoVariant, ADR 0040, 0146)
			if k, ok := as[0].(clo); ok && eliminator(k) && !PlantCaseShapeUnsaid {
				e.noVariant(f)
			}
			return e.index(f, as[0])
		}
	case lit:
		// a rule that is a constant, k ↦ c
		if len(as) == 1 {
			return f
		}
	}
	if s, ok := f.(set); ok && e.logic != nil && s.ty == "int" && len(as) == 2 {
		return tup{vs: as}
	}
	// AN UNKNOWN APPLIED IS A NEUTRAL TERM (NbE, ADR 0212): in a normal form a parameter used as a function is reflected at its
	// arrow, and its application is residual, read back as `plus(1, 2)`
	if d, ok := f.(dyn); ok && e.prog.normal && e.logic == nil {
		return e.one(ir.Stmt{Op: ir.OCall, Name: ir.ApplyName, Args: append([]ir.V{e.name(d.v)}, e.atoms(as)...)})
	}
	if t, ok := f.(tup); ok && e.variantTuple(t) {
		e.refuse("%s is taken apart by `case`, and is no function: which payload it has is its tag's to say", e.armSaid(t))
	}
	e.refuse("%s is applied to %d argument(s)", e.kindSaid(f), len(as))
	return nil
}

// PlantFieldUnsaid says only `.x of a value` of a dot on no record.
var PlantFieldUnsaid bool

// shownParams are a λ's parameters as its source writes them, `_` for one the reader named.
func shownParams(ps []string) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		if out[i] = core.ShowName(p); strings.HasPrefix(p, "#") {
			out[i] = "_"
		}
	}
	return out
}

// PlantQuantifierUnbound says of a quantifier in a program that its name is not bound, as before (TestAQuantifierIsNoCondition).
var PlantQuantifierUnbound bool

// PlantPatternShapeUnsaid says only that a value is applied to a function, as before (TestARefusalIsInTheProgramsWords).
var PlantPatternShapeUnsaid bool

// index is a table's or a map's value at i.
func (e *ev) index(t, i Val) Val {
	switch i.(type) {
	case clo, glob:
		// A PATTERN OF SEVERAL NAMES IS A PRODUCT'S ELIMINATOR, `(x, y) = t` its application: over one value it takes nothing apart
		if c, ok := i.(clo); ok && len(c.lam.Params) > 1 && !PlantPatternShapeUnsaid {
			e.refuse("a pattern of %d names takes apart a product, and %s is %s, one value: `(%s) = …` needs a value of %d components (products.md)",
				len(c.lam.Params), e.nameOf(t), e.setShownOf(t), strings.Join(shownParams(c.lam.Params), ", "), len(c.lam.Params))
		}
		e.refuse("%s is applied to a function", e.kindSaid(t))
	}
	if k := e.sortOf(t); (k == "int" || k == "num" || k == "bool") && e.logic == nil && !PlantTwoKindsTogether {
		e.refuse("%s is read as a table, and it is %s", e.nameOf(t), e.setOfVal(t))
	}
	if _, none := t.(absent); none { // an entry of no value is none
		return t
	}
	e.within_(t, i)
	switch t := t.(type) {
	case eitherOf:
		return e.logicAt(t, i)
	case rule:
		if _, known := i.(lit); !known && e.logic == nil && e.controls(t.f) && !PlantRuleReadAsRule {
			if g, one, ok := e.ruleGraph(t); ok {
				if one != nil {
					return one
				}
				return e.index(g, i)
			}
		}
		if l, known := i.(lit); known && l.t.Kind == core.KInt {
			return e.ruleElement(t, l)
		}
		return e.ruleAt(t, i)
	case shifted:
		return e.index(t.b, e.prim("+", []Val{t.lo, i}))
	case seg:
		return e.index(t.b, e.prim("+", []Val{t.lo, i}))
	case graph:
		if l, ok := i.(lit); ok && l.t.Kind == core.KInt && l.t.Int >= 0 && l.t.Int < int64(len(t.vs)) {
			return t.vs[l.t.Int]
		}
		if e.logic != nil {
			return e.logicAt(t, i)
		}
		if len(t.vs) == 0 && !PlantNothingIsANumber { // an element of ∅: that i is an index was owed above and no run has one, so whatever is done with it is as what follows a crash is (ADR 0090)
			return absent{}
		}
		if e.nested(t) {
			// a table of tables, the n-way choice on its index (tables.md)
			k := i
			var pick func(j int) Val
			pick = func(j int) Val {
				if j == len(t.vs)-1 {
					return t.vs[j]
				}
				return e.branch(e.prim("=", []Val{k, integer(int64(j))}), func() Val { return t.vs[j] }, func() Val { return pick(j + 1) })
			}
			return pick(0)
		}
		return e.at(e.table(t), i)
	case tab:
		if e.logic != nil {
			return e.logicAt(t, i)
		}
		return e.at(t, i)
	case dyn:
		if e.logic != nil {
			return e.logicAt(t, i)
		}
		return e.one(ir.Stmt{Op: ir.OIndex, Args: []ir.V{e.atom(t), e.atom(i)}})
	case mapv:
		if t.shape == nil {
			return e.global(core.NoneName())
		}
		if !PlantMapReadStale {
			e.stands(t.v) // P3, of a map as of a table
		}
		e.keyKind(i)
		n := len(atoms(t.shape))
		res := e.b.FreshN(1 + n)
		e.emit(ir.Stmt{Op: ir.ORead, Args: []ir.V{e.atom(t.v), e.atom(i)}, Res: res})
		// A MAP'S READ IS AN OPTION (maps.md, ADR 0196): its tag an element of Option's set, as an unknown Option's is. Of no set,
		// a `case` of a program's own 'x and 'y took it apart, and get(m, 1) of {1: 3} printed 7, the 'some read as 'y
		// (TestAVariantsTagIsNoOthers). PlantMapReadTagless.
		if !PlantMapReadTagless {
			e.sorts[res[0]] = "int"
			e.tagsOf[res[0]] = e.prog.tagSets()[core.SomeTag()]
		}
		vs := make([]Val, n)
		for k := range vs {
			vs[k] = dyn{res[1+k]}
		}
		return tup{vs: []Val{dyn{res[0]}, with(t.shape, e.ofLeaves(t.shape, vs))}}
	case mapLit:
		if k, ok := i.(lit); ok {
			known := true
			for _, r := range t.rows {
				rk, ok := r[0].(lit)
				if !ok {
					known = false
					break
				}
				if rk.t.Equal(k.t) {
					return e.apply(e.global(core.SomeName()), []Val{r[1]})
				}
			}
			if known {
				if !ir.PlantInnerKindsUnasked && len(t.rows) > 0 {
					if x, y := e.sortOf(t.rows[0][0]), e.sortOf(k); x != y && x != "" && y != "" {
						e.refuse("a key is %s, and every key of this map is in %s", e.setOfVal(k), e.setOfVal(t.rows[0][0]))
					}
				}
				return e.global(core.NoneName())
			}
		}
		// A LITERAL MAP OF PRODUCTS (mapvalue-2026-11-18): its values' shape is the map's, so it is made as a map buffer of that
		// shape, row by row, a value's components each a cell of its slot. Lifted whole, a row's (2, 3) was a tuple where one
		// value is wanted, and `map { 1 : (2, 3) }` read at a run-time key was refused (TestAScalarCellIsTheHostsCell).
		// PlantMapLitFlat.
		var vs []Val
		for _, r := range t.rows {
			vs = append(vs, r[1])
		}
		if shape := e.joinShape(vs); len(atoms(shape)) > 1 && !PlantMapLitFlat {
			var m Val = mapv{shape, e.one(ir.Stmt{Op: ir.ONewMap, Args: []ir.V{e.atom(integer(int64(len(t.rows))))}}), true, nil}
			for _, r := range t.rows {
				m = e.insert(m, r[0], r[1])
			}
			return e.index(m, i)
		}
		return e.index(mapv{dyn{-1}, e.lit1(t), false, nil}, i)
	}
	e.refuse("%s is indexed", e.kindSaid(t))
	return nil
}

func (e *ev) lit1(m mapLit) Val { return dyn{e.atom(m)} }

// nested says whether a literal's elements are tables.
func (e *ev) nested(g graph) bool {
	for _, v := range g.vs {
		switch v.(type) {
		case graph, rule:
			return true
		}
	}
	return false
}

// numeral is an integer past the word as the reader writes one, Horner's over 10¹⁵ (ADR 0156).
func (e *ev) numeral(n *big.Int) ir.V {
	var w func(t *core.Term) ir.V
	w = func(t *core.Term) ir.V {
		if t.Kind != core.KApp {
			return e.one(ir.Stmt{Op: ir.OConst, Lit: t}).v
		}
		a, b := w(t.Kids[1]), w(t.Kids[2])
		o, m, v, ok := e.b.Integer(t.Kids[0].Name, 2)
		if !ok && e.prog.normal {
			return e.one(ir.Stmt{Op: ir.OConst, Lit: t}).v // a normal form chooses no representation (ADR 0212)
		}
		if !ok {
			e.refuse("an integer past the word has no form on this target")
		}
		return e.one(ir.Stmt{Op: o, Mode: m, Args: []ir.V{a, b}, Via: v}).v
	}
	return w(core.Numeral(n, e.tg.Word))
}

func intOf(v Val) (*big.Int, bool) {
	if n, ok := v.(num); ok {
		return n.n, true
	}
	l, ok := v.(lit)
	if !ok {
		return nil, false
	}
	switch l.t.Kind {
	case core.KInt:
		return big.NewInt(l.t.Int), true
	}
	return nil, false
}

// madeLen is a table's length where it was made of a constant one.
func (e *ev) madeLen(t tab) Val {
	if d, ok := t.cols[0].(dyn); ok {
		if n, ok := e.lens[d.v]; ok {
			return n
		}
	}
	return nil
}

// A TABLE OF HOST VALUES IS ONE HOST VALUE (ADR 0190 item 4, emit's oneHostValue): a table whose every element a host gave of one
// type T is the host's []T, so it enters the host's empty interface as a table the host gave does (boxed). elems follows T
// through what makes a table of one: a new table, each store of a host's T, an array of them, a freeze, a version. sort-rand's
// table of str.Clone's strings, sorted by sort.Strings and printed, was refused at fmt.Println (the evaluator by default).
func (e *ev) elems(s *ir.Stmt) {
	if len(s.Res) != 1 {
		return
	}
	if e.elemOf == nil {
		e.elemOf = map[ir.V]string{}
	}
	r := s.Res[0]
	switch s.Op {
	case ir.ONew:
		e.elemOf[r] = ""
	case ir.OSet:
		was, ok := e.elemOf[s.Args[0]]
		if x := e.hostTy[s.Args[2]]; ok && x != "" && (was == "" || was == x) {
			e.elemOf[r] = x
		}
	case ir.OArray:
		t := ""
		for i, a := range s.Args {
			x := e.hostTy[a]
			if x == "" || i > 0 && x != t {
				return
			}
			t = x
		}
		if t != "" {
			e.elemOf[r] = t
		}
	case ir.OFreeze, ir.OThe:
		if len(s.Args) == 1 && (s.Op == ir.OFreeze || s.Type == "") {
			if t := e.elemOf[s.Args[0]]; t != "" {
				e.elemOf[r] = t
			}
		}
	}
}

// sizesOut notes how long the tables are that a loop or a test gives: what a loop was given and only stored into is as long as it was, |store(t, i, v)| = |t|, and where every arm's table is as long, so is the one that comes out.
func (e *ev) sizesOut(s *ir.Stmt) {
	if PlantLoopForgetsLength || !slices.ContainsFunc(e.givenOut(s), func(v ir.V) bool { return e.lens[v] != nil }) {
		return
	}
	if s.Op == ir.OLoop {
		for i, k := range ir.KeptStates(s) {
			if k >= 0 && e.lens[s.Args[k]] != nil {
				e.lens[s.Res[i]] = e.lens[s.Args[k]]
			}
		}
		return
	}
	for i, r := range s.Res {
		var n Val
		for _, a := range s.Sub {
			if a.T != ir.TYield {
				continue
			}
			m := e.lens[a.Args[i]]
			if m == nil || n != nil && !sameInt(n, m) {
				n = nil
				break
			}
			n = m
		}
		if n != nil {
			e.lens[r] = n
		}
	}
}

// givenOut are the values that a loop is given, or that a test's arms give.
func (e *ev) givenOut(s *ir.Stmt) []ir.V {
	if s.Op == ir.OLoop {
		return s.Args
	}
	var vs []ir.V
	for _, a := range s.Sub {
		if a.T == ir.TYield {
			vs = append(vs, a.Args...)
		}
	}
	return vs
}

// sameInt is whether two constants are one.
func sameInt(a, b Val) bool {
	x, ok := intOf(a)
	y, ok2 := intOf(b)
	return ok && ok2 && x.Cmp(y) == 0
}

// PlantLoopForgetsLength does not know how long a table is once a loop or a test has given it, as before (TestAStoredTableIsAsLong).
var PlantLoopForgetsLength bool

// sizes notes how long what a statement makes is, where that is a constant.
func (e *ev) sizes(s *ir.Stmt) {
	if s.Op == ir.OLoop || s.Op == ir.OIf {
		e.sizesOut(s)
		return
	}
	if len(s.Res) != 1 {
		return
	}
	set := func(v Val) {
		if e.lens == nil {
			e.lens = map[ir.V]Val{}
		}
		e.lens[s.Res[0]] = v
	}
	switch s.Op {
	case ir.OConst:
		if s.Lit.Kind == core.KInt {
			if e.consts == nil {
				e.consts = map[ir.V]Val{}
			}
			e.consts[s.Res[0]] = lit{s.Lit}
		}
	case ir.OArray:
		set(integer(int64(len(s.Args))))
	case ir.OGlobal:
		if xs, ok := ir.GlobalInts(s); ok {
			set(integer(int64(len(xs))))
		}
	case ir.OTabulate, ir.ONew:
		if n, ok := e.consts[s.Args[0]]; ok {
			set(n)
		}
	case ir.OSet, ir.OFreeze:
		if n, ok := e.lens[s.Args[0]]; ok {
			set(n)
		}
	}
}

// eliminator is whether a function is a `case`'s, its first parameter the tag (core's #t).
func eliminator(k clo) bool {
	return len(k.lam.Params) >= 2 && strings.HasPrefix(k.lam.Params[0], "#t")
}

// PlantCaseShapeUnsaid applies a `case`'s eliminator to whatever it is given, the arities said alone
// (TestACallbacksOptionIsItsHostsPoint's evaluator witness, eval/kinds_test.go).
var PlantCaseShapeUnsaid bool

// PlantClaimWriteTaken lets a claim's condition write a place it did not make, as before (TestAnAssertionIsNeverRun).
var PlantClaimWriteTaken bool

// PlantMapReadTagless leaves a map read's tag of no variant's set (TestAVariantsTagIsNoOthers).
var PlantMapReadTagless bool

// PlantMapLitFlat lifts a literal map's rows whole, a product among them one value (TestAScalarCellIsTheHostsCell).
var PlantMapLitFlat bool

// segOwes owes a segment its ends (ADR 0074): b[lo:hi] is b restricted to [lo, hi), so 0 <= lo <= hi <= len(b), said by the
// segment where it is made. Owed nowhere, t[3:5] of a table of four was refused only at a read inside the callee, as t[4]
// (TestASegmentIsLentToADefinition). PlantSegmentUnowed.
func (e *ev) segOwes(b, lo, hi Val) {
	if e.logic != nil || e.cur.closed || PlantSegmentUnowed {
		return
	}
	p, args, _ := e.formula(func() Val {
		n := e.length(e.read(b))
		return prop{ir.All(
			e.propOf(e.logicPrim("<=", []Val{integer(0), lo})),
			e.propOf(e.logicPrim("<=", []Val{lo, hi})),
			e.propOf(e.logicPrim("<=", []Val{hi, n})))}
	})
	if p == nil {
		return
	}
	label := fmt.Sprintf("%s[%s:%s] is a segment, a part of its table", e.tableName(b), e.showVal(lo), e.showVal(hi))
	if p.K == ir.PFalse {
		e.noEntry(b, p, "a segment", label+", and its ends are outside it")
		return
	}
	esc := strings.ReplaceAll(label, "%", "%%")
	w := e.what(p, args)
	var parts []string
	if p.K == ir.PAnd {
		for _, q := range p.Subs {
			parts = append(parts, part(e.what(q, args)))
		}
	}
	e.requireParts(p, args, "a segment", w, label+", and "+w+" does not follow", label+", and "+w+" is false here", parts,
		esc+", and %s does not follow", esc+", and %s is false here")
}

// keysApart owes that a map written out is a function: its keys are not twice the same (docs/spec/maps.md §3.1). `map { j : 2, k : 5 }` at j = k had two entries by its `len` and one in the host's map, and its value at k was the first row's on Go
// and the last one's on the browser.
func (e *ev) keysApart(rows [][2]Val) {
	if PlantKeysTwice {
		return
	}
	for j := range rows {
		for i := range j {
			a, b := rows[i][0], rows[j][0]
			label := fmt.Sprintf("a map written out has each key once, and %s and %s are two of its keys", e.showVal(a), e.showVal(b))
			ka, isA := a.(lit)
			kb, isB := b.(lit)
			if isA && isB {
				if ka.t.Equal(kb.t) {
					e.refuse("a map written out has each key once, and %s is there twice (docs/spec/maps.md §3.1)", e.showVal(a))
				}
				continue
			}
			if e.logic != nil || e.cur.closed {
				continue
			}
			p, args, _ := e.formula(func() Val { return prop{ir.Neg(e.propOf(e.logicPrim("==", []Val{a, b})))} })
			if p == nil {
				e.refuse("%s, and that they differ is not said", label)
			}
			if p.K == ir.PFalse {
				e.refuse("%s, and they are the same", label)
			}
			esc := strings.ReplaceAll(label, "%", "%%")
			w := e.what(p, args)
			e.requireParts(p, args, "a map's keys", w, label+", and "+w+" does not follow", label+", and "+w+" is false here", nil,
				esc+", and %s does not follow", esc+", and %s is false here")
		}
	}
}

// PlantKeysTwice owes a map written out nothing of its keys (TestAMapWrittenOutHasEachKeyOnce).
var PlantKeysTwice bool

// PlantSegmentUnowed owes a segment nothing of its ends (TestASegmentIsLentToADefinition).
var PlantSegmentUnowed bool

// handing is a buffer a host's call is given and may keep: its storage, the call, and the parameter's name in its declaration.
type handing struct {
	v     ir.V
	call  string
	param string
	keeps bool // it may keep it; else it gives it back, and does not say it left it as it was
}

// storage is the storage a buffer's version is, its columns. A rule, a graph or a segment has none of the program's: a host
// given one is given its extension, made for the call (ADR 0176, `lift`), and a host that reads a segment where it is is given
// the table itself with the segment's ends (its `#seg` variant, ADR 0132), whose storage is the table's.
func storage(v Val) []ir.V {
	switch w := v.(type) {
	case tab:
		if !w.live {
			return nil
		}
		var vs []ir.V
		for _, c := range w.cols {
			if d, ok := c.(dyn); ok {
				vs = append(vs, d.v)
			}
		}
		return vs
	case mapv:
		if d, ok := w.v.(dyn); ok && w.live && !emit.PlantMapNotHandedOn {
			return []ir.V{d.v}
		}
	}
	return nil
}

// handOn marks what the call just made was given and may keep (ADR 0191): read after the call's own reads of its arguments
// (its answer's name, its `ensure`), a later use of each is refused.
func (e *ev) handOn() {
	if len(e.handing) == 0 {
		return
	}
	if e.handed == nil {
		e.handed = map[ir.V]handing{}
	}
	for _, h := range e.handing {
		e.handed[h.v] = h
		if !PlantHandedStillStands { // written over, for all the program knows, so no other name of the version reads it (P3): the mark above is the place's alone
			e.writes(dyn{h.v}, "the call of "+core.ShowName(strings.SplitN(h.call, "#", 2)[0]))
		}
	}
	e.handing = nil
}

// PlantMapReadStale reads a map by a second name after a store or a call that wrote it, as before (TestASecondNameOfWhatACallTook).
var PlantMapReadStale bool

// PlantHandedStillStands lets a second name of a buffer read it after a call that may write it, as before (TestASecondNameOfWhatACallTook).
var PlantHandedStillStands bool

// PlantHandedOnUsed lets a buffer handed on be read and written after, as before (TestAKeptTableIsHandedOn).
var PlantHandedOnUsed bool

// at is the i-th name, or "" past them.
func at(ns []string, i int) string {
	if i < len(ns) {
		return ns[i]
	}
	return ""
}

// bufName is a buffer by its binder, as the program wrote it.
func (e *ev) bufName(l int) string {
	if n := e.placeName[l]; n != "" {
		return n
	}
	return "`…`"
}

// binders writes each statement's source binder onto it (ADR 0212), before the passes renumber the values.
func (e *ev) binders(r *ir.Region) {
	if r == nil || len(e.binder) == 0 {
		return
	}
	if len(r.Params) > 0 {
		r.Binders = make([]string, len(r.Params))
		for i, p := range r.Params {
			r.Binders[i] = e.binder[p]
		}
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if len(s.Res) > 0 {
			if n, ok := e.binder[s.Res[0]]; ok {
				s.Binder = n
			}
		}
		for _, sub := range s.Sub {
			e.binders(sub)
		}
	}
	e.binders(r.Then)
	e.binders(r.Else)
}

// A DISCARDED CHOICE IS ITS ARMS' EFFECTS (the book's 5.9): a statement's value is thrown away, so `if c { shout(1) }; 7`, whose
// arms give a number and the unit (no set holds both, 1 = {()}), is each arm done for its effect and the two joined at (). A
// relevant value an arm gives is still owed (ADR 0043) where the program did not ignore it. Anything else is evaluated as it is.
// PlantDiscardedChoiceJoined joins the arms' values again, refused at the join.
func (e *ev) discarding(x Exp, en *env, relevance bool) Val {
	i, ok := x.(If)
	if !ok || e.logic != nil || PlantDiscardedChoiceJoined {
		return e.eval(x, en)
	}
	arm := func(a Exp) func() Val {
		return func() Val {
			v := e.discarding(a, en, relevance)
			if relevance && e.owed(v) {
				e.refuse("a value is a value of a relevant type (spec/errors.md §7), and it is discarded: use it, or discard it with ignore(…)")
			}
			return unit()
		}
	}
	if v, ok := e.cases(i, en, arm(i.A), arm(i.B)); ok {
		return v
	}
	return e.chosen(i, e.eval(i.C, en), arm(i.A), arm(i.B))
}

// PlantChoiceAppliedWhole and PlantDiscardedChoiceJoined undo the two commuting conversions of a choice
// (TestAChoiceMovesWhereItIsNeeded).
var PlantChoiceAppliedWhole, PlantDiscardedChoiceJoined bool

// PlantPatternArityUnsaid says a pattern's arity as a function's (TestACellParameterTakesACell).
var PlantPatternArityUnsaid bool

// PlantRelevantInnermost names a discarded relevant value by the innermost definition that gave it.
var PlantRelevantInnermost bool

// nameBound names a value by the binder it is bound to, where nothing named it: the value, and what it is here, which differs
// where a φ under its known condition is its arm's (L5): `src` bound to a payload a case read in the arm that made it is that
// arm's value, read by `len(src)` (the book's chapter 22, where it said `len(…)`). PlantBoundNameOfPhiOnly names the φ alone.
func (e *ev) nameBound(v ir.V, x string) {
	if e.names[v] == nil {
		e.names[v] = core.Name(x)
	}
	if h := e.name(v); h != v && e.names[h] == nil && !PlantBoundNameOfPhiOnly {
		e.names[h] = core.Name(x)
	}
}

// PlantSegmentUnnamed says a part of a table by what it is, `a segment[5]` (TestAChoiceOfSegmentsIsASegmentOfTheChoice).
var PlantSegmentUnnamed bool

// isZero says a value is the number 0, known while compiling.
func isZero(v Val) bool {
	l, ok := v.(lit)
	return ok && l.t.Kind == core.KInt && l.t.Int == 0
}

// PlantBoundNameOfPhiOnly names a bound value only as the φ it was, as before (TestACaseOverAChoiceIsDecidedInItsArms).
var PlantBoundNameOfPhiOnly bool

// PlantTailBindsUnread runs a loop's tail's application with no check of its binders, as before (TestAFailureDroppedBeforeAJump).
var PlantTailBindsUnread bool

// binds is what a λ owes of the values its binders take, and their names: a relevant value used on every path (errors.md §7), each value
// named by the name it is first bound to. One function for an application and for a loop's tail, which had neither: a failure dropped
// before a jump compiled (specj-2026-12-12). PlantTailBindsUnread leaves a tail's as it was.
func (e *ev) binds(f clo, as []Val) {
	for i, a := range as {
		if e.logic == nil {
			e.bound(f.lam.Params[i], a, f.lam.Body, i, e.payloadOf(f.lam, as, i))
		}
	}
	for i, a := range as {
		if strings.HasPrefix(f.lam.Params[i], "#") {
			continue
		}
		switch w := a.(type) {
		case dyn:
			e.nameBound(w.v, f.lam.Params[i])
			// the name a value is first bound to, a block's or a definition's parameter's, kept for reading the residual
			// back (ADR 0212)
			if _, had := e.binder[e.name(w.v)]; !had {
				if e.binder == nil {
					e.binder = map[ir.V]string{}
				}
				e.binder[e.name(w.v)] = f.lam.Params[i]
			}
		case seg: // a part of a table by its binder's name, its length with it where the part begins the table
			if w.name == "" && !PlantSegmentUnnamed {
				w.name = f.lam.Params[i]
				as[i] = w
				if d, ok := w.hi.(dyn); ok && isZero(w.lo) && e.names[d.v] == nil && e.shown(d.v).Name == "…" {
					e.names[d.v] = core.App(core.Name("len"), core.Name(w.name))
				}
			}
		case tab: // a table by its binder's name, `len(p)`
			if len(w.cols) == 1 {
				if d, ok := w.cols[0].(dyn); ok && d.v >= 0 {
					e.nameBound(d.v, f.lam.Params[i])
				}
			}
		}
	}
}

// functionStatement refuses A STATEMENT WHOSE VALUE IS A FUNCTION (ADR 0116): a statement is a binding whose name is discarded, and a function does
// nothing until it is applied, so discarding one is dead code no program means (`io.print_line` on a line of its own).
// The evaluator dropped it. PlantFunctionStatementDropped drops it again.
func (e *ev) functionStatement(t App, as []Val) {
	if l, ok := t.F.(Lam); ok && !PlantFunctionStatementDropped {
		for i, p := range l.Params {
			if i < len(as) && strings.HasPrefix(p, "#_") {
				var name string
				switch g := as[i].(type) {
				case glob:
					name = core.ShowName(g.name)
				case clo:
					name = "a λ"
					if g.def != "" {
						name = core.ShowName(g.def)
					}
				default:
					continue
				}
				e.refuse("a statement's value is a function, %s, which does nothing until it is applied: call it, `f(…)`, or "+
					"discard it on purpose with ignore(…) (ADR 0116)", name)
			}
		}
	}
}

// noVariant refuses a value that is taken apart as one.
func (e *ev) noVariant(f Val) {
	if e.hostSetOfVal(f) == "String" {
		e.refuse("a `case` reads a variant's tag and its payload, and %s is a text, which is no variant: a text names a constructor of S in an arm `'c(T)` of a `case S`, with an `else` for one that names none, "+
			"`case w { 'c -> 'c; 'c(U) -> 'c(e); else -> f }` (ADR 0317)", e.showVal(f))
	}
	e.refuse("a `case` reads a variant's tag and its payload, and %s is %s, which is no variant: a value of `Option(T)` "+
		"is 'some(x) or 'none, written as such (ADR 0040, 0146)", e.showVal(f), e.hostSetOfVal(f))
}

// variantTuple is whether a tuple is a variant's value.
func (e *ev) variantTuple(t tup) bool { return len(t.vs) > 0 && e.tagOf(t.vs[0]) != "" }

// PlantVariantProjected answers a variant's tag and slots at an index, as before (TestAVariantHasNoComponents).
var PlantVariantProjected bool

// ruleKey is a rule: its λ, the environment it was made in, what its places held there, and its length.
type ruleKey struct {
	lam  int
	env  *env
	at   *held
	n    int64
	into string
}

type ruleMemo struct {
	g   graph
	one Val
}

// PlantConstantGraphEach computes a constant's table once for each evaluator that reads it, as before; GraphsComputed counts the graphs computed (TestAConstantsTableIsComputedOnce).
var PlantConstantGraphEach bool

var GraphsComputed tally.N

// PlantRuleGraphForgotten computes a static rule's graph at each read, as before.
var PlantRuleGraphForgotten bool
