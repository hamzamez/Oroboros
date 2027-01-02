package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/emit"

	"github.com/hamzamez/oroboros/core"
)

// WHAT AN OPERATION DOES WITH WHAT IT IS GIVEN (ownership-research §2). A value with storage, a table, a text, an integer of any size, is a resource: of its names one owns it, and what may be done with it at a place follows from what each operation does with its operands, which is all an operation has to say. It says it here, once, for every kind of
// value; who owns, where a copy is owed and where a value dies are worked out from it and from nothing else.

// mode is what an operation does with one operand.
type mode uint8

const (
	keeps    mode = iota // it is somewhere no one follows from here on: a host has it, or an address. What is not known of is kept: a leak, and never a use after free
	borrows              // it is read, and nothing of it is kept
	takes                // its storage is a result's, or a joined variable's
	puts                 // it is put in a table, which has it from here on where it owns what is put in it
	renames              // the result is another name of it
	passesOn             // the result is another name of it, and it is used here
)

// operand is what is done with one, and the value that has it then, or −1.
type operand struct {
	mode mode
	to   V
}

// modes are an operation's: each operand's, the results that are made here, and the one lent, read out of an operand that has it still.
type modes struct {
	args   []operand
	made   []V
	lent   V // −1 for none
	lender V
	lends  []lending // what holds an operand, and which
}

// lending is an answer that holds a table it was given.
type lending struct{ to, of V }

// PlantHeldTableLent lends a call the table its answer holds, for as long as the call runs: the table is given back while the host has its address (TestATableIsHeldUntilItsHolderEnds).
var PlantHeldTableLent bool

// modesOf are the modes of statement i of r, what stands around it read where the statement alone does not say (a cell's one read, an address's one use). A loop's and a choice's jumps are no statement's: their operands are taken by what they join (relCtx's walk).
func (c *relCtx) modesOf(r *Region, i int) modes {
	s := &r.Stmts[i]
	m := modes{args: make([]operand, len(s.Args)), lent: -1, lender: -1}
	for j := range m.args {
		m.args[j] = operand{keeps, -1}
	}
	all := func(md mode) {
		for j := range m.args {
			m.args[j].mode = md
		}
	}
	first := func(md mode, to V) { m.args[0] = operand{md, to} }
	isText := func(v V) bool { return isString(c.f.Types[v]) }
	switch s.Op {
	case OIndex: // an element with storage is its table's still
		first(borrows, -1)
		if len(s.Res) == 1 && len(s.Args) == 2 {
			m.lent, m.lender = s.Res[0], s.Args[0]
		}
	case OLen, OStorage:
		first(borrows, -1)
	case OThe:
		first(takes, s.Res[0])
	case OSet:
		if !c.news { // the old compiler's buffer is one storage under many names
			break
		}
		first(takes, s.Res[0])
		if len(s.Args) == 3 {
			m.args[2] = operand{puts, s.Res[0]}
		}
	case OFreeze:
		switch {
		case !c.news:
		case PlantReleaseFrozenBuild:
			first(borrows, -1) // the buffer freed after its freeze, the table read after
		default:
			first(takes, s.Res[0])
		}
	case OCellRef:
		// A STRUCT'S TABLE FIELD IS MOVED INTO ITS CELL AND OUT AT ITS READ (ADR 0136 item 1): the copy is written into the struct and read back as the same storage, so where the cell's one read of that leaf follows in this region, and the cell meets nothing but the host's call and its reads, the read is the copy's one owner, across the call that borrows
		// the cell. Any other use keeps it.
		for j := range s.Args {
			if g, ok := c.fieldRead(r, i, j); ok && !PlantFieldCopyEscapes {
				m.args[j] = operand{takes, g}
			}
		}
	case OCall:
		c.callModes(s, loc{r, i}, &m, all, first, isText)
		if !c.objects && c.messagesOwn() && !PlantMessageLent && c.tg.Prims.At(s.Name).Kind == emit.ProcessKind {
			c.messageModes(r, i, &m)
		}
	}
	// AN OBJECT PUT IN A TABLE IS THE TABLE'S (ztable.go): a store, a literal's entry, an insert keep it, so no variable owns it to write into. PlantStoredStillOwned borrows it.
	if c.objects && PlantStoredStillOwned && (s.Op == OSet || s.Op == OArray || s.Op == OInsert) {
		all(borrows)
	}
	if stringBirth(s) && c.table(s.Res[0]) {
		m.made = append(m.made, s.Res[0])
	}
	// the one table a storage-bearing statement makes
	if (len(s.Store) > 0 || c.collected) && (s.Op == OTabulate || s.Op == OArray || s.Op == ONew && c.news) {
		var made []V
		for _, v := range s.Res {
			if c.table(v) {
				made = append(made, v)
			}
		}
		if len(made) == 1 {
			m.made = append(m.made, made[0])
		}
	}
	return m
}

// callModes are a call's.
func (c *relCtx) callModes(s *Stmt, at loc, m *modes, all func(mode), first func(mode, V), isText func(V) bool) {
	p := c.tg.Prims.At(s.Name)
	if c.objects {
		c.objectModes(s, m, all, first)
		return
	}
	switch {
	case (s.Name == natPrefix+"copy" || s.Name == shareName) && len(s.Res) == 1:
		// A NUMERAL'S COPY reads its operand and makes its result, whether or not its instance is built yet: the one rule's fixed point asks it of a function whose copies are not made (contract.go)
		all(borrows)
		m.made = append(m.made, s.Res[0])
	case storageOp(c.tg, s.Name) == releaseKey:
		all(borrows)
	case identityCoercion(p):
		// A TEXT IS ITS TABLE (containment-research §3 item 1): a coercion of a table followed here is another name of it, as a π is, and the storage is given back once, after the last use of either. Of anything else (a literal, a host's string) it is kept.
		switch {
		case PlantCoercionBorrows && !c.w11:
			all(borrows)
		case len(s.Args) == 1 && len(s.Res) == 1 && c.table(c.rootOf(s.Args[0])) && !PlantStringEscapes:
			first(renames, s.Res[0])
		default:
			// A KEY READ OUT OF ITS MAP IS A BORROW (containment-research §2): the text at a cell's address, str.at(llvm.pointer(t[x])), is the map's
			if t, ok := c.cellRead(s.Args[0]); ok && len(s.Res) == 1 && (!PlantKeyReadUnborrowed || c.w11) {
				first(borrows, -1)
				m.lent, m.lender = s.Res[0], t
			}
		}
	case grows(s.Name) && len(s.Args) == 2 && len(s.Res) == 1 && (!PlantGrowEscapes || c.w11):
		// A MAP'S GROWTH TAKES IT (ADR 0215): its result is the table's successor wherever its storage now lies; the old storage, where it grew, is given back inside the term
		first(takes, s.Res[0])
		m.args[1].mode = borrows
	case strings.HasPrefix(strings.TrimSpace(p.Form), "ptrtoint") && (!PlantAddressBorrows || c.w11):
		// AN ADDRESS OUTLIVES ITS CALL (llvm/str.address, a map's key cell): whatever holds the integer has the storage. But where its one use is a `set` of it into a table's cell, the text is that table's (containment-research §3 item 2).
		if tab, ok := c.cellOf(s.Res[0]); ok && len(s.Args) == 1 && (!PlantKeyNotMoved || c.w11) {
			first(puts, tab)
		}
	case p.Kind == emit.ProcessKind && c.messagesOwn() && !PlantMessageLent:
		// its modes are messageModes'
	case p.Kind == emit.ProcessKind && !PlantMessageLent:
		// WHAT IS SENT, or given to a process that starts, is where no one of this function follows it: in a message, and then in another's hands. Kept, so never given back while it is read; who gives it back when
		// it is done with is owed (processes-2026-12-24)
	case p.Program && !PlantCallArgsEscape:
		// A PROGRAM FUNCTION'S CALL IS THE FRAME RULE (ADR 0101): its arguments are lent it and what it answers is made here; W13 checks the callee returns no argument of its own. A text is
		// made here where the callee makes it on every path (Prim.Made): another may answer a literal, static data, and its text is nobody's
		// The frame rule is of what the callee gives back: what it gives to one that keeps it, a host or a message, is kept (Prim.Holds)
		all(borrows)
		for j, holds := range p.Holds {
			if holds && j < len(m.args) && !(PlantProgramKeepsNothing && !c.w11) {
				m.args[j].mode = keeps
			}
		}
		lent := p.Lends()
		if p.LendArg+lent > len(s.Args) || lent > len(s.Res) || PlantLentToABodyBorrowed && !c.w11 {
			lent = 0
		}
		for k := 0; k < lent; k++ { // WHAT A BODY IS LENT TO WRITE IT ANSWERS FIRST, and the storage is the answer's (ADR 0336), as a host's statement's is below
			a := p.LendArg + k
			m.args[a] = operand{takes, s.Res[k]}
			if d, ok := c.def[c.rootOf(s.Args[a])]; ok && !PlantLentAgainLost && c.loopBetween(d.r, at) {
				m.args[a].mode = passesOn
			}
		}
		for k, v := range s.Res {
			if k >= lent && c.table(v) && (!isText(v) || k < len(p.Made) && p.Made[k] && !PlantAnsweredTextsUnowned) {
				m.made = append(m.made, v)
			}
		}
	default:
		// A HOST'S CALL THAT ANSWERS A TABLE MAY ANSWER WHAT IT WAS GIVEN. One answering a text copies (ascii, utf8_decode, ++), but for an identity coercion, above.
		answers := false
		for _, v := range s.Res {
			answers = answers || c.table(v) && !isText(v) || strings.HasPrefix(c.f.Types[v], "buffer")
		}
		handed := p.HostCall() && p.Kind == "stmt" && len(s.Res) == 1 && p.Value < len(s.Args) && strings.HasPrefix(c.f.Types[s.Res[0]], "buffer") && c.table(s.Args[p.Value]) && !PlantLentBufferLost
		if !answers || handed {
			all(borrows)
			c.held(s, m)
		}
		if handed {
			// A HOST'S STATEMENT RETURNS NOTHING, so the buffer it answers is the one it was lent, B ⊸ B ⊗ 1 (emit/inplace.go): the storage is the answer's. Read as one the host may have made, it was given back by nobody (views-2026-12-26)
			m.args[p.Value] = operand{takes, s.Res[0]}
			// but where it is lent again at each entry of a table, or each round, it is the same buffer each time, of whoever made it outside: another name of it, and given back once after them all
			if d, ok := c.def[c.rootOf(s.Args[p.Value])]; ok && !PlantLentAgainLost && c.loopBetween(d.r, at) {
				m.args[p.Value].mode = passesOn
			}
		}
		// AND ONE THAT DOES NOT SAY IT GIVES A TABLE BACK MAY KEEP IT (ADR 0261 item 1): a host that holds its address reads whatever the storage is given to next. A text
		// is asked too: nothing writes it, so no window reads its row, and its bytes are storage given back at its death like any table's.
		if _, op := leafAt(s); op == "set" || p.Kind == emit.ProcessKind && !PlantMessageLent {
			for j, a := range s.Args {
				if c.tracked(a) {
					m.args[j] = operand{keeps, -1} // the program's state has it after the function is over
				}
			}
		}
		if len(p.Holding) > 0 && len(s.Res) > 0 && !PlantHeldTableLent {
			// WHAT AN ANSWER HOLDS LENDS IT (ADR 0292, ownership-research §4): k ◁ x, so x is used wherever k is, by the call that takes k the last
			for j, a := range s.Args {
				if k, ok := p.Holding[j]; !c.table(a) {
				} else if ok {
					m.args[j] = operand{borrows, -1}
					m.lends = append(m.lends, lending{s.Res[max(k, 0)], a})
				} else if p.HostCall() && !p.Pure && p.Left(j) != emit.LeftBack && !PlantHostKeepsNothing { // and what else it is given it may keep, as any call may
					m.args[j] = operand{keeps, -1}
				}
			}
		} else if p.HostCall() && !p.Pure && !PlantHostKeepsNothing {
			for j, a := range s.Args {
				if c.table(a) && p.Left(j) != emit.LeftBack && !(PlantHostKeepsNoText && isText(a)) { // a lent buffer it keeps, `inout kept`, among them
					m.args[j] = operand{keeps, -1}
				}
			}
		}
	}
}

// A MESSAGE OWNS WHAT IT HOLDS, and a new process what it is begun with (docs/ownership-research.md §6, step 4): what is given to one is moved there, or a share of it is (share.go), and what one is received with is the process's own,
// ended by the rule that ends every text and table. A message left where it was, `#pass`, is read by it (passed, release.go).
func (c *relCtx) messageModes(r *Region, i int, m *modes) {
	s := &r.Stmts[i]
	shares := c.sharesBefore(r, i)
	for j, a := range s.Args {
		if v := c.rootOf(a); !c.sendable(a) {
			continue
		} else if shares[v] > 0 { // given one owner more for this, and lent here
			shares[v]--
			m.args[j] = operand{borrows, -1}
		} else {
			m.args[j] = operand{takes, -1}
		}
	}
	for _, v := range s.Res {
		if c.sendable(v) {
			m.made = append(m.made, v)
		}
	}
}

// sendable says v is of a kind a message owns: a text, a table whose elements have no storage of their own, or a table of texts, which owns its words (sentwords.go).
func (c *relCtx) sendable(v V) bool { return ownedInMessages(c.tg, c.f.Types[v]) }

func ownedInMessages(tg *emit.Target, ty string) bool {
	if isString(ty) {
		return true
	}
	if PlantTablesSentKept || !termRealized(tg, shareTable) || !strings.HasPrefix(ty, "array ") {
		return false
	}
	if numeralTableType(tg, ty) { // its numerals are its own alone (ownnum.go), ended by whoever has it last (dropNumerals)
		return termRealized(tg, aloneAt) && !PlantNumbersSentKept
	}
	e := ElemOf(tg, ty)
	if e == "string" {
		return termRealized(tg, releaseWordsLast) && !PlantTextsSentKept
	}
	return e != "" && ElemOf(tg, e) == ""
}

// PlantNumbersSentKept has a message hold a table of numbers past the word for good (TestAMessageHoldsATableOfNumbersPastTheWord).
var PlantNumbersSentKept bool

// PlantTablesSentKept has a message hold a table for good, as before (TestWhatAMessageHoldsIsGivenBack).
var PlantTablesSentKept bool

// messagesOwn says so of this layer: its storage is given back, and a text may have more owners than one.
func (c *relCtx) messagesOwn() bool { return ownMessages(c.tg) }

func ownMessages(tg *emit.Target) bool {
	return termRealized(tg, releaseText) && Textual(tg) && !PlantMessageKept
}

// PlantMessageKept has a message hold what it holds for good, as before (TestWhatAMessageHoldsIsGivenBack).
var PlantMessageKept bool

// PlantLentToABodyBorrowed gives a table back after the last reading of what it was before a body wrote it (TestABodyLentATableIsCompiledOnce).
var PlantLentToABodyBorrowed bool

// PlantLentAgainLost leaves such a buffer to nobody, never given back (TestATableLentAtEachEntryDiesOnce).
var PlantLentAgainLost bool

// PlantMessageLent takes what is sent for lent, as at first: it was given back at once, and the message read what came after it (TestWhatAMessageHoldsIsGivenBack).
var PlantMessageLent bool

// PlantHostKeepsNothing takes a table a host's call may keep for one it was lent, wherever the call answers no table, as before ADR 0261: the storage is given back while the host has its address
// (TestATableTheHostMayKeepIsNotReleased).
var PlantHostKeepsNothing bool

// PlantHostKeepsNoText is the same of a text alone, whose row was not asked (TestATextTheHostMayKeepIsNotReleased).
var PlantHostKeepsNoText bool

// emptyText says v is the constant "", static data that is nobody's.
func emptyText(d *Stmt) bool {
	return d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KStr && d.Lit.Str == ""
}

// PlantAnsweredTextsUnowned reads a text a call answers as nobody's, as before: every text K(ℕ*)'s render answered was kept (TestARenderedTextIsFreed).
var PlantAnsweredTextsUnowned bool

// PlantMadeAskedLate asks what a function answers of its finished text, as before: a text that grew in place was given back by nobody (TestAGrownTextAnsweredIsGivenBack).
var PlantMadeAskedLate bool

// answersMade says of each of f's results that f makes it on every path: at each answer, a value born in f, or a join of such values. A function's own text is no birth where it may be a literal,
// a parameter or a read, and the caller then owns nothing it is answered (the frame rule's half for texts).
func answersMade(tg *emit.Target, f *Func) []bool {
	if len(f.Results) == 0 {
		return nil
	}
	c := newRelCtx(tg, f)
	made := c.madeHere()
	out := make([]bool, len(f.Results))
	for j := range out {
		out[j] = true
	}
	find, handed := c.classes(), map[V]bool{} // what a call answered that its function does not always make
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range c.unmade(&r.Stmts[i]) {
				handed[find(c.rootOf(v))] = !PlantZeroHandedOnIsMade
			}
		}
	})
	for _, y := range yieldsOf(f.Body) {
		for j, a := range y.Args {
			if j < len(out) {
				out[j] = out[j] && (c.table(c.rootOf(a)) && made(a) && !handed[find(c.rootOf(a))] || c.textNobodys(a))
			}
		}
	}
	return out
}

// textNobodys says a is a text of the program's image, a literal's or the zero's: who is answered one gives it back as any other, by the release that asks (literal.go), so an arm that answers it is no reason that what
// the others make is nobody's. Where arms join it is the join's rule, and a body that ends in its arms joins nothing.
func (c *relCtx) textNobodys(a V) bool {
	if int(a) >= len(c.f.Types) || !isString(c.f.Types[a]) || !termRealized(c.tg, releaseText) || PlantAnsweredLiteralKept {
		return false
	}
	d := c.defOf[a]
	return c.nobodys(a) || d != nil && d.Op == OZero
}

// PlantAnsweredLiteralKept has a text that is a literal in one arm be nobody's in all (TestATextAnsweredInAnArmIsGivenBack).
var PlantAnsweredLiteralKept bool

// holdsOf says of each of f's parameters that f may keep it, or a part of it: that it is where no one of f follows it, a host's or a message's, put in a table, or another name's that is. What f answers is no such
// place: a table answered is none of f's parameters (W13), and what one answered holds of a parameter's is the caller's to ask (filled).
func holdsOf(tg *emit.Target, f *Func) []bool {
	c := newRelCtx(tg, f)
	find := c.classes()
	kept := map[V]bool{}
	for v, us := range c.uses {
		for _, u := range us {
			if u.kind == useEscape {
				kept[find(v)] = true
			}
		}
	}
	for _, ks := range [][]keyMove{c.keysIn, c.strIn} {
		for _, k := range ks {
			kept[find(c.rootOf(k.k))] = true
		}
	}
	var out []bool
	var w *goesTo
	for j, p := range f.Params {
		object := !c.table(p) && tg.Object(f.Types[p]) && !PlantBodyKeepsNoObject
		if object && w == nil {
			w = whereItGoes(tg, f)
		}
		if c.table(p) && kept[find(c.rootOf(p))] || object && w.keptBy(w.sharing(w.shared(), nil, []V{p})) != "" {
			if out == nil {
				out = make([]bool, len(f.Params))
			}
			out[j] = true
		}
	}
	return out
}

// PlantBodyKeepsNoObject says of tables alone what a function of the program keeps, as before: a handle that a body gave to a host which keeps it was given up by who called the body (TestABodyKeepsWhatItsHostDoes).
var PlantBodyKeepsNoObject bool

// PlantProgramKeepsNothing takes a function of the program to keep nothing it is given, as before: a table given by it to a host that keeps it was given back (TestADefinitionKeepsWhatItsHostDoes).
var PlantProgramKeepsNothing bool

// madeHere says whether a value is made in the function on every path: born here, or a join of such values and literals (literal.go).
func (c *relCtx) madeHere() func(v V) bool {
	memo := map[V]int8{} // 1 made, −1 not, 2 being asked: a join's cycle is made where every way into it is (the greatest fixed point)
	some := c.someMade()
	var made func(v V) bool
	made = func(v V) bool {
		v = c.rootOf(v)
		switch memo[v] {
		case 1, 2:
			return true
		case -1:
			return false
		}
		memo[v] = 2
		ok := c.births[v] || some[v]
		for _, e := range c.edges[v] {
			ok = ok && (c.literalInto(v, e) || made(e))
		}
		if ok {
			memo[v] = 1
		} else {
			memo[v] = -1
		}
		return ok
	}
	return made
}

// objectModes are a call's on a host's integers that its operations write into (Go's math/big). An arithmetic form reads its operands and makes its result; a
// destination form, `z.Add(x, y)`, takes z's object into its result and reads the rest, the host's contract letting z be x or y, each read before the write;
// a fit is another name of its operand; an operation that answers no object reads its operands. Anything else may keep what it is given: a host's call.
func (c *relCtx) objectModes(s *Stmt, m *modes, all func(mode), first func(mode, V)) {
	_, arith := bigDest[s.Name]
	_, dest := destSource(s.Name)
	answers := false
	for _, v := range s.Res {
		answers = answers || c.table(v)
	}
	switch {
	case (arith || s.Name == "big-of" || bigBorrows[s.Name]) && len(s.Res) == 1:
		all(borrows)
		m.made = append(m.made, s.Res[0])
	case (dest || s.Name == "big-of!") && len(s.Args) > 0 && len(s.Res) == 1:
		all(borrows)
		first(takes, s.Res[0])
	case (s.Name == "big-fit" || s.Name == "big-fit-signed") && len(s.Args) > 0 && len(s.Res) == 1:
		all(borrows)
		first(renames, s.Res[0])
	case !answers && c.tg.Prims.At(s.Name).Pure:
		all(borrows)
		c.held(s, m)
	}
}

// held keeps what a call may hold in what it answers: `a = slog.Any("k", x)` changes nothing and a has x from there on, so x's storage is given to no one while a may be read (ownership-research §4: r ◁ x, and here r is
// followed no further). A text or a number holds nothing, and `x' ↦ _` says that x is given back whole. PlantAnswerHoldsNothing lends them (TestWhatAPureAnswerHoldsIsKept).
func (c *relCtx) held(s *Stmt, m *modes) {
	p := c.tg.Prims.At(s.Name)
	if !p.HostCall() || PlantAnswerHoldsNothing || !slices.ContainsFunc(s.Res, func(v V) bool { return c.tg.Object(c.f.Types[v]) }) {
		return
	}
	for j, a := range s.Args {
		if c.table(a) && p.Left(j) != emit.LeftBack {
			m.args[j] = operand{keeps, -1}
		}
	}
}

var PlantAnswerHoldsNothing bool

// PlantLentBufferLost reads a buffer a host's statement was lent as one the host may have made, given back by nobody, as before (TestABufferLentToAStatementIsGivenBack).
var PlantLentBufferLost bool
