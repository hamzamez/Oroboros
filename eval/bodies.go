package eval

import (
	"errors"
	"fmt"
	"maps"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/tally"
)

// A DEFINITION'S BODY IS STAGED ONCE (docs/modular-research.md §4, items 2 to 4). A call of a definition was its body, staged at each: 92% of the values of a tool of 2,700 lines were second and later copies. Here the call
// is closed. The body is staged by an evaluator of its own, at values of which it knows what the evaluator knew of the call's and nothing more, which is all that staging reads, so it is the text the call would have had.
//
// WHAT TELLS TWO BODIES APART is what is static in the arguments: a shape, a constructor, a function, a truth value. An integer, a text and a table are values, given at the call.
//
// THE HEADER IS INFERRED, in three passes, since no definition reaches itself: the kinds, call to body and back until nothing is new; the ranges of the answers, callees first; the hull of what the calls give, callers first.
// Then each body is decided and its representations chosen, once, callees first, and is a function of the program.
//
// NO VERDICT IS DECIDED HERE. What a call proved through its body's inside is not proven of a closed one, and a program is then compiled as it was, whose answer is the answer.

// body is a definition staged once at a shape of arguments.
type body struct {
	def, name  string
	e          *ev
	region     *region
	params     []ir.V
	val        Val // what it answers, over outs
	outs       []ir.V
	lent       int    // how many buffers it is lent: its first parameters, whose last versions are its first answers (Prim.Lends)
	at         []int  // of each value of val, in remade's order, which of outs it is
	bad        string // why its calls are not closed
	kinds      []string
	answers    []string
	like       []*body            // the bodies of its text, each at kinds of its own
	relations  []*ir.Prop         // what it answers against what it is given, proven
	sought     bool               // relations were asked for
	ensured    bool               // its header says what it answers against what it is given
	lens, long []string           // how long each table it is given is, and each it answers
	said       []string           // of each parameter, the set its header says
	says       []string           // of each it answers, the set its header says, which it owes itself
	notes      heldNotes          // how many of its operations are held past the word
	pure       int                // 1 where a call of it does nothing but answer, -1 where it does (answers)
	free       bool               // what it is given has no kind, and it has what it asks
	least      []string           // of each parameter, a set a call decided was found to give it
	more       int                // how often
	gives      []int              // what it answers that is its caller's to give up
	takes      []int              // what it is given that it gives up
	under      map[int]emit.Under // where of those, by another of them
	holds      map[int]int        // what it is given that what it answers holds
	sets       []string           // what it answers, decided
	found      []string           // what it answers, of all it is given, before any pass
	shapes     []string           // of each parameter whose kind nothing in it says, that it is a table
	done       string             // what it was completed under
	f          *ir.Func           // as completed
	leg        *ir.Legality
}

func rootBody(def, name string, e *ev, r *region, params []ir.V) *body {
	return &body{def: def, name: name, e: e, region: r, params: params}
}

// related is what a call of the body named so answers against what it is given.
func (c *closing) related(name string) []*ir.Prop {
	if b := c.named()[name]; b != nil {
		return b.relations
	}
	return nil
}

// closing is an entry's bodies, each after those it calls.
type closing struct {
	judged error                      // what a run of one of them found: the compiler at fault, and the compile over
	notes  heldNotes                  // the entry's own
	seek   func(b *body)              // what b answers against what it is given
	again  bool                       // something was found of a body a claim rests on, and the claim is asked once more
	root   *body                      // the entry, as staged
	long   func(name string) []string // how long the tables are that a body answers
	of     map[string]*body
	first  map[string]string // of a definition at a shape, the constants it was first given
	fails  map[string]int    // how often a function's claims did not follow
	neared map[string]bool   // the claims for which the nearest calls were opened
	order  []*body
	sigs   []*core.Sig
	why    string   // the first operation or claim not proven in a body by itself, for which bodies were opened
	told   []saying // what the bodies' values were said to be since they were staged
	// finish is what is done to a body decided, and tail makes the entry's function of its statements
	finish func(*body) error
	tail   func(r *ir.Region) (*ir.Func, error)
}

// PlantBodysAddressRefused refuses a body an address its caller gives, as an entry point's parameter is refused one (TestABodyIsGivenAnAddress).
var PlantBodysAddressRefused bool

// Bodies counts the bodies staged, the calls closed, the entries that stand so, the bodies opened, and those asked what they relate, for a test.
var Bodies struct{ Staged, Calls, Entries, Opened, Fell, Sought, United tally.N }

// PlantFallForgetsHelpers takes back every function declared in a closed attempt that did not stand, those of the storage and the realizations among them, which are made once for a target and thought to be there after
// (TestWhatFallsBackCompiles).
var PlantFallForgetsHelpers bool

// fell is why a program does not stand with its bodies apart, and why, where there is one, the operation or claim not proven for which they were opened.
type fell struct {
	error
	why string
}

func (f *fell) Unwrap() error { return f.error }

// unproven is the operation or the claim that err is not proven for, in a line, and nothing for a body opened for another reason: its answer's kind, a number past every word.
func unproven(err error) string {
	if n := (*ir.NotBounded)(nil); errors.As(err, &n) {
		return n.First
	}
	if n := (*ir.NotFollows)(nil); errors.As(err, &n) {
		said, _, _ := strings.Cut(n.Err.Error(), "\n")
		return said
	}
	return ""
}

// ToldFrom is how many statements, with every call written out, a program has from which its second compile is told of: a small one's is a moment.
var ToldFrom = 5000

// PlantSecondCompileUnsaid compiles a program again, with every call written out, and tells nobody what for, as before (TestWhatAProgramIsCompiledAgainForIsSaid).
var PlantSecondCompileUnsaid bool

// againFor is the note of a program compiled twice for one operation: the raylib session's printer took two minutes for the end of one number, and nothing said which (its wall 15, the book's B129).
func againFor(why string) string {
	return "compiled twice, the second time with every call written out, for what is not proven where a definition is compiled once: " + why + ". Where its set, or a loop's invariant, says it, the program is compiled once"
}

// closedly compiles a program with each definition's body staged once, and says whether it stands, and where it does not, the operation or claim that is why, if it is one.
func closedly(tg *emit.Target, note func(string), why *string, try func(how attempt, note func(string)) error) (bool, error) {
	var said []string
	at := time.Now()
	made := func() []string { // the functions of the program declared
		var ns []string
		for n, p := range tg.Prims.All() {
			if p.Body || p.Program && PlantFallForgetsHelpers {
				ns = append(ns, n)
			}
		}
		return ns
	}
	was := made()
	err := try(attempt{closed: true}, func(s string) { said = append(said, s) })
	if err == nil {
		for _, s := range said {
			if note != nil {
				note(s)
			}
		}
		return true, nil
	}
	if errors.As(err, new(*ir.Judged)) && !PlantJudgeOpens {
		return false, err
	}
	trace("closed: falls back after %v: %v", time.Since(at).Round(time.Millisecond), err)
	ir.ForgetBlocked(tg)
	for _, n := range made() { // the compile after this one is one that never closed a call
		if !slices.Contains(was, n) {
			tg.DeletePrim(n)
		}
	}
	Bodies.Fell.Inc()
	if f := (*fell)(nil); errors.As(err, &f) && !PlantSecondCompileUnsaid {
		*why = f.why
	}
	return false, nil
}

// closed is the function of an entry staged as root, whose calls' bodies are decided first.
//
// A BODY THAT DOES NOT STAND UNDER ITS HEADER IS OPENED: its statements are put at its calls, where what the call gives is known, and the others stay (modular-research §4 item 3). Nothing is staged again. What is opened only
// grows, so it ends, at the entry with every call opened. One called from one place
// is a function too: in its place its answer is joined slot by slot in its caller's arms, half as much text again on a tool of 2,700 lines and twice the compile (4 s and 8).
func (p *Program) closed(root *body, tail func(r *ir.Region) (*ir.Func, error)) (*ir.Func, error) {
	c := p.closing
	c.root, c.tail = root, tail
	whole, apart, called, once := c.sizes()
	trace("closed: size: %d whole, %d apart, %d bodies of which %d called once", whole, apart, called, once)
	// A CRASH IN A PROCESS ENDS THE PROCESS and not the program (spec/processes.md), and the end is a jump in the process's own text: a body that may crash stands at its calls there
	if (root.e.b.Process || ir.OfAProcess(p.Target, &ir.Func{Body: root.region.Region})) && !PlantCrashInABody {
		for _, b := range slices.Clone(c.order) { // callees first, so one that calls a crash has it by then
			if ir.MayCrash(b.region.Region) {
				c.put(b)
			}
		}
	}
	return p.settled_()
}

// count is how often each body is called, by the entry and by the bodies it reaches.
func (c *closing) count() map[*body]int {
	n := map[*body]int{}
	var of func(g *body)
	of = func(g *body) {
		c.calls(g, func(_ *ir.Stmt, b *body) {
			if n[b]++; n[b] == 1 {
				of(b)
			}
		})
	}
	of(c.root)
	return n
}

// ways is how many times b is called in the program with every other call its body. One called once is given what its call gives, and holds what it would there.
func (c *closing) ways(b *body) int {
	in := map[*body]int{}
	var of func(g *body) int
	of = func(g *body) int {
		if g == b {
			return 1
		}
		if _, ok := in[g]; !ok {
			in[g] = 0
			c.calls(g, func(_ *ir.Stmt, k *body) { in[g] += of(k) })
		}
		return in[g]
	}
	return of(c.root)
}

// sizes is how many statements the program has with every call its body, and with each body apart; and how many bodies it calls, and how many of them once.
func (c *closing) sizes() (whole, apart, called, once int) {
	in := map[*body]int{}
	var of func(g *body) int
	of = func(g *body) int {
		if n, ok := in[g]; ok {
			return n
		}
		n, _ := ir.SizeOf(g.region.Region)
		apart += n
		c.calls(g, func(_ *ir.Stmt, b *body) { n += of(b) })
		in[g] = n
		return n
	}
	whole = of(c.root)
	for _, n := range c.count() {
		if called++; n == 1 {
			once++
		}
	}
	return
}

// calls says each call of a body in g.
func (c *closing) calls(g *body, f func(*ir.Stmt, *body)) {
	byName := c.named()
	(&ir.Func{Body: g.region.Region}).Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ir.OCall {
				if b := byName[s.Name]; b != nil {
					f(s, b)
				}
			}
		}
	})
}

func (c *closing) named() map[string]*body {
	out := make(map[string]*body, len(c.order))
	for _, b := range c.order {
		out[b.name] = b
	}
	return out
}

// put opens b: its statements stand at its calls.
func (c *closing) put(b *body) {
	b.e.tellCopies()
	for _, g := range append(slices.Clone(c.order), c.root) {
		if g == b {
			continue
		}
		g.e.tellCopies()
		if g.e.b.PutBody(g.region.Region, b.name, b.e.b, b.params, b.region.Region) > 0 {
			g.done, g.e.copies = "", g.e.b.CopiesOf()
		}
	}
	c.order = slices.DeleteFunc(c.order, func(x *body) bool { return x == b })
	b.forget()
}

// unite makes one body of two that are one: of one definition, given and answering the same kinds, and of one text. Each was staged where a call knew of what it gives something another did
// not, and once their kinds are known nothing may be left of the difference: one is decided and printed, not two. Callees come first, so that callers of two that were one are asked alike.
func (c *closing) unite() {
	if PlantOneBodyTwice {
		return
	}
	of := map[string][]*body{}
	for _, b := range c.order {
		i := slices.IndexFunc(of[b.def], func(a *body) bool {
			return slices.Equal(a.kinds, b.kinds) && slices.Equal(a.answers, b.answers) && slices.Equal(a.said, b.said) && slices.Equal(a.says, b.says) && slices.Equal(a.shapes, b.shapes) &&
				a.ensured == b.ensured && a.free == b.free && ir.SameText(a.region.Region, b.region.Region, a.params, b.params, a.e.b.Declared, b.e.b.Declared)
		})
		if i < 0 {
			of[b.def] = append(of[b.def], b)
			continue
		}
		a := of[b.def][i]
		trace("closed: %s is %s", b.name, a.name)
		Bodies.United.Inc()
		for _, g := range append(slices.Clone(c.order), c.root) {
			c.calls(g, func(s *ir.Stmt, k *body) {
				if k == b {
					s.Name = a.name
					g.done = ""
				}
			})
		}
	}
}

// forget takes b back from the target, where it was decided in a round before: its text is of the kinds of then, and would be verified, share its blocks and be printed with the program's.
func (b *body) forget() {
	if b.f != nil && !PlantDroppedStays {
		ir.ForgetDefinition(b.e.tg, b.name)
	}
}

// PlantDroppedStays leaves a body that nobody calls any more a function of the program (TestTwoBodiesOfOneTextAreOne).
var PlantDroppedStays bool

// PlantOneBodyTwice decides and prints two bodies that are one, as before (TestTwoBodiesOfOneTextAreOne).
var PlantOneBodyTwice bool

// drop leaves out the bodies nobody calls.
func (c *closing) drop() {
	for was := -1; was != len(c.order); {
		was = len(c.order)
		n := c.count()
		c.order = slices.DeleteFunc(c.order, func(b *body) bool {
			if n[b] == 0 {
				b.forget()
			}
			return n[b] == 0
		})
	}
}

// settled_ decides the bodies and then the entry, opening what does not stand until all does.
func (p *Program) settled_() (*ir.Func, error) {
	c := p.closing
	for {
		c.drop()
		if whole, apart, _, _ := c.sizes(); CloseFrom > 1 && (apart*20 > whole*littleApart || whole < CloseFrom) { // asked again as bodies are opened
			if whole < ToldFrom {
				c.why = ""
			}
			return nil, &fell{errLittleApart, c.why}
		}
		if err := p.infer(); err != nil {
			return nil, err
		}
		open := map[*body]error{}
		c.again = false
		p.decided(open)
		if c.judged != nil {
			return nil, c.judged
		}
		if len(open) == 0 && !c.again {
			r := ir.CloneRegion(c.root.region.Region)
			ir.OfText(r)
			c.tell(c.root.e, r)
			f, err := c.tail(r)
			if err == nil {
				ir.KnowLens(p.Target, f, nil, c.long)
				ir.Relate(f, c.related)
				_, apart, called, _ := c.sizes()
				trace("closed: stands with %d apart, %d bodies", apart, called)
				return f, nil
			}
			if c.blame(open, c.root, err); len(open) == 0 && !c.again {
				return nil, err
			}
		}
		c.open(open)
	}
}

// again is the entry's function where err refused the last: what it is refused for is opened, and nil where there is nothing to open.
//
// It is was with some calls their bodies, and what was said of was is true of it: that it is a process, and that its refusal is told to nobody and names what it rests on (ir.NotFollows). Left out, the second refusal named nothing and every body
// was opened for it. PlantAgainUnmarked.
func (p *Program) again(err error, was *ir.Func) (*ir.Func, error) {
	f, no := p.madeAgain(err)
	if no == nil && !PlantAgainUnmarked {
		f.Process, f.Unsaid, f.Within = was.Process, was.Unsaid, was.Within
	}
	return f, no
}

// PlantAgainUnmarked forgets what was said of an entry's function when it is made again, as before (TestASecondRefusalOpensWhatItRestsOn).
var PlantAgainUnmarked bool

func (p *Program) madeAgain(err error) (*ir.Func, error) {
	open := map[*body]error{}
	p.closing.again = false
	if p.closing.blame(open, p.closing.root, err); len(open) == 0 && !p.closing.again {
		return nil, err
	}
	if n := (*ir.NotFollows)(nil); errors.As(err, &n) {
		ir.Proven(p.closing.root.region.Region, n)
	}
	p.closing.open(open)
	return p.settled_()
}

func (c *closing) open(open map[*body]error) {
	c.unsay()
	for _, b := range slices.Clone(c.order) { // callees first
		if err := open[b]; err != nil {
			trace("closed: %s is opened: %v", b.name, err)
			if c.why == "" {
				c.why = unproven(err)
			}
			Bodies.Opened.Inc()
			c.put(b)
		}
	}
}

// PlantCrashInABody leaves a body that may crash a function where its caller is a process (TestACrashInABodyEndsItsProcess).
var PlantCrashInABody bool

// AN INTEGER OF ANY SIZE IS NEVER THE CLOSING'S: where a function holds a value past the words, of what all its calls give or since a call hides how big its answer is, what it calls is opened, and
// itself; what still is so with every call opened is the program's own. PlantClosedExact.
var errExact = errors.New("it holds an integer past every word")

// errDigits is why a body is opened, and it alone, that answers a number held in a table of digits: its caller would be given a table and read a number (ir.checkKinds). What the body's loops call is opened first:
// a count is past every word where nothing says how often it is raised, and that the loop goes on is said by what it calls, which finds the next place.
var errDigits = errors.New("it answers a number in a table of its digits")

// PlantLoopsCallsKept opens the body and none that its loops call (TestABodyAnswersNoDigits).
var PlantLoopsCallsKept bool

// inLoops is each body that a loop of b calls.
func (c *closing) inLoops(b *body, each func(*body)) {
	byName := c.named()
	(&ir.Func{Body: b.region.Region}).Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ir.OLoop {
				(&ir.Func{Body: s.Sub[0]}).Walk(func(r *ir.Region) {
					for j := range r.Stmts {
						if k := byName[r.Stmts[j].Name]; r.Stmts[j].Op == ir.OCall && k != nil {
							each(k)
						}
					}
				})
			}
		}
	})
}

// PlantDigitsAnswered has a body answer one (TestABodyAnswersNoDigits).
var PlantDigitsAnswered bool
var PlantClosedExact bool

// PlantAllBehindAtOnce opens all that a claim's values are made of at its first failure, as before (TestTheNearestIsOpenedFirst).
var PlantAllBehindAtOnce bool

// PlantGivenOfOneCall tells a body what its first call gives and no other (TestABodyIsProvenOfAllItsCalls).
var PlantGivenOfOneCall bool

// PlantClosedAnswerUnowed leaves what the header of a closed body says of its answer to nobody (TestAClosedBodyOwesItsAnswer).
var PlantClosedAnswerUnowed bool

// PlantJudgeOpens opens a body where a run of it found the compiler at fault, as before (TestARunGoesIntoABody).
var PlantJudgeOpens bool

// blame says which bodies are to be opened for g to stand: those a claim that does not follow is made of, g by what it is given, and where it is no claim, g and what it calls.
//
// WHAT WAS PROVEN STAYS SO (ir.Proven): a claim found to follow of all that its function was given is true of what the calls gave, and those are the same calls. So a body opened brings facts to its callers and no
// questions but those that were open. Each claim is proven at some round of what is true if every claim before it, in a run, is; the first false one of a run would so be true.
//
// AND FIRST WHAT IT RESTS ON IS ASKED FOR MORE: what a body answers against what it is given, r <= len(t), is sought where a caller's claim fails for it and not before, since each is a proof of the whole body (`who`'s two largest were asked 32 s
// of relations nobody wanted). Where there is one the caller is asked again, and where there is none the body is opened. PlantRelationsSoughtFirst.
func (c *closing) blame(open map[*body]error, g *body, err error) {
	if errors.As(err, new(*ir.Judged)) && !PlantJudgeOpens {
		c.judged = err
		return
	}
	byName := c.named()
	was := len(open)
	var n *ir.NotFollows
	if given := (*ir.CallSetError)(nil); errors.As(err, &given) && byName[given.Callee] != nil && !PlantAllBlamedForOne { // it is of one call of one body, and no other body is part of it
		if b := byName[given.Callee]; !b.givenMore(c.root.e.tg, given) {
			open[b] = err
		} else {
			c.again = true
		}
		return
	}
	if g != c.root && errors.Is(err, errDigits) {
		c.inLoops(g, func(b *body) {
			if slices.ContainsFunc(b.found, func(t string) bool { return ir.KindOf(t) == "int" }) && !PlantLoopsCallsKept {
				open[b] = err
			}
		})
		if len(open) == was {
			open[g] = err
		}
		return
	}
	if g != c.root && g.e.prog.ownsMore(g, err) {
		c.again = true
		return
	}
	// THE NEAREST FIRST, those whose answer the claim reads with no other between: what those were made of is what they are given, and is asked for more, or opened, only where that did not do
	nearest := errors.As(err, &n) && len(n.Near) < len(n.Calls) && !c.neared[g.name+"\x00"+n.Error()] && !PlantAllBehindAtOnce && slices.ContainsFunc(n.Near, func(name string) bool { return byName[name] != nil })
	if !PlantRelationsSoughtFirst {
		more := false
		ask := func(b *body) {
			if b != nil && !b.sought && b.done != "" {
				if c.seek(b); len(b.relations) > 0 {
					more = true
				}
			}
		}
		if errors.As(err, &n) {
			of := n.Calls
			if nearest {
				of = n.Near
			}
			for _, name := range of {
				ask(byName[name])
			}
		} else {
			c.calls(g, func(_ *ir.Stmt, b *body) { ask(b) })
		}
		if more {
			c.again = true
			return
		}
	}
	if errors.As(err, &n) {
		if nearest {
			if c.neared == nil {
				c.neared = map[string]bool{}
			}
			c.neared[g.name+"\x00"+n.Error()] = true
			for _, name := range n.Near {
				if b := byName[name]; b != nil {
					open[b] = err
				}
			}
			return
		}
		// ONCE MORE AND ALL THAT IS UNDER IT is opened, and a third time says that no body hides what is missing: staging does, by what it knew of the call and gave as a value
		c.fails[g.name]++
		if c.fails[g.name] > 2 && g == c.root {
			return
		}
		var under func(b *body)
		under = func(b *body) {
			if open[b] != nil {
				return
			}
			if open[b] = err; c.fails[g.name] > 1 {
				c.calls(b, func(_ *ir.Stmt, k *body) { under(k) })
			}
		}
		for _, name := range n.Calls {
			if b := byName[name]; b != nil {
				under(b)
			} else if name == "" && g != c.root {
				open[g] = err
			}
		}
		if len(open) > was {
			return
		}
	}
	if g != c.root {
		open[g] = err
	}
	c.calls(g, func(_ *ir.Stmt, b *body) { open[b] = err })
}

// givenMore has b decided of what a call was found to give it, and is false where that says nothing or has been said often enough.
//
// WHAT A CALL GIVES IS FOUND TWICE, of the caller as staged and of the caller decided, and the second may say less of it: its loops have been written over, its claims are gone. The body is then asked of the larger set, which
// is of every call too, and only where it does not stand of that is it opened. What is past a word is given to no body (errExact). PlantGivenMoreOpens.
func (b *body) givenMore(tg *emit.Target, e *ir.CallSetError) bool {
	if e.Set == "" || e.Arg >= len(b.params) || b.more > 3 || PlantGivenMoreOpens {
		return false
	}
	b.more++
	b.least = append(slices.Clone(b.least), make([]string, len(b.params)-len(b.least))...)
	if ir.KindOf(b.least[e.Arg]) != ir.KindOf(e.Set) {
		b.least[e.Arg] = e.Set
	} else if t, grew := ir.JoinSets(tg, b.least[e.Arg], e.Set, 0); grew {
		b.least[e.Arg] = t
	}
	trace("closed: %s is given %s too", b.name, e.Set)
	return true
}

// PlantGivenMoreOpens opens the body instead (TestABodyIsAskedOfWhatItsCallerIsDecidedToGive).
var PlantGivenMoreOpens bool

// saying is that v was of the type ty before the bodies' kinds and sets were sought.
type saying struct {
	b  *ir.Builder
	v  ir.V
	ty string
}

// say declares v of ty until what the bodies are given is asked again.
func (c *closing) say(b *ir.Builder, v ir.V, ty string) {
	c.told = append(c.told, saying{b, v, b.Declared(v)})
	b.Declare(v, ty)
}

// unsay is the bodies as they were staged.
func (c *closing) unsay() {
	for i := len(c.told) - 1; i >= 0; i-- {
		c.told[i].b.Redeclare(c.told[i].v, c.told[i].ty)
	}
	c.told = nil
}

// tell gives each call in r of a body decided what it answers.
func (c *closing) tell(e *ev, r *ir.Region) {
	byName := c.named()
	(&ir.Func{Body: r}).Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ir.OCall && byName[s.Name] != nil {
				for j, v := range s.Res {
					if j < len(byName[s.Name].sets) {
						c.say(e.b, v, byName[s.Name].sets[j])
					}
				}
			}
		}
	})
}

// closedCall is a call of a definition as a call: false where its body is to be staged here.
func (e *ev) closedCall(f clo, as []Val, whole, promised bool) (Val, bool) {
	c := e.prog.closing
	if c == nil || f.env != nil || e.logic != nil || e.cur.closed || e.given_ || e.valued || e.inRun || len(e.locks) > 0 || core.IsLifted(f.def) || e.entryOf == "" {
		return nil, false
	}
	if sig := e.p.Sigs[f.def]; sig != nil {
		for _, q := range sig.Params {
			if q.Arrow != nil {
				return nil, false
			}
		}
	}
	// A PLACE THAT IT IS LENT is what the place holds, given, and what is left in it, answered: `x ∈ T inout` is T → T × R (ADR 0335, 0336). A place that holds a table or a map is not, whose storage the body would write.
	lent, places, buffers := e.modes(f.def, f), []place(nil), false
	for i := range as {
		if lent == nil || !lent(i) {
			continue
		}
		p, ok := as[i].(place)
		if !ok || p.of != nil || f.into != nil || PlantLentCallOpened {
			return nil, false
		}
		if _, held := e.store[p.l].(slot); held {
			return nil, false
		}
		if places == nil {
			as = slices.Clone(as)
		}
		if as[i] = e.read(p); !lendable(as[i]) {
			return nil, false
		}
		buffers = buffers || holdsTable(as[i])
		places = append(places, p)
	}
	open := false
	// at is the call's arguments as its body is given them, whole tables of constants among them or not
	at := func(whole bool) (key string, vs []Val, args []ir.V, ok bool) {
		var k strings.Builder
		k.WriteString(f.def)
		vs = make([]Val, len(as))
		for i, a := range as {
			if lent == nil || !lent(i) {
				a = read(a, &open)
			}
			if vs[i], ok = e.asGiven(a, whole); !ok {
				return
			}
			k.WriteString("|")
			if _, ok = e.remade(vs[i], &k, func(d dyn) dyn { args = append(args, d.v); return d }); !ok {
				return
			}
		}
		args, _, _ = lentFirst(args, buffersIn(vs))
		for i, v := range args {
			args[i] = e.name(v)
		}
		return k.String(), vs, args, true
	}
	key, vs, args, ok := at(false)
	if !ok {
		return nil, false
	}
	// A TABLE OF CONSTANTS a call gives, a set of rules, a grammar, is known while compiling, and what the body does with it is done then. It is so for the first such table a definition is given, and a call with another has
	// the body that is given one: at most two
	if slices.ContainsFunc(as, constants) && !PlantConstantsGiven {
		if k, ws, xs, ok := at(true); ok {
			if c.first[key] == "" {
				c.first[key] = k
			}
			if c.first[key] == k {
				key, vs, args = k, ws, xs
			}
		}
	}
	b := c.of[key]
	if b == nil {
		trace("closed: at %s", key)
		b = e.prog.bodyOf(e, f, vs, whole && !e.takes(), promised)
		c.of[key] = b
		if b.bad == "" {
			c.order = append(c.order, b)
			Bodies.Staged.Inc()
		} else {
			trace("closed: %s is staged at its calls: %s", f.def, b.bad)
		}
	}
	if b.bad != "" || e.cur.closed || open && (holdsTable(b.val) || buffers) && !PlantOpenTableAnswered { // what it writes of one it may read of the other
		return nil, false
	}
	// A CALL OF CONSTANTS, of a body that does nothing but answer, is a value: worked out where it stands, as it is where nothing is closed
	if len(as) > 0 && !slices.ContainsFunc(as, func(a Val) bool { return !allKnown(a) }) && c.answers(b) && !PlantConstantCallClosed {
		return nil, false
	}
	Bodies.Calls.Inc()
	e.hostN++
	res := e.b.Call(e.cur.Region, b.name, e.tg.Prims.At(b.name), args)
	i := 0
	v, _ := e.remade(b.val, nil, func(d dyn) dyn {
		r := dyn{res[b.at[i]]}
		e.knows(r.v, b.e, d.v)
		i++
		return r
	})
	if len(places) > 0 {
		t := v.(tup)
		for i, p := range places {
			e.write(p, e.versions(e.read(p), t.vs[i]))
		}
		v = t.vs[len(places)]
	}
	return v, true
}

// PlantLentCallOpened stages a body at each call that lends it a place, as before (TestABodyLentAPlaceIsCompiledOnce).
var PlantLentCallOpened bool

// lendable says v is of numbers, texts, truth values, variants and buffers.
func lendable(v Val) bool {
	switch a := v.(type) {
	case dyn, lit, num:
		return true
	case tab:
		return a.live && !a.strided && !PlantLentTableOpened
	case rec:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !lendable(x) })
	case tup:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !lendable(x) })
	}
	return false
}

// PlantLentJoinUnbounded joins what a lent table is given and left at with no thought of its header's set, as before (TestALentTableStaysInItsHeadersSet).
var PlantLentJoinUnbounded bool

// PlantLentLeftApart has a table a body is lent be of one set as it is given and of another as it is left.
var PlantLentLeftApart bool

// PlantLentTableOpened stages a body at each call that lends it a table.
var PlantLentTableOpened bool

// buffersIn is each buffer in vs, a table of products one for each of its columns.
func buffersIn(vs []Val) (out []ir.V) {
	for _, v := range vs {
		switch a := v.(type) {
		case tab:
			if a.live {
				for _, c := range a.cols {
					out = append(out, c.(dyn).v)
				}
			}
		case rec:
			out = append(out, buffersIn(a.vs)...)
		case tup:
			out = append(out, buffersIn(a.vs)...)
		}
	}
	return
}

// lentFirst is vs with those of first before the others, and where each went; false where one of first is none of vs, or is twice there.
func lentFirst(vs, first []ir.V) (out []ir.V, at []int, ok bool) {
	at = make([]int, len(vs))
	out, ok = slices.Clone(first), true
	for _, v := range first {
		n := 0
		for _, x := range vs {
			if x == v {
				n++
			}
		}
		ok = ok && n == 1
	}
	for i, v := range vs {
		if j := slices.Index(first, v); j >= 0 {
			at[i] = j
			continue
		}
		at[i] = len(out)
		out = append(out, v)
	}
	return
}

// placed is vs with each where at says it went.
func placed(vs []string, at []int) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[at[i]] = v
	}
	return out
}

// versions is now with each buffer of it the next version of was's.
func (e *ev) versions(was, now Val) Val {
	each := func(ws, ns []Val) []Val {
		out := slices.Clone(ns)
		for i := range ns {
			if i < len(ws) && len(ws) == len(ns) {
				out[i] = e.versions(ws[i], ns[i])
			}
		}
		return out
	}
	switch n := now.(type) {
	case tab:
		if w, ok := was.(tab); ok && w.live && n.live {
			return e.version(w, n)
		}
	case rec:
		if w, ok := was.(rec); ok {
			return rec{n.labels, each(w.vs, n.vs)}
		}
	case tup:
		if w, ok := was.(tup); ok {
			n.vs = each(w.vs, n.vs)
			return n
		}
	}
	return now
}

// heldNotes are how many operations a function has in the unsigned word and past every word: the program's are its functions' together, said once.
type heldNotes struct {
	word, big int
	said      []string // a body's others
}

func (h *heldNotes) hold(n ir.Note) bool {
	switch n.Kind {
	case ir.NoteWord:
		h.word = n.N
	case ir.NoteBig:
		h.big = n.N
	default:
		return false
	}
	return true
}

func (c *closing) tellNotes(name string, note func(string)) {
	h := c.notes
	for _, b := range c.order {
		for _, s := range b.notes.said {
			if note != nil {
				note(s)
			}
		}
		h.word, h.big = h.word+b.notes.word, h.big+b.notes.big
	}
	for _, n := range []ir.Note{{Kind: ir.NoteWord, N: h.word}, {Kind: ir.NoteBig, N: h.big}} {
		if note != nil && n.N > 0 {
			note(n.Say(name))
		}
	}
}

// answers says that a call of b does nothing but answer.
func (c *closing) answers(b *body) bool {
	if b.pure == 0 {
		b.pure = 1
		byName := c.named()
		(&ir.Func{Body: b.region.Region}).Walk(func(r *ir.Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op != ir.OCall {
					continue
				} else if k := byName[s.Name]; k == nil && !b.e.tg.Prims.At(s.Name).Pure || k != nil && !c.answers(k) {
					b.pure = -1
				}
			}
		})
	}
	return b.pure > 0
}

// PlantConstantCallClosed closes a call of constants (TestACallOfConstantsIsAValue).
var PlantConstantCallClosed bool

// read is v as a call reads it: A TABLE STILL WRITTEN is read before the next store into it, and is any other table to who only reads it; open says there was one. It is no such thing to who may answer it, a table that the
// store after would change (closedCall). PlantOpenTableAnswered.
func read(v Val, open *bool) Val {
	each := func(vs []Val) []Val {
		out := make([]Val, len(vs))
		for i, x := range vs {
			out[i] = read(x, open)
		}
		return out
	}
	switch a := v.(type) {
	case tab:
		if a.live {
			*open, a.live = true, false
		}
		return a
	case tup:
		a.vs = each(a.vs)
		return a
	case rec:
		return rec{a.labels, each(a.vs)}
	}
	return v
}

// holdsTable says v has a table in it.
func holdsTable(v Val) bool {
	switch a := v.(type) {
	case tab, mapv:
		return true
	case tup:
		return slices.ContainsFunc(a.vs, holdsTable)
	case rec:
		return slices.ContainsFunc(a.vs, holdsTable)
	}
	return false
}

// PlantOpenTableAnswered closes a call that is given a table still written and answers a table (TestATableStillWrittenIsRead).
var PlantOpenTableAnswered bool

// PlantConstantsGiven gives a table of constants to a body as any table (TestABodyKnowsTheConstantsItIsGiven).
var PlantConstantsGiven bool

// constants says v has a table of constants in it.
func constants(v Val) bool {
	switch a := v.(type) {
	case graph:
		return len(a.vs) > 0 && allKnown(a)
	case tup:
		return slices.ContainsFunc(a.vs, constants)
	case rec:
		return slices.ContainsFunc(a.vs, constants)
	}
	return false
}

// ofTheCompiler says v is made while compiling: of constants, a table by a rule over what is among them.
func ofTheCompiler(v Val) bool {
	switch a := v.(type) {
	case rule:
		return a.at == nil && ofTheCompiler(a.n) && ofTheCompiler(a.f)
	case clo:
		for en := a.env; en != nil; en = en.up {
			if slices.ContainsFunc(en.vs, func(x Val) bool { return !ofTheCompiler(x) }) {
				return false
			}
		}
		return true
	case glob:
		return true
	case tup:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !ofTheCompiler(x) })
	case rec:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !ofTheCompiler(x) })
	case graph:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !ofTheCompiler(x) })
	}
	return allKnown(v)
}

// allKnown says v is made of constants alone.
func allKnown(v Val) bool {
	all := func(vs []Val) bool { return !slices.ContainsFunc(vs, func(x Val) bool { return !allKnown(x) }) }
	switch a := v.(type) {
	case lit, num, absent:
		return true
	case tup:
		return all(a.vs)
	case rec:
		return all(a.vs)
	case graph:
		return all(a.vs)
	}
	return false
}

// PlantRuleMadeForACall closes a call that is given a table known by its rule alone, which is made for it (TestARuleIsMadeForNoCall).
var PlantRuleMadeForACall bool

// asGiven is an argument as a call gives it: an integer, a text and a table are values, but for a table of constants where whole says so.
func (e *ev) asGiven(v Val, whole bool) (Val, bool) {
	each := func(vs []Val) ([]Val, bool) {
		out := make([]Val, len(vs))
		for i, x := range vs {
			y, ok := e.asGiven(x, whole)
			if !ok {
				return nil, false
			}
			out[i] = y
		}
		return out, true
	}
	switch a := v.(type) {
	case lit:
		if e.tagOf(a) != "" || a.t.Tag != nil {
			return a, true
		}
		switch a.t.Kind {
		case core.KInt, core.KStr:
			d := dyn{e.atom(a)}
			e.sorts[d.v] = map[bool]string{true: "int", false: "string"}[a.t.Kind == core.KInt]
			return d, true
		}
		return a, true
	case rec:
		vs, ok := each(a.vs)
		return rec{a.labels, vs}, ok
	case tup:
		vs, ok := each(a.vs)
		a.vs = vs
		return a, ok && !a.part
	case graph:
		if len(a.vs) == 0 || whole && constants(a) {
			return a, true
		}
		if !constants(a) && !PlantRuleMadeForACall {
			return nil, false
		}
		return e.table(a), true
	case rule: // A TABLE BY A RULE IS MADE NOWHERE where its reader is staged beside it, and to be given to a function it would be, at every call: two words were made as tables at each comparison of a sort (freq)
		if !PlantRuleMadeForACall {
			return nil, false
		}
		return e.table(a), true
	}
	return v, true
}

// remade is v with each of its values another's, in one order, and writes to key what else there is of it; false where v is none a closed call takes or gives.
func (e *ev) remade(v Val, key *strings.Builder, to func(dyn) dyn) (Val, bool) {
	say := func(format string, as ...any) {
		if key != nil {
			fmt.Fprintf(key, format, as...)
		}
	}
	each := func(vs []Val) ([]Val, bool) {
		out := make([]Val, len(vs))
		for i, x := range vs {
			y, ok := e.remade(x, key, to)
			if !ok {
				return nil, false
			}
			out[i] = y
			say(",")
		}
		return out, true
	}
	switch a := v.(type) {
	case dyn:
		if a.v < 0 {
			return nil, false
		}
		say("·%s:%s:%s", e.sorts[a.v], e.hostOf(a.v), e.tagsOf[a.v])
		return to(a), true
	case lit:
		say("=%s:%s", a.t, e.tagOf(a))
		return a, true
	case num:
		say("=%s", a.n)
		return a, true
	case absent:
		say("⊥")
		return a, true
	case set:
		say("set %s", a.ty)
		return a, true
	case glob:
		say("fn %s", a.name)
		return a, true
	case clo:
		if a.def == "" || a.env != nil || a.given || a.dom != nil || a.domT != nil || a.says != nil || a.methods != nil || a.into != nil {
			return nil, false
		}
		say("fn %s", a.def)
		return a, true
	case rec:
		say("{%s ", strings.Join(a.labels, ";"))
		vs, ok := each(a.vs)
		say("}")
		return rec{a.labels, vs}, ok
	case tup:
		if a.part {
			return nil, false
		}
		say("(%s", a.of)
		if a.rel != nil {
			say(" owed %s", a.rel.from)
		}
		vs, ok := each(a.vs)
		say(")")
		a.vs = vs
		return a, ok
	case graph:
		if len(a.vs) > 0 && !constants(a) {
			return nil, false
		}
		say("[")
		if _, ok := each(a.vs); !ok {
			return nil, false
		}
		say("]")
		return a, true
	case tab:
		if a.strided || !shapeKept(a.shape) {
			return nil, false
		}
		if a.live { // one that is lent (closedCall), and never one that is read
			say("lent ")
		}
		say("[%s %v %d ", kind(a.shape), unsaid(a.shape), len(a.cols))
		cols, ok := each(a.cols)
		say("]")
		return tab{shape: unsaid(a.shape), cols: cols, live: a.live}, ok
	}
	return nil, false
}

// shapeKept says a table's element's shape names no value of the evaluator's that made it.
func shapeKept(v Val) bool { // of leaves nothing is said of, a buffer's own (unfoundOf) among them
	switch a := v.(type) {
	case dyn:
		return unfound(a.v) || madeLeaf(a.v) && !PlantMadeOfZeroOpened
	case tup:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !shapeKept(x) })
	case rec:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !shapeKept(x) })
	case lit, absent:
		return true
	}
	return false
}

// PlantMadeOfZeroOpened stages a body at each call that is given a table made of zeros.
var PlantMadeOfZeroOpened bool

// unsaid is a shape of leaves of no buffer.
func unsaid(v Val) Val {
	of := func(vs []Val) []Val {
		out := make([]Val, len(vs))
		for i, x := range vs {
			out[i] = unsaid(x)
		}
		return out
	}
	switch a := v.(type) {
	case dyn:
		if madeLeaf(a.v) { // of a buffer made of a zero its kind, which is known
			return a
		}
		return dyn{-1}
	case tup:
		a.vs = of(a.vs)
		return a
	case rec:
		return rec{a.labels, of(a.vs)}
	}
	return v
}

// hostOf is the host's type of v where it says more than v's sort does.
func (e *ev) hostOf(v ir.V) string {
	if t := e.hostTy[v]; ir.KindOf(t) != e.sorts[v] || t == "" {
		return t
	}
	return ""
}

// knows gives v what o knows of w: all that staging reads of a value.
func (e *ev) knows(v ir.V, o *ev, w ir.V) {
	w = o.name(w)
	if s, ok := o.sorts[w]; ok {
		e.sorts[v] = s
	}
	if s := o.hostOf(w); s != "" {
		e.hostTy[v] = s
	}
	if s, ok := o.tagsOf[w]; ok {
		e.tagsOf[v] = s
	}
	e.sortIs(v, o.leafSort(dyn{w}))
}

// oneLength says of a table of rows a body is given, held as a table for each part, that those are as long as each other: they are one table to whoever calls, and what is proven of an index is proven against the first of them.
func (e *ev) oneLength(v Val) {
	switch v := v.(type) {
	case tab:
		for i := 1; i < len(v.cols) && !v.strided && !PlantRowsLengthsUnsaid; i++ {
			e.sameLen(tab{shape: dyn{-1}, cols: v.cols[:1]}, tab{shape: dyn{-1}, cols: v.cols[i : i+1]})
		}
	case rec:
		for _, x := range v.vs {
			e.oneLength(x)
		}
	case tup:
		for _, x := range v.vs {
			e.oneLength(x)
		}
	}
}

// PlantRowsLengthsUnsaid leaves the parts of a table of rows each its own length (TestABodysRowsAreOneTable).
var PlantRowsLengthsUnsaid bool

// bodyOf stages f at values as. What its header says of its answer it owes itself, of whatever it is given, and each call of it has that; where the definition stands under its header (whole), its claims are proven there.
//
// PlantTablesSetUnsaid tells a body nothing of the set its header says a table is in (TestABodyIsOfTheKindsItSays).
func (p *Program) bodyOf(o *ev, f clo, as []Val, whole, promised bool) (b *body) {
	b = &body{def: f.def, name: p.bodyName(f.def)}
	e := p.ev(nil)
	b.e, b.region = e, &region{Region: &ir.Region{T: ir.TYield}, kept: true}
	e.cur, e.fname, e.entryOf, e.defs, e.ofBody = b.region, b.name, f.def, 1, true
	slots, cbs := p.slots, p.cbs
	defer func() {
		no := func(s string) {
			b.bad = s
			p.slots, p.cbs = slots, cbs
		}
		switch x := recover().(type) {
		case nil:
		case refusal:
			no(x.msg)
		case ir.Refused:
			no(x.Msg)
		case reshape, restart:
			no("its places")
		default:
			panic(x)
		}
	}()
	in := make([]Val, len(as))
	sig := e.p.Sigs[f.def]
	b.ensured = sig != nil && sig.Ensures != nil
	lent := e.modes(f.def, f)
	saidAt := func(i int) string {
		if t := lentSet(sig.Params[i].Type); t != "" && lent != nil && lent(i) {
			return t
		}
		return sig.Params[i].Type
	}
	for i, a := range as {
		in[i], _ = o.remade(a, nil, func(d dyn) dyn {
			v := e.b.Fresh()
			b.params = append(b.params, v)
			e.knows(v, o, d.v)
			return dyn{v}
		})
		d, ok := in[i].(dyn)
		t, table := in[i].(tab)
		if table && len(t.cols) == 1 && !PlantTablesSetUnsaid { // a table of numbers is its one column, and its header's set is said of it as a number's is
			d, ok = t.cols[0].(dyn)
		}
		if ok && i < len(f.lam.Params) {
			e.nameBound(d.v, f.lam.Params[i])
			if sig != nil && len(sig.Params) == len(as) { // owed at each call, and so known here (header)
				b.said = append(b.said, make([]string, len(b.params)-len(b.said))...)
				b.said[len(b.params)-1] = p.denotes(saidAt(i))
			}
		} else if !ok && sig != nil && len(sig.Params) == len(as) && !PlantRecordsSetUnsaid && !(table && PlantTablesSetUnsaid) {
			// A RECORD IS ITS PARTS, and each is owed at the call as a parameter by itself is: what a body was told of one was widened to the word while the claims it was proven by were still taken for proven: the
			// function's text said less than its proof used, and the run of what is proven found them false (partsaid-2026-12-27)
			said := p.saidOf(in[i], p.denotes(saidAt(i)), false)
			b.said = append(b.said, make([]string, len(b.params)-len(b.said))...)
			if from := len(b.params) - len(said); from >= 0 {
				for j, t := range said {
					b.said[from+j] = p.denotes(t)
				}
			}
		}
	}
	for _, v := range in {
		e.oneLength(v)
	}
	buffers := buffersIn(in)
	b.lent = len(buffers)
	order, at, _ := lentFirst(b.params, buffers)
	if b.said != nil {
		b.said = append(b.said, make([]string, len(order)-len(b.said))...)
		b.said = placed(b.said, at)
	}
	b.params = order
	for _, v := range buffers {
		e.b.Lent(v)
	}
	e.places(f.def, f, in)
	e.given(f.def, in)
	before := e.before(f, in)
	if whole {
		e.believed, e.promises = true, promised
	}
	v := e.eval(f.lam.Body, &env{in, f.env})
	e.believed, e.promises = false, false
	if sig != nil && !e.cur.closed && p.claimsOf(sig) && p.claim(f.def) == each && !PlantClosedAnswerUnowed {
		v = e.made(sig, v)
		e.owesResult(f.lam.Body, func() { e.owesOwn(f.def, sig, in, before, v) })
	}
	if e.cur.closed {
		b.bad = "it does not come back"
		return
	}
	v, ok := e.asGiven(e.settled(v), false)
	var back []Val
	var backSaid []string
	for i, x := range in {
		if _, is := x.(place); is && ok {
			if x, ok = e.asGiven(e.read(x), false); !ok {
				break
			}
			back = append(back, x)
			said := ""
			if sig != nil && len(sig.Params) == len(as) {
				said = p.denotes(saidAt(i))
			}
			backSaid = append(backSaid, p.saidOf(x, said, false)...)
		}
	}
	answer := v
	if len(back) > 0 {
		v = tup{vs: append(back, v)}
	}
	if ok {
		b.val, ok = e.remade(v, nil, func(d dyn) dyn { b.outs = append(b.outs, d.v); return d })
	}
	if !ok {
		b.bad = "what it answers is " + kind(v)
		return
	}
	left := buffersIn(back)
	b.outs, b.at, ok = lentFirst(b.outs, left)
	if ok = ok && len(left) == len(buffers); ok && len(left) > 0 {
		l := ir.LineageOf(b.region.Region, func(v ir.V) (ir.V, bool) { was, ok := e.versionOf[v]; return was, ok })
		for i, v := range left {
			ok = ok && l.Version(v, buffers[i])
		}
	}
	if !ok {
		b.bad = "it leaves another table in a place it is lent"
		return
	}
	if len(b.outs) == 0 {
		b.outs = append(b.outs, e.atom(integer(0))) // 1 is held as {0}
	}
	for _, x := range b.outs {
		b.region.Args = append(b.region.Args, e.name(x))
	}
	if sig != nil { // a table is held as its header says it is, an entry's or not (ADR 0079)
		tys := sig.Results
		if len(tys) == 0 && sig.Result != "" {
			tys = []string{sig.Result}
		}
		parts := p.saidOfAnswers(answer, tys, len(sig.Tags) > 0 && sig.Tags[0] != nil)
		if len(back) > 0 {
			if u, unit := answer.(tup); unit && len(u.vs) == 0 {
				parts = nil
			}
			parts = append(backSaid, parts...)
		}
		if len(parts) == len(b.at) {
			parts = placed(parts, b.at)
		}
		if len(parts) == len(b.outs) {
			for j, x := range b.outs {
				b.says = append(b.says, p.denotes(parts[j]))
				switch t := b.says[j]; {
				case t == "" || j < b.lent:
				case strings.HasPrefix(t, "array int ") && ir.KindOf(t) == "array int":
					e.b.Declare(x, t)
				case e.b.Declared(x) == "" && ir.HostSet(p.Target, t) && !PlantAnswersHostSetUnsaid: // which of the host's sets hold a file and a reader both is its header's to say
					e.b.Declare(x, t)
				}
			}
		}
	}
	e.top(b.region.Region)
	e.binders(b.region.Region)
	if ir.OfAProcess(p.Target, &ir.Func{Body: b.region.Region}) {
		b.bad = "it sends, or asks its process's address"
		return
	}
	if n, loops := ir.SizeOf(b.region.Region); n < OutlineAt && !loops {
		b.bad = "it is small"
		return
	}
	for _, v := range append(slices.Clone(b.params), b.outs...) { // a caller and a body would hold it as numerators over two denominators (ADR 0086)
		if (e.sorts[v] == core.NumType || ir.NumberTable(e.sorts[v])) && !PlantNumberGiven {
			b.bad = "a number of no grid is given, or answered"
			return
		}
	}
	q := emit.Prim{Name: b.name, Kind: "expr", Program: true, Result: "any", Form: p.Target.CallOf(b.name, len(b.params))}
	if len(b.outs) > 1 {
		q.Result = ""
		for range b.outs {
			q.Results = append(q.Results, "any")
		}
	}
	q.Body = true
	if b.lent > 0 {
		q.LendOf, q.LendN = b.name, b.lent
	}
	p.Target.SetPrim(b.name, q)
	for i := range b.region.Stmts { // as its header says
		if s := &b.region.Stmts[i]; s.Op == ir.ORequire && s.Claim != nil && s.Claim.Memory == ir.GivesNew && s.Claim.Held == 0 {
			for j, x := range b.outs {
				if slices.Contains(s.Args[:s.Claim.Subjects], x) && len(p.Target.TakenBy(e.b.Declared(x))) > 0 {
					b.gives = append(b.gives, j)
				}
			}
		}
	}
	p.tellGiven(b)
	return
}

// saidOfAnswers is of each value of the run in v, a definition's answer, what the header says of it, whose sets are tys: a variant among a product's factors is its tag and its slots in place there. tag is whether the first is a tag.
func (p *Program) saidOfAnswers(v Val, tys []string, tag bool) (out []string) {
	i := 0
	var walk func(v Val, slot bool)
	walk = func(v Val, slot bool) {
		if i >= len(tys) {
			i++
			return
		}
		if t, ok := v.(tup); ok && len(t.vs) > 0 && p.parts(tys[i]) == nil {
			for j, x := range t.vs {
				walk(x, slot || j > 0)
			}
			return
		}
		out = append(out, p.saidOf(v, tys[i], slot)...)
		i++
	}
	one := func(t tup) bool { _, factor := t.vs[0].(tup); return tag && !factor } // the answer is one variant, whose first part is its tag
	if t, ok := v.(tup); ok && len(tys) > 1 && len(t.vs) > 0 && !one(t) {
		for _, x := range t.vs {
			walk(x, false)
		}
	} else {
		walk(v, false)
	}
	if i != len(tys) { // it is of another shape than the header's
		return nil
	}
	return out
}

// saidOf is the set ty has each value of the run in v lie in, in remade's order, "" where ty says none.
//
// By the value's own shape, since a part that is known while compiling is no value of the run: of a game with a variant in it ('flying | 'ready(n) | 'over) nothing was said to the body it was given to, and every body was opened for one claim.
//
// A PAYLOAD'S SLOT holds the zero where the tag is another's (ADR 0042), so it is said to be in its set or 0, slot: of a 'none of Option(5..10) the slot is 0, and a parameter's set is an attribute LLVM believes of every call. That it is in
// 5..10 where the tag is 'some's is the header's formula. PlantSlotsZeroUnsaid.
func (p *Program) saidOf(v Val, ty string, slot bool) []string {
	each := func(vs []Val, ts []string, sum bool) (out []string) {
		for i, x := range vs {
			t := ""
			if len(ts) == len(vs) {
				t = ts[i]
			}
			out = append(out, p.saidOf(x, t, slot || sum && i > 0)...)
		}
		return
	}
	var ts []string
	if ty != "" {
		ts = p.parts(ty)
	}
	switch v := v.(type) {
	case dyn:
		if ty == "" || ts != nil {
			return []string{""}
		}
		said := p.resultLeaves(ty)
		if u := p.denotes(ty); slot && ir.KindOf(u) == "int" && !PlantSlotsZeroUnsaid {
			said = []string{withZero(u)}
		}
		return said
	case rec:
		return each(v.vs, ts, false)
	case tup:
		sum := !core.IsRecord(ty) && core.ProdTypes(ty) == nil
		if s, _ := p.sumOf(ty); sum && s != nil && len(ts) > 0 {
			ts = append([]string{fmt.Sprintf("int 0 %d", len(s.Variants)-1)}, ts[1:]...) // its tag is one of its constructors
		}
		return each(v.vs, ts, sum)
	case tab:
		if len(v.cols) == 1 {
			return p.saidOf(v.cols[0], ty, slot)
		}
		// A TABLE OF ROWS is a table for each part of a row, and each is of that part's set: with nothing said of them, a field that is counted in was every number of a word, and every function given such a table was opened
		out := make([]string, len(v.cols))
		if el := core.ArrayElem(p.denotes(ty)); el != "" && !PlantRowsSetUnsaid {
			if sets := p.saidOf(leafy(v.shape), p.denotes(el), false); len(sets) == len(out) {
				for i, t := range sets {
					if t = p.denotes(t); ir.KindOf(t) == "int" && t != "int" {
						out[i] = "array " + t
					}
				}
			}
		}
		return out
	}
	return nil
}

// PlantRowsSetUnsaid says of a table of rows that a body is given nothing its header says of their parts, as before (TestALentTableStaysInItsHeadersSet).
var PlantRowsSetUnsaid bool

// leafy is a row's shape with a value of the run in the place of each leaf, one that is known while compiling too: each is a table.
func leafy(v Val) Val {
	of := func(vs []Val) []Val {
		out := make([]Val, len(vs))
		for i, x := range vs {
			out[i] = leafy(x)
		}
		return out
	}
	switch a := v.(type) {
	case tup:
		a.vs = of(a.vs)
		return a
	case rec:
		return rec{a.labels, of(a.vs)}
	}
	return dyn{-1}
}

// withZero is a set of integers and 0.
func withZero(ty string) string {
	fs := strings.Fields(ty)
	if len(fs) != 3 {
		return ty
	}
	for i, wrong := range []int{1: 1, 2: -1} { // a low end above 0, a high end below it
		if n, ok := new(big.Int).SetString(fs[i], 10); i > 0 && ok && n.Sign() == wrong {
			fs[i] = "0"
		}
	}
	return strings.Join(fs, " ")
}

// PlantSlotsZeroUnsaid says of a payload its set whatever its tag, which a missing one is not in (TestAMissingPayloadIsZero).
var PlantSlotsZeroUnsaid bool

// tellGiven has who calls b read what b gives, takes and holds.
func (p *Program) tellGiven(b *body) {
	if len(b.gives)+len(b.takes)+len(b.holds) == 0 {
		return
	}
	q := p.Target.Prims.At(b.name)
	q.New, q.Takes, q.TakesUnder, q.Holding = slices.Clone(b.gives), nil, maps.Clone(b.under), maps.Clone(b.holds)
	for _, i := range b.takes {
		if q.Takes == nil {
			q.Takes = map[int]bool{}
		}
		q.Takes[i] = true
	}
	p.Target.SetPrim(b.name, q)
}

// ownsMore has b say who gives up what it answers or is given, where err is a refusal for not saying it, and is false where it is none or that was said.
//
// WHO GIVES UP WHAT A BODY ANSWERS AND WHAT IT IS GIVEN IS FOUND, as its sets are (ir/bodygives.go): the body owes what it says as a written header owes it, and each caller what a host's call asks.
func (p *Program) ownsMore(b *body, err error) bool {
	if PlantBodyGivesUnsaid {
		return false
	}
	claim := func(m ir.MemoryClaim, what string, held int, args ...ir.V) ir.Stmt {
		return ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: &ir.Prop{K: ir.PTrue}, Of: b.def, What: what, Memory: m, Subjects: 1, Held: held, Found: true}}
	}
	var gives *ir.GivesUnsaid
	var takes *ir.TakesUnsaid
	var where *ir.TakesWhere
	var holds *ir.HoldsUnsaid
	switch {
	case errors.As(err, &where) && slices.Contains(b.takes, where.At) && b.under[where.At].When == nil: // it was said to give it up, and does where a tag says it is there
		if b.under == nil {
			b.under = map[int]emit.Under{}
		}
		b.under[where.At] = emit.Under{Answer: where.Tag, When: where.When}
		for i := range b.region.Stmts {
			if s := &b.region.Stmts[i]; s.Op == ir.ORequire && s.Claim != nil && s.Claim.Memory == ir.GivenIt && s.Args[0] == b.params[where.At] {
				*s = claim(ir.GivenIt, "t ∈ S ⇒ p ↦ _", 0, b.params[where.At], b.params[where.Tag])
				s.Claim.When = where.When
			}
		}
	case errors.As(err, &gives) && gives.At < len(b.outs) && !slices.Contains(b.gives, gives.At):
		b.gives = append(b.gives, gives.At)
		b.region.Stmts = append(b.region.Stmts, claim(ir.GivesNew, "r ↦ _", 0, b.region.Args[gives.At])) // and not outs, which a body put in this one has renamed
	case errors.As(err, &takes) && takes.At < len(b.params) && !slices.Contains(b.takes, takes.At):
		b.takes = append(b.takes, takes.At)
		b.region.Stmts = slices.Insert(b.region.Stmts, 0, claim(ir.GivenIt, "p ↦ _", 0, b.params[takes.At]))
	case errors.As(err, &holds) && holds.Of >= 0 && holds.Of < len(b.params) && b.holds == nil && len(b.gives) == 1 && p.Target.Object(b.e.b.Declared(b.params[holds.Of])):
		b.holds = map[int]int{holds.Of: b.gives[0]}
		for i := range b.region.Stmts {
			if s := &b.region.Stmts[i]; s.Op == ir.ORequire && s.Claim != nil && s.Claim.Memory == ir.GivesNew && s.Claim.Found {
				*s = claim(ir.GivesNew, "r ↦ x", 1, b.region.Args[b.gives[0]], b.params[holds.Of])
			}
		}
	default:
		return false
	}
	b.done = ""
	p.tellGiven(b)
	return true
}

// PlantBodyGivesUnsaid opens each body that answers what a call gave it, as before (TestABodyGivesWhatItWasGiven).
var PlantBodyGivesUnsaid bool

// settled is v with each buffer of its own a table.
func (e *ev) settled(v Val) Val {
	switch a := v.(type) {
	case tab:
		if a.live {
			return e.freeze(a)
		}
	case rec:
		vs := make([]Val, len(a.vs))
		for i, x := range a.vs {
			vs[i] = e.settled(x)
		}
		return rec{a.labels, vs}
	case tup:
		vs := make([]Val, len(a.vs))
		for i, x := range a.vs {
			vs[i] = e.settled(x)
		}
		a.vs = vs
		return a
	}
	return v
}

// bodyName is a name no function of the program has, as any target spells it: `run-2`, the second body of run, is `Run2` there, and so is a definition `run2`.
func (p *Program) bodyName(def string) string {
	plain := func(n string) string {
		return strings.ToLower(strings.NewReplacer("-", "", "_", "", ".", "", "/", "").Replace(n))
	}
	if p.bodyNames == nil {
		p.bodyNames = map[string]bool{plain(p.prefix + "-main"): true} // the program's own function (Run)
		if !PlantBodyNamedAsAnEntry {
			for _, q := range p.Resolved.Exports {
				p.bodyNames[plain(p.prefix+strings.TrimSuffix(q[strings.LastIndex(q, ".")+1:], core.OwnSuffix))] = true
			}
		}
	}
	base := p.prefix + "-" + strings.TrimSuffix(strings.NewReplacer(".", "-", "/", "-").Replace(def), core.OwnSuffix)
	n := base
	for i := 2; p.bodyNames[plain(n)]; i++ {
		n = fmt.Sprintf("%s-%d", base, i)
	}
	p.bodyNames[plain(n)] = true
	return n
}

// PlantBodyNamedAsAnEntry gives a body the name of an entry point (TestABodyHasANameOfItsOwn).
var PlantBodyNamedAsAnEntry bool

// CloseFrom is how many statements an entry has, with every call its body, for each definition's body to be compiled once: 1 of every program, 0 of none. ORO_CLOSED says another.
//
// Over the 465 examples on Go (2026-12-27) the 41 of 300 statements or more took 0.94 of the time compiled so, and the small ones 1.03.
// From 100 (2026-12-31): 15 of 293 programs change on Go, to two thirds of their bytes, and 36 of 246 on windows, which needs no other way of sharing a body (onceonly-2026-12-31).
var CloseFrom = closeFrom(os.Getenv("ORO_CLOSED"))

func closeFrom(s string) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return 100
}

// littleApart is of 20 the part of a program's statements which the bodies apart have, over which each body once saves too little of the proving for what is hidden in a call.
const littleApart = 17

var errLarge = errors.New("its definitions' bodies are to be compiled once each")
var errLittleApart = errors.New("its definitions' bodies are called once, most of them")

// infer finds what each body is given and answers, the entry staged as root over params: the kinds first, then the sets.
func (p *Program) infer() error {
	c := p.closing
	if len(c.order) == 0 {
		return nil
	}
	byName := c.named()
	for _, b := range c.order {
		b.kinds, b.like, b.answers, b.free = make([]string, len(b.params)), []*body{b}, nil, false
	}
	callers := func() []*body {
		out := append([]*body{c.root}, slices.Clone(c.order)...)
		slices.Reverse(out[1:])
		return out
	}
	tell := func(g *body, call *ir.Stmt, results []string) bool {
		anew := false
		for j, v := range call.Res {
			if j < len(results) && ir.Typed_(results[j]) && g.e.b.Declared(v) != results[j] {
				c.say(g.e.b, v, results[j])
				anew = true
			}
		}
		return anew
	}
	calls := func(g *body, f func(*ir.Stmt, *body)) {
		(&ir.Func{Body: g.region.Region}).Walk(func(r *ir.Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == ir.OCall {
					if b := byName[s.Name]; b != nil {
						f(s, b)
					}
				}
			}
		})
	}
	// takes is whether b may be given ks: of each known kind, its own or one that holds both, which it is of from here
	takes := func(b *body, ks []string) (map[int]string, bool) {
		to := map[int]string{}
		for j, k := range ks {
			switch was := b.kinds[j]; {
			case !ir.Typed_(k) && was != "" || k == "any" || k == was:
			case was == "" || !ir.Typed_(was) && strings.Count(was, " ") <= strings.Count(k, " "):
				to[j] = k
			default:
				t, ok := p.Target.JoinSameRepr(was, k)
				if !ok {
					return nil, false
				}
				if t != was {
					to[j] = t
				}
			}
		}
		return to, true
	}
	// WHAT A BODY ASKS of what it is given, callees first: a call's argument is used there, as it was when the body stood in its place
	for _, b := range c.order {
		types, _ := b.e.b.Kinds(b.params, b.region.Region, true)
		q := p.Target.Prims.At(b.name)
		q.Args = make([]string, len(b.params))
		b.shapes = make([]string, len(b.params))
		for j, v := range b.params {
			if t := ir.KindOf(types[v]); ir.Typed_(t) && !p.Target.IsEmptyInterface(t[strings.LastIndex(t, " ")+1:]) { // what it does not say, or that anything will do, is no use of it
				q.Args[j] = t
			} else if strings.HasSuffix(t, " any") {
				b.shapes[j] = strings.TrimSuffix(t, "any") // a table, of what it does not say
			}
		}
		p.Target.SetPrim(b.name, q)
	}
	// THE KINDS, a set's ends left out. A body says something of what it calls once it is itself given its kinds, since what it asks of its own arguments is no kind of theirs. Where nothing more is known so, what is given
	// has no kind, the empty slot of a 'none, and the body whose callers are all known has what it asks
	known := func(g *body) bool {
		return g.free || !slices.ContainsFunc(g.kinds, func(k string) bool { return !ir.Typed_(k) })
	}
	for round, anew := 0, true; ; round++ {
		if round > 500 {
			return fmt.Errorf("the kinds of what the calls give do not settle")
		}
		if !anew {
			waits := map[*body]bool{}
			for _, g := range callers() {
				if !known(g) {
					calls(g, func(_ *ir.Stmt, b *body) { waits[b] = true })
				}
			}
			for _, b := range c.order {
				if !known(b) && !waits[b] {
					b.free, anew = true, true
					trace("closed: %s is freed: given %q, asks %q %q", b.name, b.kinds, p.Target.Prims.At(b.name).Args, b.shapes)
					for j, k := range p.Target.Prims.At(b.name).Args {
						if k == "" && !ir.Typed_(b.kinds[j]) { // nobody makes it and nobody reads it: the slot of a constructor not made, or a table of nothing, handed on
							in := strings.TrimSuffix(b.kinds[j], "any")
							if in == "" {
								in = b.shapes[j]
							}
							k = "int"
							for _, t := range p.Target.Implements["any"] { // a host's operation on anything may still be told of it
								if k == "int" && p.Target.IsEmptyInterface(t) {
									k = t
								}
							}
							k = in + k
						}
						if !ir.Typed_(b.kinds[j]) && k != "" {
							b.kinds[j] = k
							c.say(b.e.b, b.params[j], k)
						}
					}
				}
			}
			if !anew {
				break
			}
		}
		anew = false
		all := callers()
		for _, g := range all {
			if !known(g) {
				continue
			}
			types, _ := g.e.b.Kinds(g.params, g.region.Region, false)
			calls(g, func(s *ir.Stmt, b *body) {
				ks := make([]string, len(s.Args))
				for j, a := range s.Args {
					ks[j] = ir.KindOf(types[a])
				}
				to, ok := takes(b, ks)
				// ONE TEXT AT TWO KINDS is two functions: staging did not know them apart, and read nothing of it
				for i := 0; !ok; i++ {
					if i == len(b.like) {
						n := p.another(b)
						c.order = slices.Insert(c.order, slices.Index(c.order, b)+1, n)
						byName[n.name] = n
						for _, x := range b.like[:i] {
							x.like = append(x.like, n)
						}
						n.like = b.like
					}
					if to, ok = takes(b.like[i], ks); ok {
						b, s.Name, anew = b.like[i], b.like[i].name, true
					}
				}
				for j, t := range to {
					trace("closed: %s gives %s %s at %d (was %q)", g.name, b.name, t, j, b.kinds[j])
					b.kinds[j], anew = t, true
					c.say(b.e.b, b.params[j], t)
				}
			})
		}
		all = callers()
		for i := len(all) - 1; i >= 0; i-- {
			g := all[i]
			calls(g, func(s *ir.Stmt, b *body) { anew = tell(g, s, b.answers) || anew })
			if i > 0 && known(g) {
				_, g.answers = g.e.b.Kinds(g.params, g.region.Region, false)
				for j := range g.answers {
					g.answers[j] = ir.KindOf(g.answers[j])
				}
				if slices.Contains(g.answers, "go.Value") {
					trace("closed: %s answers %v", g.name, g.answers)
				}
			}
		}
	}
	c.unite()
	if !PlantUncalledStays { // a body was given a kind before what its caller called had one, and a copy of the right kinds was made in its place
		p.closing.drop()
	}
	return p.hullsOf(callers(), byName, calls, tell)
}

// another is b's text again, of kinds of its own.
func (p *Program) another(b *body) *body {
	n := *b
	n.name, n.kinds, n.answers, n.free, n.done = p.bodyName(b.def), make([]string, len(b.params)), nil, false, ""
	e := *b.e
	e.b, e.fname, e.copies = b.e.b.Clone(), n.name, slices.Clone(b.e.copies)
	for _, t := range p.closing.told { // what b was told this one was, and unsays with it
		if t.b == b.e.b {
			p.closing.told = append(p.closing.told, saying{e.b, t.v, t.ty})
		}
	}
	n.e = &e
	r := *b.region
	r.Region = ir.CloneRegion(b.region.Region)
	n.region = &r
	for _, v := range b.params {
		p.closing.say(e.b, v, "any")
	}
	q := p.Target.Prims.At(b.name)
	q.Name, q.Form = n.name, p.Target.CallOf(n.name, len(b.params))
	p.Target.SetPrim(n.name, q)
	return &n
}

// setsIn is ir.SetsIn of g's function f, A NUMBER BEING ONE HOWEVER IT IS HELD: past the words Windows holds one in a table of digits, and who asks for a number was said to be given a table, of some length. PlantDigitsAreATable.
func (p *Program) setsIn(f *ir.Func, g *body, byName map[string]*body, to func(name string, sets, lens []string)) (answers, lens []string) {
	numbers := func(kinds, sets, lens []string) {
		for j := range sets {
			if j < len(kinds) && ir.KindOf(kinds[j]) == "int" && ir.KindOf(sets[j]) != "int" && !PlantDigitsAreATable {
				sets[j], lens[j] = "int", ""
			}
		}
	}
	answers, lens = ir.SetsIn(p.Target, f, func(name string, sets, lens []string) {
		if b := byName[name]; b != nil {
			numbers(b.kinds, sets, lens)
		}
		to(name, sets, lens)
	})
	numbers(g.answers, answers, lens)
	return answers, lens
}

// PlantDigitsAreATable reads the number as the table (TestANumberOfDigitsIsANumber).
var PlantDigitsAreATable bool

// hullsOf finds the sets of what each body is given and answers: THE LEAST THAT EVERY CALL MADE IS IN, going up from the entry's own calls, of which none is made yet. A loop of a caller gives a
// callee what it answered, and begun from every integer that loop is a reason for itself. A set that keeps growing goes to the word's end and then has none (Cousot and Cousot 1977), and no body
// calls itself, so it ends. Inductive, the sets are true of every run: each body's answers are found of what it is given, and each call's arguments of the answers before it.
func (p *Program) hullsOf(callers []*body, byName map[string]*body, calls func(*body, func(*ir.Stmt, *body)), tell func(*body, *ir.Stmt, []string) bool) error {
	type sets struct {
		given, answers []string
		lens, long     []string // of those that are tables, how long
		grew           int
		live, dirty    bool
		from           map[*body]bool
	}
	of := map[*body]*sets{}
	for i, g := range callers {
		s := &sets{live: i == 0, dirty: i == 0, from: map[*body]bool{}}
		for j, k := range g.kinds {
			s.given, s.lens = append(s.given, ir.Unmade(k)), append(s.lens, ir.Unmade("int"))
			if j < len(g.least) && ir.KindOf(g.least[j]) == ir.KindOf(k) {
				s.given[j] = g.least[j]
			}
		}
		for _, k := range g.answers {
			s.answers, s.long = append(s.answers, ir.Unmade(k)), append(s.long, ir.Unmade("int"))
		}
		of[g] = s
	}
	for _, g := range callers {
		calls(g, func(_ *ir.Stmt, b *body) { of[b].from[g] = true })
	}
	n, at := 0, time.Now()
	for {
		var g *body
		for i := len(callers) - 1; i >= 0 && g == nil; i-- { // callees first
			if s := of[callers[i]]; s.dirty {
				g = callers[i]
			}
		}
		if g == nil {
			break
		}
		n++
		s := of[g]
		s.dirty = false
		if g != callers[0] {
			for j, v := range g.params {
				p.closing.say(g.e.b, v, s.given[j])
			}
		}
		calls(g, func(c *ir.Stmt, b *body) { tell(g, c, of[b].answers) })
		f, err := g.e.b.Finish(g.name, g.params, ir.CloneRegion(g.region.Region))
		if err != nil {
			return err
		}
		long := func(name string) []string {
			if b := byName[name]; b != nil {
				return of[b].long
			}
			return nil
		}
		ir.KnowLens(p.Target, f, s.lens, long)
		answers, lens := p.setsIn(f, g, byName, func(name string, sets, lens []string) {
			b := byName[name]
			if b == nil {
				return
			}
			t := of[b]
			anew := !t.live
			if !anew && PlantGivenOfOneCall {
				return
			}
			t.live = true
			for j, x := range sets {
				if j < len(b.said) {
					x = ir.Within(x, b.said[j])
				}
				y, grew := ir.JoinSets(p.Target, t.given[j], x, t.grew)
				if j < len(b.said) && !PlantTablesSetUnsaid { // each is inside it, and so is their join, widened or not
					if y = ir.Within(y, b.said[j]); y == t.given[j] {
						grew = false
					}
				}
				t.given[j], anew = y, anew || grew
				if lens[j] != "" {
					y, grew = ir.JoinSets(p.Target, t.lens[j], lens[j], t.grew)
					t.lens[j], anew = y, anew || grew
				}
			}
			if anew {
				t.grew++
				t.dirty = true
			}
		})
		trace("closed:    %s given %v %v gives %v %v", g.name, s.given, s.lens, answers, lens)
		if g == callers[0] {
			continue
		}
		anew := false
		for j, x := range answers {
			if j < len(g.says) && !PlantTablesSetUnsaid {
				x = ir.Within(x, g.says[j])
			}
			y, grew := ir.JoinSets(p.Target, s.answers[j], x, s.grew)
			if j < len(g.says) && !PlantTablesSetUnsaid { // as what is given
				if y = ir.Within(y, g.says[j]); y == s.answers[j] {
					grew = false
				}
			}
			s.answers[j], anew = y, anew || grew
			if lens[j] != "" {
				y, grew = ir.JoinSets(p.Target, s.long[j], lens[j], s.grew)
				s.long[j], anew = y, anew || grew
			}
		}
		// A TABLE LENT IS GIVEN AND LEFT IN ONE STORAGE: the two are of one set, the least that holds both
		// Widened, it is still in its header's, which the caller owes and the body owes back: left out, `t[1] := (a + 1) mod 100` of an `Array(0..99) inout` was every number of a word, and the body opened for its caller's claim (raylib's wall 67)
		joined := func(was, now string, of []string, j int) (string, bool) {
			y, grew := ir.JoinSets(p.Target, was, now, s.grew)
			if j < len(of) && !PlantLentJoinUnbounded {
				if y = ir.Within(y, of[j]); y == was {
					grew = false
				}
			}
			return y, grew
		}
		for j := 0; j < g.lent && !PlantLentLeftApart; j++ {
			y, grew := joined(s.given[j], s.answers[j], g.said, j)
			if s.given[j] = y; grew {
				s.grew++
				s.dirty = true
			}
			y, grew = joined(s.answers[j], s.given[j], g.says, j)
			s.answers[j], anew = y, anew || grew
		}
		if anew {
			for h := range s.from {
				if of[h].live {
					of[h].dirty = true
				}
			}
		}
	}
	trace("closed: %d analyses of %d bodies for the sets", n, len(callers))
	for i, g := range callers {
		s := of[g]
		for j, v := range g.params {
			if i > 0 {
				if !s.live || s.given[j] == ir.Unmade(g.kinds[j]) { // no run gives it anything that is known of
					s.given[j] = g.kinds[j]
				}
				p.closing.say(g.e.b, v, s.given[j])
			}
		}
		g.lens, g.long, g.found = s.lens, s.long, slices.Clone(s.answers)
		for _, t := range [][]string{g.lens, g.long} {
			for j := range t {
				if t[j] == ir.Unmade("int") {
					t[j] = ""
				}
			}
		}
		trace("closed: %s of %v %v answers %v %v", g.name, s.given, s.lens, s.answers, s.long)
	}
	trace("closed: the sets were sought in %v", time.Since(at).Round(time.Millisecond))
	defer func() { trace("closed: and found and asked in %v", time.Since(at).Round(time.Millisecond)) }()
	// ASKED AGAIN OF EACH CALL, by what each body was told in the end and nothing that found it: what a call gives is in what the body is proven under, and what a body answers in what its calls are told
	var bad error
	for i, g := range callers {
		if i > 0 && !of[g].live {
			continue
		}
		calls(g, func(c *ir.Stmt, b *body) { tell(g, c, of[b].answers) })
		f, err := g.e.b.Finish(g.name, g.params, ir.CloneRegion(g.region.Region))
		if err != nil {
			return err
		}
		ir.KnowLens(p.Target, f, g.lens, func(name string) []string {
			if b := byName[name]; b != nil {
				return b.long
			}
			return nil
		})
		out := func(b *body, what string, sets, lens, told, long []string) {
			for j := range sets {
				if !ir.SetIn(sets[j], told[j]) || j < len(long) && long[j] != "" && !ir.SetIn(lens[j], long[j]) {
					if bad == nil {
						bad = fmt.Errorf("a compiler bug: %s %s %d in %s (%s long), and it was told %s (%s)", b.name, what, j, sets[j], lens[j], told[j], long[j])
					}
				}
			}
		}
		answers, lens := p.setsIn(f, g, byName, func(name string, sets, lens []string) {
			if b := byName[name]; b != nil {
				sets = slices.Clone(sets)
				for j := range sets {
					if j < len(b.said) { // owed at the call by its header
						sets[j] = ir.Within(sets[j], b.said[j])
					}
				}
				out(b, "is given", sets, lens, of[b].given, b.lens)
			}
		})
		for j := range answers {
			if j < len(g.says) {
				answers[j] = ir.Within(answers[j], g.says[j])
			}
		}
		if i > 0 {
			out(g, "answers", answers, lens, of[g].answers, g.long)
		}
	}
	return bad
}

// decided takes the bodies through the passes, callees first, each a function its callers call; those that do not stand are in open, with why. One decided under the same as in a round before is left.
func (p *Program) decided(open map[*body]error) {
	c := p.closing
	p.closing = nil // what a pass stages is no call of the program's
	defer func() { p.closing = c }()
	byName := c.named()
	c.long = func(name string) []string {
		if b := byName[name]; b != nil {
			return b.long
		}
		return nil
	}
	// front is b's function as the passes are given it
	front := func(b *body) (*ir.Func, error) {
		r := ir.CloneRegion(b.region.Region)
		ir.OfText(r)
		c.tell(b.e, r)
		f, err := p.finished(b.e, b.name, b.params, r)
		if err == nil {
			ir.KnowLens(p.Target, f, b.lens, c.long)
			ir.Relate(f, c.related)
		}
		return f, err
	}
	c.seek = func(b *body) {
		defer func(was *closing) { p.closing = was }(p.closing)
		p.closing = nil
		began := time.Now()
		if f, err := front(b); err == nil {
			b.relations = ir.Relations(p.Target, f, b.found)
		}
		b.sought = true
		Bodies.Sought.Inc()
		n, _ := ir.SizeOf(b.region.Region)
		trace("closed: %s, of %d statements, relates %d in %v", b.name, n, len(b.relations), time.Since(began).Round(time.Millisecond))
		for _, q := range b.relations {
			trace("closed:    %s", q.Show(func(i int) string { return fmt.Sprintf("%%%d", i) }))
		}
	}
	for _, b := range c.order {
		under := fmt.Sprint(b.kinds, b.lens)
		for _, v := range b.params {
			under += b.e.b.Declared(v) + ";"
		}
		c.calls(b, func(_ *ir.Stmt, k *body) {
			under += fmt.Sprint(k.name, k.sets, k.long, k.gives, k.takes, k.under, k.holds, k.done == "")
		})
		if b.done == under {
			ir.KeepBody(p.Target, b.f, !PlantStopsAreEffects && c.answers(b)) // its kinds were sought again under its name
			continue
		}
		b.done, b.sets = "", nil
		waits := false // on what is to be opened: a round after this one asks it, with that in its place
		c.calls(b, func(_ *ir.Stmt, k *body) { waits = waits || k.done == "" })
		if waits {
			continue
		}
		at := time.Now()
		err := func() error {
			f, err := front(b)
			if err != nil {
				return err
			}
			// A TABLE ANSWERED IS HELD AS ITS SET IS, as one given is, or a file's bytes come as a table of integers to who takes bytes
			for j, t := range f.Results {
				if ir.KindOf(t) == "array int" && j < len(b.found) && len(strings.Fields(b.found[j])) == 4 && !PlantAnswerHeldAsItsKind {
					f.Results[j] = b.found[j]
				}
			}
			ir.ClaimsNoSize(f)
			ir.KeepWritten(p.Target, f)
			b.notes = heldNotes{}
			f.Unsaid = true                                                                                       // what does not follow is asked again with the body at its calls, and told there
			if n, _ := ir.SizeOf(b.region.Region); n <= soughtAtOnce && !b.ensured || PlantRelationsSoughtFirst { // what a header ensures is what its writer thought a caller needs: more is sought where that is not enough
				c.seek(b)
			}
			if b.f, b.leg, err = ir.Complete(p.Target, f, nil, c.sigs, false, func(n ir.Note) {
				if s := n.Say(b.name); !b.notes.hold(n) && s != "" {
					b.notes.said = append(b.notes.said, s)
				}
			}); err != nil {
				return err
			}
			b.sets = ir.AnswerSets(p.Target, b.f)
			for j, t := range b.f.Results {
				if t == "int" { // a table's elements are held as they are
					b.f.Results[j] = b.sets[j]
				}
			}
			trace("closed: %s : %v -> %v, typed %v", b.name, f.Types[:len(f.Params)], b.sets, b.f.Results)
			if err := b.leg.Refusal(b.name, p.Target); err != nil {
				return b.leg.Of(err)
			}
			for j, t := range b.f.Results {
				if j < len(b.found) && (ir.KindOf(b.found[j]) == "int" && strings.HasPrefix(t, "array ") || ir.KindOf(b.found[j]) == "array int" && strings.HasPrefix(t, "array array ")) && !PlantDigitsAnswered {
					return errDigits
				}
			}
			if (b.leg.Exact || ir.OnRung(b.f)) && c.ways(b) > 1 && !PlantClosedExact {
				return errExact
			}
			if err := c.finish(b); err != nil {
				return err
			}
			ir.KeepBody(p.Target, b.f, !PlantStopsAreEffects && c.answers(b))
			return nil
		}()
		trace("closed: %s was decided in %v, %v", b.name, time.Since(at).Round(time.Millisecond), err == nil)
		if err == nil {
			ir.Proven(b.region.Region, nil)
		} else if n := (*ir.NotFollows)(nil); errors.As(err, &n) {
			ir.Proven(b.region.Region, n)
		}
		if err != nil {
			c.blame(open, b, err)
			continue
		}
		b.done = under
	}
}

var PlantTablesSetUnsaid bool

// PlantRecordsSetUnsaid says of a record that a body is given nothing its header says of its parts, as before (TestARecordsPartsAreOfTheirSets).
var PlantRecordsSetUnsaid bool

// PlantAnswerHeldAsItsKind holds a table a body answers as a table of integers, whatever set they are found in (TestABodyIsOfTheKindsItSays).
var PlantAnswerHeldAsItsKind bool

// PlantAnswersHostSetUnsaid leaves which of the host's sets a body answers to what its arms have in common, whatever its header says (TestABodyIsOfTheKindsItSays).
var PlantAnswersHostSetUnsaid bool

// PlantUncalledStays decides a body that nobody calls once the kinds are known, of kinds nobody gives it (TestABodyNobodyCallsIsLeftOut).
var PlantUncalledStays bool

// PlantStopsAreEffects has a body do what its finished text does, a stop where a text would be too long among it: no claim could then speak of it (TestAClaimSpeaksOfAFunctionThatMakesTexts).
var PlantStopsAreEffects bool

// soughtAtOnce is of how many statements a body is asked what it relates as soon as it is decided: that is milliseconds, and its caller, asked twice, is the whole of a program (`freq`: 14 s).
const soughtAtOnce = 100

// PlantRelationsSoughtFirst seeks what each body answers against what it is given before any caller asks (TestRelationsAreSoughtWhereAsked).
var PlantRelationsSoughtFirst bool

// PlantNumberGiven gives a body a number of no grid, and it is opened after (TestABodyIsGivenNoNumberOfNoGrid).
var PlantNumberGiven bool

// PlantAllBlamedForOne opens every body a function calls for what one is given (TestABodyIsGivenNoNumberOfNoGrid).
var PlantAllBlamedForOne bool

// trace says which bodies are compiled apart and why, where ORO_FACTOR_TRACE asks.
func trace(format string, args ...any) {
	if os.Getenv("ORO_FACTOR_TRACE") != "" {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}
