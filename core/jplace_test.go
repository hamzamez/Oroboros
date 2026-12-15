package core

import ()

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
