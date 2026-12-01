package emit

import "oroboros/core"

// WHAT A TERM HANDS BACK (ADR 0198, finding 210). A table of products, or a map of them, is flattened by its arity, which is a
// fact of the buffer and so of every version of it: a store's, a loop's, and what a conditional that writes hands on, one
// value or a product of several. handing.of reads it off the tails, at n results: each tail's i-th value's arity, the first an
// arm knows, since a program that type checks has one.
type handing struct {
	tgt  *Target
	root func(t *core.Term) string // the name t is a version of, or ""
	at   func(name string) int     // its arity, 0 unknown
}

func (h handing) of(t *core.Term, n int, env map[string]int) []int {
	out := make([]int, n)
	if t == nil || PlantArmsHandNothing {
		return out
	}
	if n == 1 {
		if r := h.root(t); r != "" {
			out[0] = h.name(r, env)
			return out
		}
	} else if vs, ok := multiValue(t, n); ok && t.Kind == core.KFn {
		for i, v := range vs {
			out[i] = h.of(v, 1, env)[0]
		}
		return out
	}
	join := func(b []int) {
		for i := range out {
			if out[i] == 0 {
				out[i] = b[i]
			}
		}
	}
	switch {
	case isApp(t, "if", 3):
		join(h.of(t.Kids[2], n, env))
		join(h.of(t.Kids[3], n, env))
	case core.IsRequireWhere(t):
		return h.of(t.Kids[3], n, env)
	case core.IsRequire(t):
		return h.of(t.Kids[4], n, env)
	case isApp(t, "let", 2) && t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1:
		body, raw, _ := openFresh(t.Kids[2], map[string]bool{}, mangle)
		return h.of(body, n, h.bound(raw, h.of(t.Kids[1], 1, env), env))
	case isPrimKind(h.tgt, t, "iterate") && len(t.Kids) >= 2 && t.Kids[1].Kind == core.KFn && !PlantNoLoopVersion:
		body, raw, _ := openFresh(t.Kids[1], map[string]bool{}, mangle)
		ks := make([]int, len(raw))
		for i, z := range t.Kids[2:] {
			if i < len(ks) {
				ks[i] = h.of(z, 1, env)[0]
			}
		}
		return h.of(body, n, h.bound(raw, ks, env))
	case t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[1].Kind == core.KFn && t.Kids[0].Kind == core.KApp:
		body, raw, _ := openFresh(t.Kids[1], map[string]bool{}, mangle)
		return h.of(body, n, h.bound(raw, h.of(t.Kids[0], len(raw), env), env))
	}
	return out
}

func (h handing) name(r string, env map[string]int) int {
	if k := env[r]; k > 0 {
		return k
	}
	return h.at(r)
}

// bound is env with each name whose arity is known.
func (h handing) bound(names []string, ks []int, env map[string]int) map[string]int {
	out := map[string]int{}
	for k, v := range env {
		out[k] = v
	}
	for i, n := range names {
		if i < len(ks) && ks[i] > 0 {
			out[n] = ks[i]
		}
	}
	return out
}

// PlantArmsHandNothing reads no arity off a conditional, as before: a buffer of tuples, or a map of them, written in one is
// refused where it is next read (TestABufferOfProductsWrittenInAnArm).
var PlantArmsHandNothing bool
