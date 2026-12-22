package presburger

// Same is whether f and g are one formula as written: the same kind, terms and parts, in the same order.
func (f *Formula) Same(g *Formula) bool {
	if f == g {
		return true
	}
	if f.Kind != g.Kind || f.D != g.D || f.Name != g.Name || f.Var != g.Var || len(f.Xs) != len(g.Xs) || !f.T.same(g.T) {
		return false
	}
	for i := range f.Xs {
		if !f.Xs[i].Same(g.Xs[i]) {
			return false
		}
	}
	return true
}

func (l Lin) same(m Lin) bool {
	if len(l.ts) != len(m.ts) || l.k.Cmp(m.k) != 0 {
		return false
	}
	for i, t := range l.ts {
		if t.X != m.ts[i].X || t.C.Cmp(m.ts[i].C) != 0 {
			return false
		}
	}
	return true
}

// Digest is a number that two formulas which are the Same share (FNV-1a). A large integer adds its low word.
func (f *Formula) Digest() uint64 {
	h := digest(14695981039346656037)
	h.formula(f)
	return uint64(h)
}

type digest uint64

func (h *digest) word(w uint64) { *h = (*h ^ digest(w)) * 1099511628211 }

func (h *digest) text(s string) {
	for i := 0; i < len(s); i++ {
		h.word(uint64(s[i]))
	}
	h.word(256) // no byte, so the text ends here
}

func (h *digest) integer(z Z) {
	if z.b != nil {
		h.word(z.b.Uint64())
		return
	}
	h.word(uint64(z.n))
}

func (h *digest) formula(f *Formula) {
	h.word(uint64(f.Kind))
	h.word(uint64(f.D))
	h.text(f.Name)
	h.text(f.Var)
	h.integer(f.T.k)
	for _, t := range f.T.ts {
		h.text(t.X)
		h.integer(t.C)
	}
	h.word(uint64(len(f.Xs)))
	for _, x := range f.Xs {
		h.formula(x)
	}
}

// SameSet is whether every formula of b is one of a, which has as many: two attempts of the same facts, come to in another order. Most are the very formulas, met by where they are before what they say.
func SameSet(a, b []*Formula) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	at := make(map[*Formula]bool, len(a))
	for _, f := range a {
		at[f] = true
	}
	var by map[uint64][]*Formula
next:
	for _, f := range b {
		if at[f] {
			continue
		}
		if by == nil {
			by = make(map[uint64][]*Formula, len(a))
			for _, g := range a {
				d := g.Digest()
				by[d] = append(by[d], g)
			}
		}
		for _, g := range by[f.Digest()] {
			if f.Same(g) {
				continue next
			}
		}
		return false
	}
	return true
}
