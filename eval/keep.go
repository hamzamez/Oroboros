package eval

import (
	"fmt"
	"os"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/ir"
)

// keeping is what makes a function the host keeps: its body at the claim's unknowns, over the slots, through the whole pipeline.
func (p *Program) keeping(sigs []*core.Sig, note func(string)) {
	p.keep = func(o *ev, name, q string, f Val, d core.CallbackDecl, cs emit.CallbackSig, held map[int]slot) (err error) {
		sig := &core.Sig{Result: d.Result}
		ns := make([]string, len(d.Params))
		for i, ty := range d.Params {
			ns[i] = fmt.Sprintf("p%d", i)
			if i < len(d.Names) {
				ns[i] = d.Names[i]
			}
			sig.Params = append(sig.Params, core.SigParam{Name: ns[i], Type: ty})
		}
		e := p.ev(sig)
		e.fname = name
		defer func() {
			switch x := recover().(type) {
			case nil:
			case refusal:
				err = fmt.Errorf("%s", x.msg)
			case ir.Refused:
				err = fmt.Errorf("lowering: %s", x.Msg)
			default:
				panic(x)
			}
		}()
		body := &region{Region: &ir.Region{T: ir.TYield}, kept: true} // a function the host keeps: it runs at each of its calls
		e.cur = body
		e.nloc = o.nloc
		for l, s := range held {
			e.store[l] = s
		}
		for l, v := range o.store { // what is static already
			if s, ok := v.(slot); ok {
				e.store[l] = s
			}
		}
		var params []ir.V
		var as []Val
		for _, ty := range d.Params {
			as = append(as, e.unknown(ty, &params))
		}
		if w := cs.Given(ns); w != nil {
			e.holds(e.over(q+"#given", w, ns), as, q, true)
			for i, c := range whole(w) {
				if !core.HasFormula(c) {
					e.assumed(e.over(fmt.Sprintf("%s#given%d", q, i), c, ns), as)
				}
			}
		}
		v := e.apply(f, as)
		if body.closed {
			body.T = ir.TUnreachable
		} else {
			v = e.in(v, d.Result, q, "its result")
			for _, a := range e.results(v) {
				body.Args = append(body.Args, e.atom(a))
			}
		}
		e.top(body.Region)
		ir.StripBlockArgsIn(body.Region) // a function the host keeps is no entry factored (factor.go): its marks bare
		ir.Prune(p.Target, body.Region, params)
		fn, err := e.b.Finish(name, params, body.Region)
		if err != nil {
			return err
		}
		if w := os.Getenv("ORO_IRA"); w != "" {
			os.WriteFile(w+".cb", []byte(ir.Print(&ir.Program{Target: p.Target.Name, Stage: ir.StageA, Funcs: []*ir.Func{fn}})), 0o644)
		}
		return ir.KeepCallback(p.Target, fn, sig, sigs, q, p.outlineAt("llvm"), func(n ir.Note) {
			if note != nil && n.Text != "" {
				note(n.Text)
			}
		})
	}
}
