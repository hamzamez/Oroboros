package eval

import (
	"slices"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// WHAT A PROCESS IS BEGUN WITH MAY BE A FUNCTION (spec/processes.md §3). `start(e)` is e not computed here: a function of e's free variables, begun with their values, which is λ-lifting (Johnsson 1985). A definition's call
// is the case where there is nothing to do. Where what is called, or an argument, is a function, the definition begun is one of this program's making, `keep#1`, over the arguments that are values and over what the functions given hold,
// each function its text in it. So a function crosses to another process as what it holds does: a number, a text, a finished table, an address (ADR 0267 item 2); a place of the program that starts it does not.
//
// `self` is a name its header binds, so a function that says it has its writer's address, wherever it is called.

// suspended is a definition made of a call: one a base and the texts of the functions it was given.
type suspended struct {
	caps  []Val    // what the functions hold, in order
	tys   []string // each's set
	names []string // and each's name in the new definition, the one the program gave it
}

// lifting makes the one definition a started call is, of what the call's functions hold.
type lifting struct {
	e     *ev
	of    string // the process begun, for a message
	s     suspended
	depth int
	at    string // the name the value being held was written by
	want  string // the set of the parameter it is handed to, "" where it is used otherwise
}

func (l *lifting) hold(v Val, ty string) *core.Term {
	for i, w := range l.s.caps {
		if d, ok := v.(dyn); ok && w == Val(d) && l.s.tys[i] == ty {
			return core.Name(l.s.names[i])
		}
	}
	n := l.at + core.HeldSuffix
	for i := 2; slices.Contains(l.s.names, n); i++ {
		n = l.at + core.HeldSuffix + strconv.Itoa(i)
	}
	l.s.caps, l.s.tys, l.s.names = append(l.s.caps, v), append(l.s.tys, ty), append(l.s.names, n)
	return core.Name(n)
}

// PlantHeldOfNoSet holds what a function hands to a definition as of its sort alone (TestASupervisorIsADefinition).
var PlantHeldOfNoSet bool

// term is a value held as a term: a constant itself, a function its text over what it holds, and any other value a name of the new definition.
func (l *lifting) term(v Val) *core.Term {
	e := l.e
	switch w := v.(type) {
	case lit:
		return w.t
	case num:
		return core.IntLiteral(w.n.String())
	case glob:
		return core.Name(w.name)
	case clo:
		return l.function(w)
	case dyn:
		if ty := e.hostTy[w.v]; ty != "" {
			if _, ok := core.AddressOf(ty); ok {
				return l.hold(w, ty)
			}
		}
		if l.want != "" {
			return l.hold(w, l.want)
		}
		if ty := e.b.Declared(w.v); ty != "" && !strings.HasPrefix(ty, "buffer") {
			return l.hold(w, ty)
		}
		if ty, ok := map[string]string{"int": "int", "bool": "bool", "string": "string"}[e.sortOf(w)]; ok {
			return l.hold(w, ty)
		}
	case tab, rule, graph, seg: // a finished table: of the set it is declared at, and of its elements' sort where it is of none
		if t, ok := w.(tab); ok && (t.live || t.strided) {
			break
		}
		of := ""
		e.scratch(func() { of = e.sortOf(e.index(w, dyn{e.b.Fresh()})) })
		t := e.table(w)
		if d, ok := t.shape.(dyn); ok && len(t.cols) == 1 && e.tagsOf[d.v] == "" {
			if c, ok := t.cols[0].(dyn); ok {
				if l.want != "" {
					return l.hold(t, l.want)
				}
				if ty := e.b.Declared(c.v); strings.HasPrefix(ty, "array ") {
					return l.hold(t, ty)
				}
				if ty, ok := map[string]string{"int": "int", "bool": "bool", "string": "string"}[of]; ok {
					return l.hold(t, "array "+ty)
				}
			}
		}
	}
	what := e.nameOf(v)
	switch v.(type) {
	case place:
		what = "a `var` of the process that starts it"
	default:
		if k := kind(v); what != k {
			what += ", " + k
		}
	}
	e.refuse("the function given to %s holds %s, and a process has nothing of another's but numbers, texts, finished tables and addresses; a value of another kind is an argument of the definition it calls, `start(f(x))` (ADR 0267, spec/processes.md §3)",
		core.ShowName(l.of), what)
	return nil
}

// function is a function's text, closed: each variable of its scope the term of its value there.
func (l *lifting) function(c clo) *core.Term {
	if c.def != "" {
		return core.Name(c.def)
	}
	l.depth++
	defer func() { l.depth-- }()
	at, ok := l.e.rd.lams[c.lam.id]
	if !ok || at.t == nil || l.depth > 32 {
		l.e.refuse("the function given to %s is not written in the program, and a process is begun with one that is (spec/processes.md §3)", core.ShowName(l.of))
	}
	var names [][]string
	for b := at.under; b != nil; b = b.up {
		names = append(names, b.ps)
	}
	// WHAT A FUNCTION HANDS STRAIGHT TO A DEFINITION, `fn() { worker(n, p) }`, is held as an element of the set that parameter is of: owed where the process is begun, and known in it. It is the function's precondition said of what
	// it holds, and a use inside an expression says none.
	var sig *core.Sig
	if b := at.t.Closed(); b.Kind == core.KApp && b.Kids[0].Kind == core.KName && l.e.p.Defs[b.Kids[0].Name] != nil && !PlantHeldOfNoSet {
		sig = l.e.p.Sigs[b.Kids[0].Name]
	}
	var walk func(t *core.Term, inner int) *core.Term
	walk = func(t *core.Term, inner int) *core.Term {
		switch t.Kind {
		case core.KBound:
			if t.Depth < inner {
				return t
			}
			d := t.Depth - inner
			l.at = ""
			if d < len(names) && t.Index < len(names[d]) {
				l.at = names[d][t.Index]
			}
			return l.term(c.env.at(d, t.Index))
		case core.KName:
			if w := map[string]string{core.ReceiveName: "receive", core.WatchName: "watch"}[t.Name]; w != "" {
				l.e.refuse("the function given to %s says `%s`, of the messages of the process that wrote it, and another runs it: put what it does in a definition with its own `receive M` (ADR 0272)", core.ShowName(l.of), w)
			}
			return t
		}
		if len(t.Kids) == 0 {
			return t
		}
		if t.Kind == core.KFn {
			inner++
		}
		u, same := *t, true
		u.Kids = make([]*core.Term, len(t.Kids))
		for i, k := range t.Kids {
			l.want = ""
			if sig != nil && t == at.t.Closed() && i > 0 && i <= len(sig.Params) && k.Kind == core.KBound && sig.Params[i-1].Arrow == nil {
				if ty := sig.Params[i-1].Type; ty != "any" && ty != core.UnstatedResult {
					l.want = ty
				}
			}
			u.Kids[i] = walk(k, inner)
			same = same && u.Kids[i] == k
		}
		if same {
			return t
		}
		return &u
	}
	return walk(at.t, 0)
}

// suspend is the definition a started call is, and the arguments it is begun with: the call's own where it is a definition's with no function among its arguments.
func (e *ev) suspend(c App, en *env) (string, []Val) {
	name, f := "", Val(nil)
	if g, ok := c.F.(Glob); ok {
		f = e.global(g.Name)
	} else {
		f = e.eval(c.F, en)
	}
	fn, ok := f.(clo)
	if !ok {
		e.refuse("`start` is given a call of a definition or of a function, which the new process makes, `start(f(x))`, and what is called here is %s (spec/processes.md §3)", kind(f))
	}
	as := e.evals(c.Args, en)
	if m, bs, is := e.memberOf(fn, as); is && !core.PlantGivenClauseIsItsName { // what it takes may be a set that it is given
		fn, as = m.(clo), bs
	}
	name = fn.def
	sig := e.p.Sigs[name]
	if len(fn.lam.Params) != len(as) {
		e.refuse("`start(%s(…))`: %s takes %d argument(s), and is given %d", startedName(fn), startedName(fn), len(fn.lam.Params), len(as))
	}
	if name != "" && (sig == nil || len(sig.Params) != len(as)) {
		e.refuse("`start(%s(…))`: %s says no sets of what it takes, and what a process is begun with is asked of them (spec/processes.md §3)", core.ShowName(name), core.ShowName(name))
	}
	if name != "" && !slices.ContainsFunc(sig.Params, func(p core.SigParam) bool { return p.Arrow != nil }) {
		return name, as
	}
	l := &lifting{e: e, of: "start"}
	if name != "" {
		l.of = name
	}
	made := &core.Sig{Result: core.UnitType}
	var ps []string
	var given []Val
	call := []*core.Term{l.function(fn)}
	for i, a := range as {
		if name != "" && sig.Params[i].Arrow == nil {
			p := sig.Params[i]
			ps, given, made.Params = append(ps, p.Name), append(given, a), append(made.Params, p)
			call = append(call, core.Name(p.Name))
			continue
		}
		if fv, ok := a.(clo); ok {
			call = append(call, l.function(fv))
		} else {
			call = append(call, l.term(a))
		}
	}
	for i, v := range l.s.caps {
		n := l.s.names[i]
		ps, given, made.Params = append(ps, n), append(given, v), append(made.Params, core.SigParam{Name: n, Type: l.s.tys[i]})
	}
	if name != "" {
		made.Takes = sig.Takes
	} else {
		made.Takes = e.takesOf(call[0])
	}
	d := core.Fn(ps, core.App(call[0], call[1:]...))
	text := d.String()
	key := made.Takes + "|" + strings.Join(l.s.tys, "|") + "|" + text
	if n, ok := e.prog.suspended[key]; ok {
		return n, given
	}
	base := name
	if base == "" {
		base = e.fname
	}
	n := base + core.BegunSuffix + strconv.Itoa(len(e.prog.suspended)+1)
	if e.prog.begunText += len(text); len(e.prog.suspended) >= 1000 || e.prog.begunText > 1<<20 { // each may be twice the last
		e.refuse("`start(%s(…))`: a process begins one with a larger function, and that another, without end: a function given to a process that begins itself is one of finitely many (spec/processes.md §3)", startedName(fn))
	}
	if e.prog.suspended == nil {
		e.prog.suspended = map[string]string{}
	}
	e.prog.suspended[key] = n
	e.p.Defs[n], e.p.Sigs[n] = d, made
	return n, given
}

func startedName(f clo) string {
	if f.def != "" {
		return core.ShowName(f.def)
	}
	return "f"
}

// takesOf is what a function begun as a process takes: what the definition its body is a call of takes, which is a call under the same clause, and nothing where it is another expression.
func (e *ev) takesOf(t *core.Term) string {
	for t.Kind == core.KFn {
		t = t.Kids[0]
	}
	if t.Kind == core.KApp && t.Kids[0].Kind == core.KName {
		if s := e.p.Sigs[t.Kids[0].Name]; s != nil {
			return s.Takes
		}
	}
	return ""
}

// underClause refuses a call of a function with a clause but under the same one: what it receives is its process's own (ADR 0272). Asked where the call is made, since a function given to a process is called in that process and not where it is written.
func (e *ev) underClause(f clo) {
	s := e.p.Sigs[f.def]
	if s != nil && s.Takes == e.messages {
		e.clauseKept(s)
	}
	if f.def == "" || s == nil || s.Takes == "" || s.Takes == e.messages || e.logic != nil || core.PlantClauseUnasked {
		return
	}
	own := "which takes none"
	if e.messages != "" {
		own = "which takes " + core.ShowSet(e.messages)
	}
	n, in := core.ShowName(f.def), e.fname
	begun := n + "("
	if m, ok := strings.CutSuffix(n, ")"); ok { // a member, newest(Int), is called newest(Int, …)
		begun = m + ", "
	}
	if e.entryOf != "" {
		in = e.entryOf
	}
	e.refuse("%s takes messages of %s, and is called in %s, %s: a function's messages are its process's own, so one that takes others is begun as a process, `start(%s…))` (ADR 0272)", n, core.ShowSet(s.Takes), core.ShowName(in), own, begun)
}
