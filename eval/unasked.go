package eval

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT NOTHING ASKED OF IS SAID (the raylib session's wall 13). A definition is checked where a program calls it, by what it is given there, and where its header claims something, by the claim. One that is neither called nor
// claims anything is read, and no more: `fn wrong(t, i) { t[i] + "a" }` may be right of some t. That is no fault, and it is worth a line in `oro check`, since a slip in it waits for the first call.

// PlantUnaskedUnsaid says nothing of them, as before (TestWhatNothingAskedOfIsSaid).
var PlantUnaskedUnsaid bool

// Unasked are the program's own functions that no entry point and no claimed definition comes to, and that claim nothing, each with its line, in the file's order.
func Unasked(tg *emit.Target, r *core.Resolved) []string {
	if len(r.Exports) == 0 || PlantUnaskedUnsaid {
		return nil
	}
	p := New(tg, r)
	seen := p.comeTo()
	type at struct {
		line int32
		said string
	}
	var out []at
	for q, d := range r.Defs {
		if name := strings.TrimSuffix(q, core.OwnSuffix); d == nil || d.Kind != core.KFn || seen[q] || d.Line <= 0 || strings.ContainsAny(name, ".#") {
			continue
		}
		if len(p.familyAt(q)) > 0 {
			if !p.saysSomething(q) || !p.uncalledAtTexts(q) {
				out = append(out, at{d.Line, fmt.Sprintf("  %s, %s: called at no set, so it is not checked", core.ShowName(q), core.Where(d.Line, q))})
			}
			continue
		}
		out = append(out, at{d.Line, fmt.Sprintf("  %s, %s: not called, and its header claims nothing, so it is not checked", core.ShowName(q), core.Where(d.Line, q))})
	}
	slices.SortFunc(out, func(a, b at) int { return int(a.line - b.line) })
	var lines []string
	for _, o := range out {
		lines = append(lines, o.said)
	}
	return lines
}

// saysSomething is whether a definition's header claims anything of it.
func (p *Program) saysSomething(q string) bool {
	return p.claimsOf(p.Sigs[q]) || p.variantResult(p.Sigs[q])
}

// comeTo are the definitions an entry point or a claimed definition comes to, by their names.
func (p *Program) comeTo() map[string]bool {
	r := p.Resolved
	seen := map[string]bool{}
	var walk func(t *core.Term)
	reach := func(q string) {
		if d := r.Defs[q]; d != nil && !seen[q] {
			seen[q] = true
			walk(d)
			if s := r.Sigs[q]; s != nil { // what a header's formulas name is asked where they are
				walk(s.Written)
				walk(s.Where)
				walk(s.Ensures)
			}
		}
	}
	walk = func(t *core.Term) {
		if t == nil {
			return
		}
		if t.Kind == core.KName {
			reach(t.Name)
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	for _, q := range r.Exports {
		reach(q)
	}
	for q := range r.Defs {
		if len(p.familyAt(q)) == 0 && p.saysSomething(q) {
			reach(q)
		}
	}
	return seen
}
