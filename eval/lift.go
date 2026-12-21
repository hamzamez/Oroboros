package eval

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// inLifted is F̂(φ)(x), a separation inside a former as a claim of x (core/lift.go, ADR 0228): (#member "T" x "S₀" φ₀ …), T's atoms `#sepᵢ`
// each {· ∈ Sᵢ : φᵢ}. The bases are claimed by the header's own sets, so a set with no atom says nothing here.
func (e *ev) inLifted(as []Val) *ir.Prop {
	text := func(v Val) string {
		l, ok := v.(lit)
		if !ok || l.t.Kind != core.KStr {
			panic(undecided{"a set is " + kind(v)})
		}
		return l.t.Str
	}
	seps := map[string]sepSet{}
	for i := 2; i+1 < len(as); i += 2 {
		seps[core.SepAtom(i/2-1)] = sepSet{text(as[i]), as[i+1]}
	}
	return e.liftSeps(as[1], text(as[0]), seps)
}

type sepSet struct {
	base string
	phi  Val
}

func (e *ev) liftSeps(v Val, ty string, seps map[string]sepSet) *ir.Prop {
	if !strings.Contains(ty, "#sep") {
		return ir.True
	}
	if s, ok := seps[ty]; ok {
		return ir.All(e.liftSeps(v, s.base, seps), e.propOf(e.apply(s.phi, []Val{v})))
	}
	if cs := core.ProdTypes(ty); cs != nil {
		if t, ok := e.read(v).(tup); ok && len(t.vs) == len(cs) {
			var ps []*ir.Prop
			for i := range cs {
				ps = append(ps, e.liftSeps(t.vs[i], cs[i], seps))
			}
			return ir.All(ps...)
		}
		panic(undecided{"a product is " + kind(v)})
	}
	if core.IsRecord(ty) {
		r, ok := e.read(v).(rec)
		if !ok {
			panic(undecided{"a record is " + kind(v)})
		}
		ls, ts := core.RecordFields(ty)
		var ps []*ir.Prop
		for i, l := range ls {
			ps = append(ps, e.liftSeps(e.get(r, l), ts[i], seps))
		}
		return ir.All(ps...)
	}
	if el := core.ArrayElem(ty); el != "" {
		v = e.read(v)
		if g, ok := v.(graph); ok { // a literal's, element by element
			var ps []*ir.Prop
			for _, x := range g.vs {
				ps = append(ps, e.liftSeps(x, el, seps))
			}
			return ir.All(ps...)
		}
		e.logic.n++
		x := fmt.Sprintf("x%d", e.logic.n)
		i := term{&ir.Expr{K: ir.EVar, X: x}}
		in := ir.All(ir.Cmp("le", ir.Const(0), i.x), ir.Cmp("lt", i.x, e.termOf(e.length(v))))
		return &ir.Prop{K: ir.PForall, X: x, Subs: []*ir.Prop{in, e.liftSeps(e.elementAt(v, i), el, seps)}}
	}
	// A VARIANT: its constructors' payloads are of T, and the slot that holds each is of the variant at the bases, where two payloads of one
	// base share one
	if head, args, ok := core.Applied(ty); ok {
		bases := make([]string, len(args))
		for i, a := range args {
			bases[i] = baseOf(a, seps)
		}
		s := e.prog.Sums[head]
		if head == "option" {
			s = core.OptionSum()
		}
		vr, is := e.prog.variant(head + "(" + strings.Join(bases, ", ") + ")")
		t, isTup := e.read(v).(tup)
		if s == nil || !is || !isTup || len(t.vs) != len(vr.slots)+1 {
			panic(undecided{"a variant is " + kind(v)})
		}
		var ps []*ir.Prop
		payload := s.Payloads(args)
		for j, cs := range vr.of {
			for _, c := range cs {
				if !strings.Contains(payload[c.name], "#sep") {
					continue
				}
				sel := e.selects(t.vs[0], []ctor{c})
				if sel.K == ir.PFalse {
					continue
				}
				p := e.read(t.vs[j+1])
				if _, none := p.(absent); none {
					ps = append(ps, ir.Neg(sel))
					continue
				}
				ps = append(ps, ir.Any(ir.Neg(sel), e.liftSeps(p, payload[c.name], seps)))
			}
		}
		return ir.All(ps...)
	}
	panic(undecided{"a separation inside " + core.ShowSet(ty)})
}

// baseOf is a set with each separation its base.
func baseOf(ty string, seps map[string]sepSet) string {
	for strings.Contains(ty, "#sep") {
		was := ty
		for i := len(seps) - 1; i >= 0; i-- { // the highest first: #sep1 begins #sep10
			ty = strings.ReplaceAll(ty, core.SepAtom(i), seps[core.SepAtom(i)].base)
		}
		if ty == was {
			break
		}
	}
	return ty
}
