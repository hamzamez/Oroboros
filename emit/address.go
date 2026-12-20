package emit

import "github.com/hamzamez/Oroboros/core"

// Address is where the operation or the definition q has an address in its header (core/address.go): "parameter
// p", "result", or "". A declaration with an optional argument is a definition over its raw call (retract.go),
// whose header is the declaration's, the optional positions marked.
func (tg *Target) Address(q string) string {
	p, ok := tg.Prims.Get(q)
	if !ok {
		p, ok = tg.Prims.Get(RawName(q))
	}
	if !ok {
		sig := tg.defSig(q)
		if sig == nil {
			return ""
		}
		for _, sp := range sig.Params {
			if core.HasAddress(sp.Type, true) {
				return "parameter " + core.ShowName(sp.Name)
			}
		}
		p.Result, p.Results = sig.Result, sig.Results
	}
	opt := map[int]bool{}
	for _, i := range p.OptArgs {
		opt[i] = true
	}
	for i, a := range p.Args {
		if !opt[i] && core.HasAddress(a, true) {
			if i < len(p.Names) && p.Names[i] != "" {
				return "parameter " + core.ShowName(p.Names[i])
			}
			return "parameter"
		}
	}
	for _, r := range append([]string{p.Result}, p.Results...) {
		if core.HasAddress(r, false) {
			return "result"
		}
	}
	return ""
}
