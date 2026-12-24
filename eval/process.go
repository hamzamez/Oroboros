package eval

import (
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

// clause is what the process of the code being staged takes, "" where nothing is said.
func (e *ev) clause() string {
	if s := e.p.Sigs[e.entryOf]; s != nil {
		return s.Takes
	}
	return ""
}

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

// received is `#receive()`: a call whose results are an unknown of M.
func (e *ev) received() Val {
	m := e.clause()
	if m == "" {
		e.refuse("`receive` in a function whose header does not say what its process takes, `receive M` (ADR 0272)")
	}
	p := e.operation(core.ReceiveName+":"+m, emit.Prim{Results: e.partsOf(m)})
	var vs []ir.V
	v := e.unknown(m, &vs)
	e.hostN++ // another process may have run: what a slot held may be written from here
	e.b.Call(e.cur.Region, p.Name, p, nil)
	if n := len(e.cur.Stmts); n > 0 && !e.cur.closed {
		e.cur.Stmts[n-1].Res, e.cur.Stmts[n-1].Line = vs, e.line
	}
	return v
}

// address is a value of Address(m).
func (e *ev) addressOf(v ir.V, m string) Val { return e.known(v, core.AddressIn(m)) }

// processOp is a call of one of the language's functions of processes.
func (e *ev) processOp(name string, as []Val) (Val, bool) {
	switch name {
	case core.ReceiveName:
		return e.received(), true
	case core.PassName:
		e.host(name, e.operation(name, emit.Prim{Result: core.EmptyType}), nil)
		return absent{}, true
	case core.SelfName:
		m := e.clause()
		if m == "" { // a definition with a clause decided alone, or an entry with none
			m = core.EmptyType
		}
		p := e.operation(name+":"+m, emit.Prim{Result: core.AddressIn(m), Pure: true})
		return e.addressOf(e.host(p.Name, p, nil)[0], m), true
	case core.SendName:
		return e.sent(as), true
	}
	return nil, false
}

// sent is `send(a, m)`: m, an element of a's set, put at the end of what a's process is sent.
func (e *ev) sent(as []Val) Val {
	if len(as) != 2 {
		e.refuse("`send` takes two arguments, whom and what, `send(a, m)`, and is given %d", len(as))
	}
	a, ok := e.read(as[0]).(dyn)
	n := ""
	if ok {
		n, ok = core.AddressOf(e.hostTy[a.v])
	}
	if !ok {
		e.refuse("in argument 1 of send: %s is %s, and an address is required here, `Address(M)`: what `start` gives, or `self` (ADR 0270)", e.nameOf(as[0]), e.setOfVal(as[0]))
	}
	m := as[1]
	e.ofKind(m, n, "in argument 2 of send")
	m = e.intoSet(m, n, "send", "m")
	if e.cur.closed {
		return tup{}
	}
	p := e.operation(core.SendName+":"+n, emit.Prim{Args: append([]string{core.AddressIn(n)}, e.partsOf(n)...), Result: core.UnitType})
	e.host(p.Name, p, append([]Val{a}, e.partsGiven(m, n)...))
	return tup{}
}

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
	g := c.F.(Glob)
	f, isClo := e.global(g.Name).(clo)
	sig := e.p.Sigs[g.Name]
	if !isClo || sig == nil || len(f.lam.Params) != len(c.Args) {
		e.refuse("`start(%s(…))`: %s takes %d argument(s), and is given %d", core.ShowName(g.Name), core.ShowName(g.Name), len(f.lam.Params), len(c.Args))
	}
	as := e.evals(c.Args, en)
	for i, p := range sig.Params {
		e.ofKind(as[i], p.Type, "in argument "+strconv.Itoa(i+1)+" of "+core.ShowName(g.Name))
	}
	as = e.header(f, as)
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
	e.prog.applied[g.Name] = true
	e.prog.begins(g.Name)
	p := e.operation(core.StartName+":"+g.Name, emit.Prim{Args: sets, Result: core.AddressIn(n)})
	a := e.host(p.Name, p, given)[0]
	shown := core.App(core.Name(g.Name)) // a message names it as the program wrote it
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

// PlantProcessesPrinted gives a printer the calls of a process's operations, which none has a word for (TestAProgramOfProcessesIsDecided).
var PlantProcessesPrinted bool

// Unlowered is a program of processes, decided, whose functions no target runs yet: Units has them, as the world of ir/world.go runs them.
type Unlowered struct {
	prefix string
	Units  []Unit
}

func (u *Unlowered) Error() string {
	return u.prefix + ": a program that starts processes is decided, and is not made into a program of this target's yet (docs/lowering-research.md §8)"
}
