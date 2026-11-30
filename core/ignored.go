package core

import "strings"

// A BINDER DISCARDED AS WRITTEN IS USED (spec/errors.md §7.2, 𝒰 on the tree). Relevance is decided
// where a binder meets its value, on the λ as written, and `ignore(r)` is r's one use. It is also a
// redex with r abstract: reduction under a λ, of a scope's continuation before the scope is a value,
// makes it the unit, and the λ that meets its value then uses r nowhere. `(n, r) = os.ReadAt(…, b);
// ignore(r)` was refused for not discarding r with ignore (the book's finding 181).
//
// Usage is a fact of the program's text, which no reduction changes, so it is taken before any: a
// binder some `ignore` discards and that is used on every path is marked so, on its naming hint,
// which every term built from the λ shares.

// IgnoredSuffix marks such a binder's hint.
const IgnoredSuffix = "#ignored"

// PlantIgnoredUnmarked marks none (TestADiscardIsAUse).
var PlantIgnoredUnmarked bool

// MarkIgnored marks every such binder of the program's definitions.
func (e *Env) MarkIgnored() {
	if PlantIgnoredUnmarked {
		return
	}
	for n, d := range e.Defs {
		if mentionsIgnore(d) {
			e.Defs[n] = e.markIgnored(d)
		}
	}
	e.consumed = nil
}

func mentionsIgnore(t *Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == KName && t.Name == IgnoreName {
		return true
	}
	for _, k := range t.Kids {
		if mentionsIgnore(k) {
			return true
		}
	}
	return false
}

func (e *Env) markIgnored(t *Term) *Term {
	if t == nil || len(t.Kids) == 0 || !mentionsIgnore(t) {
		return t
	}
	c := *t
	c.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		c.Kids[i] = e.markIgnored(k)
	}
	if t.Kind == KFn {
		for i, p := range t.Params {
			if strings.Contains(p, "#") || !ignoresBound(t.Kids[0], 0, i) || !e.usedOnEveryPath(t.Kids[0], 0, i) {
				continue
			}
			if &c.Params[0] == &t.Params[0] {
				c.Params = append([]string(nil), t.Params...)
			}
			c.Params[i] = p + IgnoredSuffix
		}
	}
	return &c
}

// ignoresBound says t discards the variable bound at (depth, index).
func ignoresBound(t *Term, depth, index int) bool {
	if t.Kind == KFn {
		return ignoresBound(t.Kids[0], depth+1, index)
	}
	if t.Kind != KApp {
		return false
	}
	if len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == IgnoreName &&
		t.Kids[1].Kind == KBound && t.Kids[1].Depth == depth && t.Kids[1].Index == index {
		return true
	}
	for _, k := range t.Kids {
		if ignoresBound(k, depth, index) {
			return true
		}
	}
	return false
}
