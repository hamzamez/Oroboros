package core

import (
	"strconv"
	"strings"
)

// WHAT A CALL LEAVES OUT (ADR 0280). A host's function with optional parameters is a family f_k : A₁ × … × A_k → R, m ≤ k ≤ n, under one name, and a call's length says which it is: the injection into
// the sum of the domains, known as the program is staged, so no value is made for what is not given. It is not `'none`, which is the host's null given. Each f_k is a declaration of its own, f's with its
// last n − k parameters out of the header, out of the host's list of arguments, and out of what is claimed: a conjunct of a `where` or an `ensure` that names one says nothing where it is not.

// ShorterName is the declaration of name's call with k arguments, where the last are left out: `~` is no J name's character.
func ShorterName(name string, k int) string { return name + "~" + strconv.Itoa(k) }

// Shorter is the name whose call with fewer arguments n is, and whether it is one.
func Shorter(n string) (string, bool) {
	i := strings.LastIndexByte(n, '~')
	if i <= 0 || i == len(n)-1 || len(n)-i > 3 || strings.Trim(n[i+1:], "0123456789") != "" {
		return n, false
	}
	return n[:i], true
}

// fewer declares d's calls with least, …, len(names)−1 arguments, beside it.
func (p *parser) fewer(d *HostDecl, names, statics []string, result string, least int) error {
	switch {
	case d.Variadic:
		return p.errorf("%s is `variadic`, so its last arguments are a list, which may be empty: no parameter of it is `optional` (ADR 0280)", d.Name)
	case len(statics) > 0:
		return p.errorf("%s is of any set given it, and its parameters are given all: none is `optional` (ADR 0280)", d.Name)
	case d.Body.Kind == "" || d.Body.Call != nil:
		return p.errorf("%s is no template of the host's, and what a call leaves out is left out of its text (ADR 0280)", d.Name)
	case len(d.Outs) > 0 || d.Body.Segment != nil:
		return p.errorf("%s answers into cells of its own, or has a call over a segment, and has a parameter a call may leave out: declare the two apart (ADR 0280)", d.Name)
	}
	for k := least; k < len(names); k++ {
		text := p.written
		for i := len(names) - 1; i >= k; i-- {
			hole := "${" + Spell(names[i]) + "}"
			at := strings.Index(text, hole)
			if at < 0 || strings.Count(text, hole) != 1 || !strings.HasPrefix(text[at+len(hole):], ")") {
				return p.errorf("%s may be left out, so its place is the last of the host's arguments, `…, %s)`, once: %q (ADR 0280)", names[i], hole, p.written)
			}
			text = strings.TrimSuffix(strings.TrimRight(text[:at], " "), ",") + text[at+len(hole):]
		}
		f := *d
		f.Name, f.Params = ShorterName(d.Name, k), d.Params[:k:k]
		gone := map[string]bool{}
		for _, n := range names[k:] {
			gone[n] = true
		}
		f.Where, f.Ensures = unclaimed(d.Where, gone), unclaimed(d.Ensures, gone)
		f.Over, f.CallsLen = upTo(d.Over, k), upTo(d.CallsLen, k)
		b := *d.Body
		b.Template = positionalHoles(text, names[:k], statics, result, p.numbered, p.resultHoles)
		f.Body = &b
		p.pending = append(p.pending, &f)
	}
	return nil
}

func upTo(m map[int][]int, k int) map[int][]int {
	var out map[int][]int
	for i, v := range m {
		if i < k {
			if out == nil {
				out = map[int][]int{}
			}
			out[i] = v
		}
	}
	return out
}

// unclaimed is a claim's conjuncts that name none of gone, nil where none is left.
func unclaimed(t *Term, gone map[string]bool) *Term {
	if t == nil {
		return nil
	}
	if t.Kind == KApp && len(t.Kids) == 4 && t.Kids[0].Kind == KName && t.Kids[0].Name == "if" && t.Kids[3].Kind == KBool && !t.Kids[3].IsTrue() { // a && b, D's
		a, b := unclaimed(t.Kids[1], gone), unclaimed(t.Kids[2], gone)
		switch {
		case a == nil:
			return b
		case b == nil:
			return a
		}
		return App(t.Kids[0], a, b, t.Kids[3])
	}
	for n := range gone {
		if namesFree(t, n) && !PlantGoneIsClaimed {
			return nil
		}
	}
	return t
}

// namesFree is whether t mentions the name n.
func namesFree(t *Term, n string) bool {
	if t.Kind == KName {
		return t.Name == n || strings.HasPrefix(t.Name, n+"'") || strings.HasPrefix(t.Name, n+".")
	}
	for _, k := range t.Kids {
		if namesFree(k, n) {
			return true
		}
	}
	return false
}

// PlantGoneIsClaimed keeps what is claimed of a parameter a call leaves out (TestACallLeavesOutItsLastArguments).
var PlantGoneIsClaimed bool
