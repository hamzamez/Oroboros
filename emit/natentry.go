package emit

import (
	"fmt"

	"oroboros/core"
)

// NatEntry is K(ℕ*)'s definition fn on tgt as an entry point of its module, for the evaluator to stage (step 5(e2), as
// DoubleEntry): the module resolved, the entry's term λx̄. fn max_len x̄ (NatFunc's η-expansion at the machine's bound) and its
// header, whose parameters' sets the staging assumes and whose result's set it decides as a claim.
func NatEntry(tgt *Target, fn string) (*core.Resolved, *core.Term, *core.Sig, error) {
	ty, ok := natSigs[fn]
	if !ok {
		return nil, nil, nil, fmt.Errorf("the built-in K(ℕ*) has no %s", fn)
	}
	forms, err := natForms(tgt)
	if err != nil {
		return nil, nil, nil, err
	}
	r, err := core.LoadResolved(forms, core.SearchPath(nil), tgt)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("the built-in K(ℕ*) does not load: %w", err)
	}
	t, sig, err := libEntry(r.Defs, natPrefix, fn, ty, []*core.Term{core.Int(tgt.MaxLenOf())})
	if err != nil {
		return nil, nil, nil, err
	}
	return r, t, sig, nil
}

// libEntry is a library definition specialized to its leading arguments pre, λx̄. f pre x̄, and its header (libFunc's, before
// the reducer normalizes it).
func libEntry(defs map[string]*core.Term, prefix, fn string, ty struct {
	params  []string
	result  string
	divisor bool
}, pre []*core.Term) (*core.Term, *core.Sig, error) {
	def, ok := defs[prefix+fn]
	if !ok || def.Kind != core.KFn || len(def.Params) != len(pre)+len(ty.params) {
		return nil, nil, fmt.Errorf("the library's %s is not a function of %d parameter(s)", fn, len(pre)+len(ty.params))
	}
	xs := def.Params[len(pre):]
	app := append([]*core.Term{core.Name(prefix + fn)}, pre...)
	for _, x := range xs {
		app = append(app, core.Name(x))
	}
	t := core.Fn(xs, &core.Term{Kind: core.KApp, Kids: app})
	sig := &core.Sig{Result: ty.result}
	for i, p := range xs {
		sig.Params = append(sig.Params, core.SigParam{Name: p, Type: ty.params[i]})
	}
	if ty.divisor {
		// the divisor's obligation, assumed at the entry as a header's `where` is (the evaluator reads it as written)
		sig.Where = core.App(core.Name("!="), core.Name(xs[1]), core.Int(0))
		sig.Written = sig.Where
	}
	return t, sig, nil
}
