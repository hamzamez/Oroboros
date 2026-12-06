package core

import ()

// placeEnv is an environment for reducing the tests' definitions: the
// language's injected names, all pure, and the program's definitions.
func placeEnv(p *Program) *Env {
	e := &Env{Defs: p.Defs, Prim: map[string]bool{}, Pure: map[string]bool{}, Rec: map[string]bool{},
		Word: Word{Lo: -(1<<53 - 1), Hi: 1<<53 - 1}}
	for _, n := range []string{"if", "=", "+", "-", "*", "<", ">=", "loop", "set", "build", "len", "let", "alloc", "insert", "build-map"} {
		e.Prim[n] = true
		e.Pure[n] = true
	}
	e.MarkRecursive()
	return e
}

// eraseMarks is ε on where-marks: each (#reqw def cond body) is its body.
func eraseMarks(t *Term) *Term {
	if t == nil {
		return t
	}
	if IsRequireWhere(t) {
		return eraseMarks(t.Kids[3])
	}
	if len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = eraseMarks(k)
	}
	return &out
}
