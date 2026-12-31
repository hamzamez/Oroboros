package eval

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A PROCESS'S OPERATIONS (spec/processes.md, lowering-research §4, §8) ARE CALLS: an algebraic theory's (Plotkin and Power), each with its arguments' sets and its results', so typing, the verifier
// and the decision ask nothing new of them. Each is a primitive made for its set where it is met, as an instance of a host's is; no target declares one, and the cut takes them away before a printer.
//
//	(#receive:M)      the next waiting message, its tag and its slots, or its one value
//	(#pass)           leaves it where it was and waits again: into ∅, as abandon
//	(#self:M)         the process's own address
//	(#start:f x…)     a new process doing f(x…), and its address
//	(#send:N a m…)    m to a, an address of N
//	(#watch:M a m… n…)  m to this process when a's finishes, and n when it crashes
//	(#wait ms)          nothing, for ms thousandths of a second at least: the identity, since a process may wait at any step

// operation is a process's operation on a set as a primitive, made once a target.
func (e *ev) operation(name string, p emit.Prim) emit.Prim {
	if q, ok := e.tg.Prims.Get(name); ok {
		return q
	}
	p.Name, p.Kind = name, emit.ProcessKind
	if len(p.Results) == 1 {
		p.Result, p.Results = p.Results[0], nil
	}
	e.tg.SetPrim(name, p)
	return p
}

// partsOf are the declared sets of an unknown of ty, in the order of its parts.
func (e *ev) partsOf(ty string) []string {
	if ty == core.UnitType && !PlantUnitUnknownOpaque {
		return []string{unitHeld}
	}
	var vs []ir.V
	e.scratch(func() { e.unknown(ty, &vs) })
	out := make([]string, len(vs))
	for i, v := range vs {
		if out[i] = e.b.Declared(v); out[i] == "" {
			out[i] = ty
		}
	}
	return out
}

// unitHeld is the set a message that says nothing is held in: it is counted among what waits, so it is one value, 0.
const unitHeld = "int 0 0"

// messageOf is how an element of ty is held as a message, by unknown's parts.
func (e *ev) messageOf(ty string) *emit.Message {
	m := &emit.Message{Of: ty, Parts: len(e.partsOf(ty))}
	name, args := ty, []string(nil)
	if f, as, ok := core.Applied(ty); ok {
		name, args = f, as
	}
	s := e.p.Sums[name]
	if s == nil || len(s.Variants) == 0 {
		one := emit.Ctor{Tag: -1}
		for i := range m.Parts {
			one.Took = append(one.Took, i)
		}
		m.Ctors = []emit.Ctor{one}
		return m
	}
	at := []int{1}
	for _, st := range s.SlotTypes(args) {
		at = append(at, at[len(at)-1]+len(e.partsOf(st)))
	}
	path := core.WordsOf(name)
	for _, v := range s.Variants {
		c := emit.Ctor{Key: path + core.TagSym(v.Name)}
		t, _ := intOf(e.global(c.Key + "#tag"))
		c.Tag = t.Int64()
		if j := s.SlotOf(v.Name); j >= 0 {
			for i := at[j]; i < at[j+1]; i++ {
				c.Took = append(c.Took, i)
			}
		}
		m.Ctors = append(m.Ctors, c)
	}
	return m
}

// received is `#receive()`: a call whose results are an unknown of M.
func (e *ev) received() Val {
	m := e.messages
	if m == "" {
		e.refuse("`receive` in a function whose header does not say what its process takes, `receive M` (ADR 0272)")
	}
	p := e.operation(core.ReceiveName+":"+m, emit.Prim{Results: e.partsOf(m), Msg: e.messageOf(m)})
	var vs []ir.V
	v := e.unknown(m, &vs)
	if m == core.UnitType && !PlantUnitUnknownOpaque {
		e.unknown(unitHeld, &vs)
	}
	e.hostN++ // another process may have run: what a slot held may be written from here
	e.b.Call(e.cur.Region, p.Name, p, nil)
	if n := len(e.cur.Stmts); n > 0 && !e.cur.closed {
		e.cur.Stmts[n-1].Res, e.cur.Stmts[n-1].Line = vs, e.line
	}
	return v
}

// address is a value of Address(m).
func (e *ev) addressOf(v ir.V, m string) Val { return e.known(v, e.p.Addressed(m)) }

// processOp is a call of one of the language's functions of processes.
func (e *ev) processOp(name string, as []Val) (Val, bool) {
	switch name {
	case core.ReceiveName:
		return e.received(), true
	case core.PassName:
		e.host(name, e.operation(name, emit.Prim{Result: core.EmptyType}), nil)
		return absent{}, true
	case core.SelfName:
		m := e.messages
		if m == "" && e.ofBody && !PlantSelfOfNobody { // a body compiled once is not told whose process it runs in, as `receive` is not: its call is written out (bodies.go)
			e.refuse("`self` in a function whose header does not say what its process takes, `receive M` (ADR 0272)")
		}
		if m == "" { // a definition with a clause decided alone, or an entry with none
			m = core.EmptyType
		}
		p := e.operation(name+":"+m, emit.Prim{Result: e.p.Addressed(m), Pure: true})
		return e.addressOf(e.host(p.Name, p, nil)[0], m), true
	case core.SendName:
		return e.sent(as), true
	case core.WatchName:
		return e.watched(as), true
	}
	return nil, false
}

// PlantSelfOfNobody has `self`, in a body compiled once, be the address of a process that takes nothing (TestABodyKnowsNoProcess).
var PlantSelfOfNobody bool

// longest is the longest a message may be asked to take, in thousandths of a second: some 24 days.
const longest = "int 0 2147483647"

// sent is `send(a, m)`: m, an element of a's set, put at the end of what a's process is sent; and `send(a, m, ms)`, m sent no sooner than ms from now, by nobody the others are in order with.
func (e *ev) sent(as []Val) Val {
	if len(as) != 2 && len(as) != 3 {
		e.refuse("`send` takes whom and what, `send(a, m)`, and may take after how many thousandths of a second, `send(a, m, ms)`; it is given %d argument(s)", len(as))
	}
	a, ok := e.read(as[0]).(dyn)
	n := ""
	if ok {
		n, ok = core.AddressOf(e.hostTy[a.v])
	}
	if !ok {
		e.refuse("in argument 1 of send: %s is %s, and an address is required here, `Address(M)`: what `start` gives, or `self` (ADR 0270)", e.nameOf(as[0]), e.setOfVal(as[0]))
	}
	n = e.p.MessagesOf(n)
	m := as[1]
	e.ofKind(m, n, "in argument 2 of send")
	m = e.intoSet(m, n, "send", "m")
	if e.cur.closed {
		return tup{}
	}
	name, sets, given := core.SendName, append([]string{e.p.Addressed(n)}, e.partsOf(n)...), append([]Val{a}, e.partsGiven(m, n)...)
	if len(as) == 3 { // the time last: what stands before it is a send's
		e.ofKind(as[2], longest, "in argument 3 of send")
		name, sets, given = core.AfterName, append(sets, longest), append(given, e.intoSet(as[2], longest, "send", "ms"))
	}
	p := e.operation(name+":"+n, emit.Prim{Args: sets, Result: core.UnitType, Msg: e.messageOf(n)})
	e.host(p.Name, p, given)
	return tup{}
}

// watched is `watch(a, m)`: m, of what this process takes, comes to it when a's process ends; or m is a function of how it ended, whose two values are made now, so it does nothing.
func (e *ev) watched(as []Val) Val {
	m := e.messages
	if m == "" {
		e.refuse("`watch` in a function whose header does not say what its process takes, `receive M` (ADR 0272)")
	}
	if len(as) != 2 {
		e.refuse("`watch` takes two arguments, whose end and what is told of it, `watch(a, m)`, and is given %d", len(as))
	}
	a, ok := e.read(as[0]).(dyn)
	if ok {
		_, ok = core.AddressOf(e.hostTy[a.v])
	}
	if !ok {
		e.refuse("in argument 1 of watch: %s is %s, and an address is required here, `Address(M)`: what `start` gives (ADR 0273)", e.nameOf(as[0]), e.setOfVal(as[0]))
	}
	given := []Val{a}
	for _, how := range core.Endings() {
		v := as[1]
		switch f := v.(type) {
		case clo, glob:
			at := len(e.cur.Stmts)
			v = e.apply(f, []Val{e.global(how)})
			for i := at; i < len(e.cur.Stmts) && !PlantWatchDoes; i++ {
				if s := &e.cur.Stmts[i]; s.Op == ir.OCall && !e.tg.Prims.At(s.Name).Pure {
					e.refuse("the function given to `watch` says the message for each way a process ends, and is asked for both now, so it does nothing else: %s is a call that does", core.ShowName(s.Name))
				}
			}
		}
		if e.cur.closed {
			return absent{}
		}
		e.ofKind(v, m, "in argument 2 of watch")
		given = append(given, e.partsGiven(e.intoSet(v, m, "watch", "m"), m)...)
	}
	parts := e.partsOf(m)
	p := e.operation(core.WatchName+":"+m, emit.Prim{Args: append(append([]string{core.AddressIn(core.EmptyType)}, parts...), parts...), Result: core.UnitType, Msg: e.messageOf(m)})
	e.host(p.Name, p, given)
	return tup{}
}

// PlantWatchDoes lets the function given to `watch` do something, twice and at once (TestAProcessIsWatched).
var PlantWatchDoes bool

// partsGiven are a value's parts as a message or a new process holds them, those of an unknown of its set.
func (e *ev) partsGiven(v Val, ty string) []Val {
	if ty == core.UnitType {
		return []Val{integer(0)}
	}
	vs := e.entryAnswers(v, []string{ty})
	want := e.partsOf(ty)
	if len(vs) != len(want) {
		e.refuse("%s, of %d parts, is given where %s is held in %d: a fault of the compiler's", e.nameOf(v), len(vs), core.ShowSet(ty), len(want))
	}
	for i, x := range vs {
		if _, none := e.read(x).(absent); none {
			vs[i] = e.one(ir.Stmt{Op: ir.OZero, Type: want[i]}) // a slot its tag does not select, which nobody reads
		}
	}
	return vs
}

// started is `start(f(x…))`: the arguments, which who starts it computes, owe what a call of f owes, and f is a function of the program from here.
func (e *ev) started(t App, en *env) Val {
	c := t.Args[0].(App)
	name, as := e.suspend(c, en)
	f, sig := e.global(name).(clo), e.p.Sigs[name]
	for i, p := range sig.Params {
		e.ofKind(as[i], p.Type, "in argument "+strconv.Itoa(i+1)+" of "+core.ShowName(name))
	}
	as = e.header(f, as)
	e.clauseKept(sig)
	if e.cur.closed {
		return absent{}
	}
	var sets []string
	var given []Val
	for i, p := range sig.Params {
		sets = append(sets, e.partsOf(p.Type)...)
		given = append(given, e.partsGiven(as[i], p.Type)...)
	}
	n := sig.Takes
	if n == "" {
		n = core.EmptyType
	}
	e.prog.applied[name] = true
	e.prog.begins(name)
	p := e.operation(core.StartName+":"+name, emit.Prim{Args: sets, Result: e.p.Addressed(n)})
	a := e.host(p.Name, p, given)[0]
	shown := core.App(core.Name(name)) // a message names it as the program wrote it
	for range c.Args {
		shown.Kids = append(shown.Kids, core.Name("…"))
	}
	e.names[a] = core.App(core.Name("start"), shown)
	return e.addressOf(a, n)
}

// begins says f is a process's: a function of the program beside its entries.
func (p *Program) begins(f string) {
	for _, s := range p.started {
		if s == f {
			return
		}
	}
	p.started = append(p.started, f)
}

// oneThing is said before a call of the target's, where the program is run in an order drawn (ir/orders.go): another process may go first, `#yield`. A definition of the target's is ONE thing done on the outside, whatever it is made of:
// a line printed is one call of Go's and several of Windows', and nobody's line stands in the middle of another's. What is returned ends it.
func (e *ev) oneThing() func() {
	if e.inOne == 0 && e.logic == nil && !e.prog.theory && !e.cur.closed {
		e.b.Call(e.cur.Region, core.YieldName, e.operation(core.YieldName, emit.Prim{Result: core.UnitType}), nil)
	}
	e.inOne++
	return func() { e.inOne-- }
}

// PlantProcessesPrinted gives a printer the calls of a process's operations, which none has a word for (TestAProgramOfProcessesIsDecided).
var PlantProcessesPrinted bool

// NoSchedule leaves a program of processes as they are, an Unlowered, for the world of ir/world.go to run: set by the tests of ir/staged before any runs.
var NoSchedule bool

// scheduled is out with its processes made one function of each entry that starts one (ir/schedule.go), or, where the target has no table that grows, not.
func scheduled(tg *emit.Target, prefix string, out []Unit) ([]Unit, error) {
	if _, ok := tg.Prims.Get("proc/vec.push"); !ok || NoSchedule {
		return nil, &Unlowered{prefix, out}
	}
	fs := map[string]*ir.Func{}
	for _, u := range out {
		if err := ir.StepsEnd(tg, u.Func); err != nil {
			return nil, fmt.Errorf("%s, %w", core.ShowName(u.Local), err)
		}
		fs[u.def] = u.Func
	}
	if err := (&Unlowered{prefix, out}).ToP(tg); err != nil {
		return nil, err
	}
	var kept []Unit
	for _, u := range out {
		if u.body && !PlantScheduledWithoutBodies { // a function of the file, which a process calls as any
			kept = append(kept, u)
		}
		if !u.entry {
			continue
		}
		f, err := ir.Schedule(tg, fs, u.def)
		if err != nil {
			return nil, err
		}
		u.Func = f
		kept = append(kept, u)
	}
	i := slices.IndexFunc(kept, func(u Unit) bool { return u.entry })
	for _, u := range out { // what was decided of each process, said once
		if !u.entry && !u.body && i >= 0 {
			kept[i].Started = append(kept[i].Started, u)
		}
	}
	return kept, nil
}

// PlantScheduledWithoutBodies leaves the bodies out of the file of a program of processes, which calls them (TestAProgramOfProcessesHasItsBodies).
var PlantScheduledWithoutBodies bool

// Unlowered is a program of processes, decided, whose functions no target runs yet: Units has them, as the world of ir/world.go runs them.
type Unlowered struct {
	prefix string
	Units  []Unit
}

// Def is the definition a unit is of.
func (x Unit) Def() string { return x.def }

// ToP chooses the representations of its functions, as ir.Schedule asks.
func (u *Unlowered) ToP(tg *emit.Target) error {
	for _, x := range u.Units {
		if err := ir.ToP(tg, x.Func); err != nil {
			return err
		}
	}
	return nil
}

func (u *Unlowered) Error() string {
	return u.prefix + ": a program that starts processes is decided, and is not made into a program of this target's yet (docs/lowering-research.md §8)"
}
