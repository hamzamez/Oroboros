package eval

import (
	"fmt"
	"sort"
	"strings"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
	"oroboros/ir/golang"
	"oroboros/ir/java"
	"oroboros/ir/js"
	"oroboros/ir/llvm"
)

// Unit is an entry point compiled.
type Unit struct {
	Name string
	Func *ir.Func
	Code string
}

// Compile takes every entry point of a program through staging, the decision, the representations and the target's printer.
func Compile(tg *emit.Target, r *core.Resolved, prefix string, checked bool, note func(string)) ([]Unit, error) {
	backend, err := tg.ResolveBackend()
	if err != nil {
		return nil, err
	}
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, err
	}
	if err := env.CheckProgram(r.Terms); err != nil {
		return nil, err
	}
	if err := r.CheckAddresses(tg); err != nil {
		return nil, err
	}
	p := New(tg, r)
	p.env = env
	var sigs []*core.Sig
	for _, s := range r.Sigs {
		sigs = append(sigs, s)
	}
	var out []Unit
	p.keeping(sigs, note)
	if err := p.Claims(); err != nil {
		return nil, err
	}
	for _, q := range r.Exports {
		local := strings.TrimSuffix(q[strings.LastIndex(q, ".")+1:], core.OwnSuffix)
		u := Unit{Name: prefix + "-" + local}
		if d := r.Defs[q]; r.Sigs[q] == nil && d != nil && d.Kind == core.KFn && len(d.Params) > 0 && !core.IsTupleBinder(d.Params[0]) {
			return nil, fmt.Errorf("%s: its parameter %s states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)", u.Name, core.ShowName(d.Params[0]))
		}
		if s := r.Sigs[q]; s != nil {
			for _, x := range s.Params {
				if x.Type == "" || x.Type == "any" {
					return nil, fmt.Errorf("%s: its parameter %s states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)", u.Name, core.ShowName(x.Name))
				}
			}
		}
		if _, err := ir.EntryHeader(tg, u.Name, r.Sigs[q]); err != nil {
			return nil, err
		}
		f, sig, err := p.Entry(q, u.Name)
		if err != nil {
			return nil, err
		}
		f, leg, err := ir.Complete(tg, f, sig, sigs, checked, func(n ir.Note) {
			if note != nil && n.Text != "" {
				note(n.Text)
			}
		})
		if err != nil {
			return nil, err
		}
		if err := ir.AddressInferred(tg, u.Name, r.Sigs[q], f); err != nil {
			return nil, err
		}
		if err := leg.RefusalUnder(u.Name, tg, checked); err != nil {
			return nil, err
		}
		if err := leg.SizeRefusal(u.Name, tg); err != nil {
			return nil, err
		}
		if note != nil && (leg.Ops > 0 || leg.Loops > 0) {
			note(fmt.Sprintf("%s: %d of %d integer operations bounded; %d of %d loop(s) proven terminating", u.Name, leg.Proven, leg.Ops, leg.Halts, leg.Loops))
		}
		ir.SelectShifts(tg, f)
		switch backend {
		case "go":
			u.Code, err = golang.FromFunc(tg, f)
		case "js":
			u.Code, err = js.FromFunc(tg, f)
		case "java":
			u.Code, err = java.FromFunc(tg, f)
		case "llvm":
			u.Code, err = llvm.FromFunc(tg, f)
		default:
			return nil, fmt.Errorf("no code generator for backend %q", backend)
		}
		if err != nil {
			return nil, err
		}
		u.Func = f
		out = append(out, u)
	}
	if err := p.Kinds(); err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
