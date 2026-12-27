package eval

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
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
	bad        string // why its calls are not closed
	kinds      []string
	answers    []string
	like       []*body  // the bodies of its text, each at kinds of its own
	lens, long []string // how long each table it is given is, and each it answers
	said       []string // of each parameter, the set its header says
	free       bool     // what it is given has no kind, and it has what it asks
	sets       []string // what it answers, decided
	f          *ir.Func // as completed
	leg        *ir.Legality
}

// closing is an entry's bodies, each after those it calls.
type closing struct {
	root  *ir.Region                 // the entry as staged
	long  func(name string) []string // how long the tables are that a body answers
	open  map[string]bool            // the definitions staged at their calls
	of    map[string]*body
	order []*body
	// complete takes them through the passes, before the entry is finished
	complete func(root *ev, r *ir.Region) error
}

// Bodies counts the bodies staged and the calls closed, for a test.
var Bodies struct{ Staged, Calls, Entries, Opened tally.N }

// unproven is the definitions whose bodies do not stand under their headers, each with why.
type unproven struct{ of map[string]error }

func (u *unproven) Error() string {
	var ss []string
	for d, err := range u.of {
		ss = append(ss, d+": "+err.Error())
	}
	sort.Strings(ss)
	return strings.Join(ss, "\n   ")
}

// closedly compiles a program with each definition's body staged once, and says whether it stands. A definition whose body does not stand under its header is staged at its calls, and the others stay
// (modular-research §4 item 3): what is staged there only grows, so it ends, at the program with no call closed.
func closedly(tg *emit.Target, note func(string), try func(how attempt, note func(string)) error) bool {
	for open := map[string]bool{}; ; {
		var said []string
		at := time.Now()
		err := try(attempt{closed: true, open: open}, func(s string) { said = append(said, s) })
		if err == nil {
			for _, s := range said {
				if note != nil {
					note(s)
				}
			}
			return true
		}
		var o *unproven
		anew := false
		if errors.As(err, &o) {
			for d := range o.of {
				anew = anew || !open[d]
				open[d] = true
			}
		}
		trace("closed: an attempt of %v, %d opened: %v", time.Since(at).Round(time.Millisecond), len(open), err)
		ir.ForgetBlocked(tg)
		if !anew {
			Bodies.Opened.Inc()
			return false
		}
	}
}

// blame says which definitions are to be staged at their calls for a function of def, whose region r is, to stand: what a claim that does not follow is made of, and where it is no claim, the function and what it calls.
func (c *closing) blame(un *unproven, def string, r *ir.Region, err error) {
	byName := map[string]*body{}
	for _, b := range c.order {
		byName[b.name] = b
	}
	var n *ir.NotFollows
	if errors.As(err, &n) {
		for _, name := range n.Calls {
			if b := byName[name]; b != nil {
				un.of[b.def] = err
			} else if name == "" && def != "" {
				un.of[def] = err
			}
		}
		if len(un.of) > 0 {
			return
		}
	}
	if def != "" {
		un.of[def] = err
	}
	if r == nil {
		return
	}
	(&ir.Func{Body: r}).Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			if b := byName[r.Stmts[i].Name]; r.Stmts[i].Op == ir.OCall && b != nil {
				un.of[b.def] = err
			}
		}
	})
}

// closedCall is a call of a definition as a call: false where its body is to be staged here.
func (e *ev) closedCall(f clo, as []Val) (Val, bool) {
	c := e.prog.closing
	if c == nil || f.env != nil || e.logic != nil || e.cur.closed || e.given_ || e.valued || e.inRun || e.byCode != nil || len(e.locks) > 0 || c.open[f.def] || core.IsLifted(f.def) || e.entryOf == "" {
		return nil, false
	}
	if sig := e.p.Sigs[f.def]; sig != nil {
		for _, q := range sig.Params {
			if q.Arrow != nil {
				return nil, false
			}
		}
	}
	lent := e.modes(f.def, f)
	var key strings.Builder
	key.WriteString(f.def)
	vs := make([]Val, len(as))
	for i, a := range as {
		if lent != nil && lent(i) {
			return nil, false
		}
		v, ok := e.asGiven(a)
		if !ok {
			return nil, false
		}
		vs[i] = v
	}
	var args []ir.V
	for _, v := range vs {
		key.WriteString("|")
		if _, ok := e.remade(v, &key, func(d dyn) dyn { args = append(args, e.name(d.v)); return d }); !ok {
			return nil, false
		}
	}
	b := c.of[key.String()]
	if b == nil {
		trace("closed: at %s", key.String())
		b = e.prog.bodyOf(e, f, vs)
		c.of[key.String()] = b
		if b.bad == "" {
			c.order = append(c.order, b)
			Bodies.Staged.Inc()
		} else {
			trace("closed: %s is staged at its calls: %s", f.def, b.bad)
		}
	}
	if b.bad != "" || e.cur.closed {
		return nil, false
	}
	Bodies.Calls.Inc()
	e.hostN++
	res := e.b.Call(e.cur.Region, b.name, e.tg.Prims.At(b.name), args)
	i := 0
	v, _ := e.remade(b.val, nil, func(d dyn) dyn {
		r := dyn{res[i]}
		e.knows(r.v, b.e, d.v)
		i++
		return r
	})
	return v, true
}

// asGiven is an argument as a call gives it: an integer, a text and a table are values.
func (e *ev) asGiven(v Val) (Val, bool) {
	each := func(vs []Val) ([]Val, bool) {
		out := make([]Val, len(vs))
		for i, x := range vs {
			y, ok := e.asGiven(x)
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
		if len(a.vs) == 0 {
			return a, true
		}
		return e.table(a), true
	case rule:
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
		if len(a.vs) > 0 {
			return nil, false
		}
		say("[]")
		return a, true
	case tab:
		if a.live || a.strided || !shapeKept(a.shape) {
			return nil, false
		}
		say("[%s %d ", kind(a.shape), len(a.cols))
		cols, ok := each(a.cols)
		say("]")
		return tab{shape: a.shape, cols: cols}, ok
	}
	return nil, false
}

// shapeKept says a table's element's shape names no value of the evaluator's that made it.
func shapeKept(v Val) bool {
	switch a := v.(type) {
	case dyn:
		return a.v == -1
	case tup:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !shapeKept(x) })
	case rec:
		return !slices.ContainsFunc(a.vs, func(x Val) bool { return !shapeKept(x) })
	case lit, absent:
		return true
	}
	return false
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
}

// bodyOf stages f at values as.
func (p *Program) bodyOf(o *ev, f clo, as []Val) (b *body) {
	b = &body{def: f.def, name: p.bodyName(f.def)}
	e := p.ev(nil)
	b.e, b.region = e, &region{Region: &ir.Region{T: ir.TYield}, kept: true}
	e.cur, e.fname, e.entryOf, e.defs = b.region, b.name, f.def, 1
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
	for i, a := range as {
		in[i], _ = o.remade(a, nil, func(d dyn) dyn {
			v := e.b.Fresh()
			b.params = append(b.params, v)
			e.knows(v, o, d.v)
			return dyn{v}
		})
		if d, ok := in[i].(dyn); ok && i < len(f.lam.Params) {
			e.nameBound(d.v, f.lam.Params[i])
			if sig != nil && len(sig.Params) == len(as) { // owed at each call, and so known here (header)
				b.said = append(b.said, make([]string, len(b.params)-len(b.said))...)
				b.said[len(b.params)-1] = p.denotes(sig.Params[i].Type)
			}
		}
	}
	e.given(f.def, in)
	v := e.eval(f.lam.Body, &env{in, f.env})
	if e.cur.closed {
		b.bad = "it does not come back"
		return
	}
	v, ok := e.asGiven(e.settled(v))
	if ok {
		b.val, ok = e.remade(v, nil, func(d dyn) dyn { b.outs = append(b.outs, d.v); return d })
	}
	if !ok {
		b.bad = "what it answers is " + kind(v)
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
		if len(tys) == len(b.outs) {
			for j, x := range b.outs {
				if t := p.denotes(tys[j]); strings.HasPrefix(t, "array int ") && ir.KindOf(t) == "array int" {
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
	q := emit.Prim{Name: b.name, Kind: "expr", Program: true, Result: "any", Form: p.Target.CallOf(b.name, len(b.params))}
	if len(b.outs) > 1 {
		q.Result = ""
		for range b.outs {
			q.Results = append(q.Results, "any")
		}
	}
	p.Target.SetPrim(b.name, q)
	return
}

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

func (p *Program) bodyName(def string) string {
	n := p.prefix + "-" + strings.TrimSuffix(strings.NewReplacer(".", "-", "/", "-").Replace(def), core.OwnSuffix)
	if p.bodyNames == nil {
		p.bodyNames = map[string]int{}
	}
	if p.bodyNames[n]++; p.bodyNames[n] > 1 {
		return fmt.Sprintf("%s-%d", n, p.bodyNames[n])
	}
	return n
}

// CloseCalls is whether a program's calls are closed: ORO_CLOSED, while it is built.
var CloseCalls = os.Getenv("ORO_CLOSED") != ""

func init() { ir.ZeroRead = CloseCalls }

// infer finds what each body is given and answers, the entry staged as root over params: the kinds first, then the sets.
func (p *Program) infer(root *ev, params []ir.V, r *ir.Region) error {
	c := p.closing
	if len(c.order) == 0 {
		return nil
	}
	byName := map[string]*body{}
	for _, b := range c.order {
		byName[b.name] = b
		b.kinds, b.like = make([]string, len(b.params)), []*body{b}
	}
	// one staged for a body that is itself staged at its calls may have no other
	reached := map[*body]bool{}
	var reach func(r *ir.Region)
	reach = func(r *ir.Region) {
		(&ir.Func{Body: r}).Walk(func(r *ir.Region) {
			for i := range r.Stmts {
				if b := byName[r.Stmts[i].Name]; r.Stmts[i].Op == ir.OCall && b != nil && !reached[b] {
					reached[b] = true
					reach(b.region.Region)
				}
			}
		})
	}
	reach(r)
	c.order = slices.DeleteFunc(c.order, func(b *body) bool { return !reached[b] })
	callers := func() []*body {
		out := append([]*body{{def: root.entryOf, name: root.fname, e: root, region: &region{Region: r}, params: params}}, slices.Clone(c.order)...)
		slices.Reverse(out[1:])
		return out
	}
	tell := func(g *body, call *ir.Stmt, results []string) bool {
		anew := false
		for j, v := range call.Res {
			if j < len(results) && ir.Typed_(results[j]) && g.e.b.Declared(v) != results[j] {
				g.e.b.Declare(v, results[j])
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
		for j, v := range b.params {
			if t := ir.KindOf(types[v]); ir.Typed_(t) && !p.Target.IsEmptyInterface(t[strings.LastIndex(t, " ")+1:]) { // what it does not say, or that anything will do, is no use of it
				q.Args[j] = t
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
					trace("closed: %s is freed: given %q, asks %q", b.name, b.kinds, p.Target.Prims.At(b.name).Args)
					for j, k := range p.Target.Prims.At(b.name).Args {
						if k == "" && !ir.Typed_(b.kinds[j]) { // nobody makes it and nobody reads it: the slot of a constructor not made, or a table of nothing, handed on
							k = strings.TrimSuffix(b.kinds[j], "any") + "int"
							for _, t := range p.Target.Implements["any"] { // a host's operation on anything may still be told of it
								if k == "int" && p.Target.IsEmptyInterface(t) {
									k = t
								}
							}
						}
						if !ir.Typed_(b.kinds[j]) && k != "" {
							b.kinds[j] = k
							b.e.b.Declare(b.params[j], k)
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
					b.e.b.Declare(b.params[j], t)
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
	return p.hullsOf(callers(), byName, calls, tell)
}

// another is b's text again, of kinds of its own.
func (p *Program) another(b *body) *body {
	n := *b
	n.name, n.kinds, n.answers, n.free = p.bodyName(b.def), make([]string, len(b.params)), nil, false
	e := *b.e
	e.b, e.fname = b.e.b.Clone(), n.name
	n.e = &e
	r := *b.region
	r.Region = ir.CloneRegion(b.region.Region)
	n.region = &r
	for _, v := range b.params {
		e.b.Declare(v, "any")
	}
	q := p.Target.Prims.At(b.name)
	q.Name, q.Form = n.name, p.Target.CallOf(n.name, len(b.params))
	p.Target.SetPrim(n.name, q)
	return &n
}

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
		for _, k := range g.kinds {
			s.given, s.lens = append(s.given, ir.Unmade(k)), append(s.lens, ir.Unmade("int"))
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
				g.e.b.Declare(v, s.given[j])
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
		answers, lens := ir.SetsIn(p.Target, f, func(name string, sets, lens []string) {
			b := byName[name]
			if b == nil {
				return
			}
			t := of[b]
			anew := !t.live
			t.live = true
			for j, x := range sets {
				if j < len(b.said) {
					x = ir.Within(x, b.said[j])
				}
				y, grew := ir.JoinSets(p.Target, t.given[j], x, t.grew)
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
			y, grew := ir.JoinSets(p.Target, s.answers[j], x, s.grew)
			s.answers[j], anew = y, anew || grew
			if lens[j] != "" {
				y, grew = ir.JoinSets(p.Target, s.long[j], lens[j], s.grew)
				s.long[j], anew = y, anew || grew
			}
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
				g.e.b.Declare(v, s.given[j])
			}
		}
		g.lens, g.long = s.lens, s.long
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
		answers, lens := ir.SetsIn(p.Target, f, func(name string, sets, lens []string) {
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
		if i > 0 {
			out(g, "answers", answers, lens, of[g].answers, g.long)
		}
	}
	return bad
}

// complete takes each body through the decision and the representations, callees first.
func (p *Program) complete(root *ev, r *ir.Region, sigs []*core.Sig, note func(ir.Note), finish func(*body) error) error {
	c := p.closing
	p.closing = nil
	defer func() { p.closing = c }()
	byName := map[string]*body{}
	tell := func(e *ev, r *ir.Region) {
		(&ir.Func{Body: r}).Walk(func(r *ir.Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == ir.OCall && byName[s.Name] != nil {
					for j, v := range s.Res {
						if j < len(byName[s.Name].sets) {
							e.b.Declare(v, byName[s.Name].sets[j])
						}
					}
				}
			}
		})
	}
	long := func(name string) []string {
		if b := byName[name]; b != nil {
			return b.long
		}
		return nil
	}
	c.long = long
	un := &unproven{of: map[string]error{}}
	for _, b := range c.order {
		if err := func() error {
			tell(b.e, b.region.Region)
			f, err := p.finished(b.e, b.name, b.params, b.region.Region)
			if err != nil {
				return err
			}
			ir.KnowLens(p.Target, f, b.lens, long)
			if b.f, b.leg, err = ir.Complete(p.Target, f, nil, sigs, false, note); err != nil {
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
				return err
			}
			if err := finish(b); err != nil {
				return err
			}
			ir.KeepBody(p.Target, b.f)
			return nil
		}(); err != nil {
			c.blame(un, b.def, b.region.Region, err)
		}
		byName[b.name] = b
	}
	if len(un.of) > 0 {
		return un
	}
	tell(root, r)
	return nil
}

// sizes are the bodies by how much of the program their copies were, for a trace.
func (c *closing) sizes() string {
	var ns []string
	for _, b := range c.order {
		ns = append(ns, b.name)
	}
	sort.Strings(ns)
	return strings.Join(ns, " ")
}
