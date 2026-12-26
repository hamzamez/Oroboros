package eval

import (
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// EACH COPY OF A DEFINITION IS NUMBERED, and its arguments kept with it, so that one whose header states no sets is proven once at what its calls give (ir/copies.go). The evaluator writes an argument's set but for
// what the IR is to say, the type and the facts of a value: `record{at: ·; of: ·}`, each · a value.

// hole is a value's place in a set, which the IR writes.
const hole = "\x00"

// copyOf begins a copy of def at arguments as, and is what ends it.
func (e *ev) copyOf(def string, as []Val) func() {
	if PlantProvenEachCopy || e.logic != nil || e.cur.closed || e.believed || e.prog.checked || e.prog.normal || e.prog.theory || e.prog.factored || e.byCode != nil {
		return func() {}
	}
	was := e.copy
	c := ir.Copy{Of: def, In: was}
	if d := e.p.Defs[def]; d != nil && d.Kind == core.KFn && len(d.Params) == len(as) && e.prog.logicKind(def) == "" && !core.IsLifted(def) && e.prog.paths(def) >= e.prog.asksFrom() {
		sig := e.p.Sigs[def]
		for i, a := range as {
			if sig != nil && len(sig.Params) == len(as) {
				if q := sig.Params[i]; q.Arrow != nil {
					c.Set = nil
					break
				} else if stated(q) { // its own, which the call owes
					c.Set = append(c.Set, "")
					continue
				}
			}
			s, ok := e.setAt(a, &c)
			if !ok {
				c.Set = nil
				break
			}
			c.Set = append(c.Set, s)
		}
		if c.Set == nil {
			c.Args, c.Consts = nil, nil
		}
	}
	e.copies = append(e.copies, c)
	e.copy = len(e.copies)
	return func() { e.copy = was }
}

func stated(q core.SigParam) bool {
	return q.Arrow == nil && q.Type != "" && q.Type != "any" && q.Type != core.UnstatedResult
}

// setAt is an argument's set, false where it is none the evaluator writes: a function, a variant, a place.
func (e *ev) setAt(a Val, c *ir.Copy) (string, bool) {
	value := func(v ir.V, k *big.Int) (string, bool) {
		c.Args, c.Consts = append(c.Args, v), append(c.Consts, k)
		return hole, true
	}
	each := func(vs []Val, pre func(i int) string, sep string) (string, bool) {
		var out []string
		for i, v := range vs {
			s, ok := e.setAt(v, c)
			if !ok {
				return "", false
			}
			out = append(out, pre(i)+s)
		}
		return strings.Join(out, sep), true
	}
	switch a := a.(type) {
	case dyn:
		if e.tagsOf[a.v] != "" || e.tagOf(a) != "" {
			return "", false
		}
		return value(e.name(a.v), nil)
	case lit:
		if n, ok := intOf(a); ok {
			return value(-1, n)
		}
		switch a.t.Kind {
		case core.KStr:
			return "string", true
		case core.KBool:
			return "bool", true
		}
	case num:
		return value(-1, a.n)
	case rec:
		s, ok := each(a.vs, func(i int) string { return a.labels[i] + ": " }, "; ")
		return "record{" + s + "}", ok
	case tup:
		if a.rel == nil && !e.variantTuple(a) {
			s, ok := each(a.vs, func(int) string { return "" }, ", ")
			return "prod(" + s + ")", ok
		}
	case tab:
		if d, ok := a.shape.(dyn); ok && !a.live && !a.strided && len(a.cols) == 1 && e.tagsOf[d.v] == "" {
			if v, ok := a.cols[0].(dyn); ok && v.v >= 0 {
				return value(e.name(v.v), nil)
			}
		}
	}
	return "", false
}

// provesAt is whether a definition's claims are proven at the sets its calls give its parameters, "" one its header states.
func (p *Program) provesAt(name string, sets []string) bool {
	def := p.Defs[name]
	text := p.reads(name) + "\x00at " + strings.Join(sets, ", ")
	if ok, asked := p.standingAt[text]; asked {
		return ok
	}
	if p.standingAt == nil {
		p.standingAt = map[string]bool{}
	}
	defer p.led.apart()()
	ok := p.theorem(name, text, func() bool {
		was, had := p.Sigs[name]
		s := core.Sig{Result: "any", Unstated: true}
		if had && was != nil {
			s = *was
			s.Params = append([]core.SigParam(nil), was.Params...)
		} else {
			for _, n := range def.Params {
				s.Params = append(s.Params, core.SigParam{Name: n, Type: "any", Unstated: true})
			}
		}
		for i, t := range sets {
			if t != "" {
				s.Params[i].Type, s.Params[i].Unstated = t, false
			}
		}
		p.Sigs[name] = &s
		defer func() {
			if had {
				p.Sigs[name] = was
			} else {
				delete(p.Sigs, name)
			}
		}()
		return p.proveWhole(name)
	})
	p.standingAt[text] = ok
	return ok
}

// tellCopies tells the builder the copies staged, before it finishes the function they are in.
func (e *ev) tellCopies() {
	if len(e.copies) > 0 {
		e.b.Copies(&ir.Copies{All: e.copies, ProveAt: e.prog.provesAt})
	}
}
