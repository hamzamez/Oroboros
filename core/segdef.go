package core

import (
	"fmt"
	"strconv"
)

// A SEGMENT AT A DEFINITION IS THE DEFINITION RESTRICTED (ADR 0190 item 1, 0074, 0132). What a
// C declaration F has derived, F|ᵢ over (b, lo, hi) in its table's place, a definition has too,
// by its own term: f|ᵢ is f with b[lo:hi] for its lent parameter,
//
//	f(…, b[lo:hi], …) = f|ᵢ(…, b, lo, hi, …),   f|ᵢ = λ(…, p, lo, hi, …). body[p ↦ p[lo:hi]]
//
// A read of p, its length, a segment of it and a call it is handed to are the segment's, by
// the former's own rule (reduce.go's segment); a store p[e] := v is p[lo + e] := v on the
// segment's domain, 0 ≤ e < hi − lo, owed there. So the buffer is lent whole, the state
// translation threads it, and a call inside is restricted again: (b[lo:hi])[l:h] = b[lo+l:lo+h].
//
// It is made before the state translation, of the calls the program writes, to a fixed point,
// since a restricted body may lend the segment on. The header's claims are f's, decided at f;
// f|ᵢ has none of its own, its body's obligations being decided where it is inlined.

// PlantSegmentDefUnrestricted leaves a segment at a definition's lent parameter: the buffer
// is not threaded, and the call is refused as a table's (TestASegmentIsLentToADefinition).
var PlantSegmentDefUnrestricted bool

// PlantSegmentStoreAtStart stores at p's own index and not the segment's
// (TestASegmentIsLentToADefinition).
var PlantSegmentStoreAtStart bool

func segDefName(f string, i int) string { return f + "#seg" + strconv.Itoa(i) }

// segmentDefs rewrites each call of a definition that borrows at a parameter given a segment
// of a variable, making the restricted definition.
func segmentDefs(p *Program, borrows map[string]BorrowDecl, terms []*Term) []*Term {
	if PlantSegmentDefUnrestricted {
		return terms
	}
	made := map[string]bool{}
	var rewrite func(t *Term) *Term
	rewrite = func(t *Term) *Term {
		if t == nil || len(t.Kids) == 0 {
			return t
		}
		kids := make([]*Term, len(t.Kids))
		for i, k := range t.Kids {
			kids[i] = rewrite(k)
		}
		out := &Term{Kind: t.Kind, Kids: kids, Name: t.Name, Int: t.Int, Dec: t.Dec, Str: t.Str, Params: t.Params, Index: t.Index, Depth: t.Depth}
		for {
			if out.Kind != KApp || out.Kids[0].Kind != KName {
				return out
			}
			f := out.Kids[0].Name
			d, ok := borrows[f]
			def, isDef := p.Defs[f]
			if !ok || !isDef {
				return out
			}
			at := -1
			for _, i := range d.Params {
				if i+1 < len(out.Kids) && isSegmentOfVar(out.Kids[i+1]) {
					at = i
					break
				}
			}
			if at < 0 {
				return out
			}
			g := segDefName(f, at)
			if !made[g] && p.Defs[g] == nil {
				r, ok := restrictDef(def, at)
				sig, stated := restrictSig(p.Sigs[f], r, at)
				if !ok || !stated {
					return out
				}
				if sig != nil && !PlantSegmentDefUnowed {
					p.Sigs[g] = sig
				}
				made[g] = true
				p.Defs[g] = r
				p.Order = append(p.Order, g)
				if p.declaresProduct(f) {
					if p.products == nil {
						p.products = map[string]bool{}
					}
					p.products[g] = true
				}
				b := BorrowDecl{Results: d.Results}
				for _, i := range d.Params {
					if i > at {
						i += 2
					}
					b.Params = append(b.Params, i)
				}
				borrows[g] = b
			}
			args := []*Term{Name(g)}
			for i, a := range out.Kids[1:] {
				if i == at {
					args = append(args, a.Kids[1:]...) // b, lo, hi
				} else {
					args = append(args, a)
				}
			}
			out = &Term{Kind: KApp, Kids: args}
		}
	}
	for n := 0; n < len(p.Order); n++ { // grows as definitions are made
		q := p.Order[n]
		p.Defs[q] = rewrite(p.Defs[q])
	}
	for i, t := range terms {
		terms[i] = rewrite(t)
	}
	return terms
}

// PlantLentSegmentUnnamed leaves a segment no call over one was found for to the residual,
// where it is a copy at a parameter that is written (TestASegmentAtAHostThatWritesIt).
var PlantLentSegmentUnnamed bool

// lentSegment refuses a segment at a parameter that writes it where nothing derived or
// stated a call over one: the segment would be a copy, and the writes lost with it.
func lentSegment(t *Term, borrows map[string]BorrowDecl) error {
	if t == nil || PlantLentSegmentUnnamed {
		return nil
	}
	if t.Kind == KFn {
		return lentSegment(t.Body(), borrows) // opened, so the message has its names
	}
	for _, k := range t.Kids {
		if err := lentSegment(k, borrows); err != nil {
			return err
		}
	}
	if t.Kind != KApp || len(t.Kids) == 0 || t.Kids[0].Kind != KName {
		return nil
	}
	d, ok := borrows[t.Kids[0].Name]
	if !ok {
		return nil
	}
	for _, i := range d.Params {
		if i+1 < len(t.Kids) {
			if a := t.Kids[i+1]; a.Kind == KApp && len(a.Kids) == 4 && a.Kids[0].Kind == KName && a.Kids[0].Name == SegmentName {
				return fmt.Errorf("argument %d of %s, %s, is a segment, and %s writes what it is lent there: the host has no "+
					"value for part of a table of these elements, or hands back storage of its own, and the declaration states "+
					"no call over one (`segment`, ADR 0190 item 1). Lend it a whole buffer",
					i+1, ShowName(t.Kids[0].Name), ShowTerm(a), ShowName(t.Kids[0].Name))
			}
		}
	}
	return nil
}

// PlantSegmentDefUnowed leaves a restricted definition with no header: its premises, the
// segment's set and the `where`, are owed by nobody (TestASegmentIsLentToADefinition).
var PlantSegmentDefUnowed bool

// restrictSig is f|ᵢ's header: f's premises read over the segment, p's set owed of the
// buffer it is of, and the segment formed. f's own claims are decided at f, for every table
// its premises admit, the segment among them, so f|ᵢ states none.
func restrictSig(sig *Sig, def *Term, i int) (*Sig, bool) {
	if sig == nil || def == nil {
		return sig, true
	}
	if i >= len(sig.Params) || len(def.Params) != len(sig.Params)+2 || sig.Params[i].Name == "" {
		return nil, false
	}
	b, lo, hi := sig.Params[i].Name, def.Params[i+1], def.Params[i+2]
	out := *sig
	out.Params = append([]SigParam(nil), sig.Params[:i+1]...)
	out.Params = append(out.Params, SigParam{Name: lo, Type: "any"}, SigParam{Name: hi, Type: "any"})
	out.Params = append(out.Params, sig.Params[i+1:]...)
	out.Result, out.Results, out.Tags, out.Unstated, out.Entry = "any", nil, nil, true, false
	out.Ensures, out.Claim, out.ResultRange, out.Derived = nil, nil, nil, true
	l, h := Name(lo), Name(hi)
	formed := conj(App(Name("<="), Int(0), l), conj(App(Name("<="), l, h), App(Name("<="), h, App(Name("len"), Name(b)))))
	for _, c := range []**Term{&out.Where, &out.Written} {
		if *c == nil {
			*c = formed
			continue
		}
		r, ok := ofSegment(*c, b, Name(b), l, h)
		if !ok {
			return nil, false
		}
		*c = conj(formed, r)
	}
	return &out, true
}

// ofSegment is claim t with the table x read as v[lo:hi]: len(x) its length, x(e) its
// element v(lo + e), and no other mention of x, which a claim of a segment has no term for.
func ofSegment(t *Term, x string, v, lo, hi *Term) (*Term, bool) {
	switch {
	case t == nil:
		return nil, true
	case t.Kind == KName:
		return t, t.Name != x
	case t.Kind == KFn:
		b, ok := ofSegment(t.Body(), x, v, lo, hi)
		return Fn(t.Params, b), ok
	case len(t.Kids) == 0:
		return t, true
	}
	named := func(k *Term) bool { return k.Kind == KName && k.Name == x }
	if t.Kind == KApp && len(t.Kids) == 2 {
		switch {
		case headIs(t, "len") && named(t.Kids[1]):
			return App(Name("-"), hi, lo), true
		case named(t.Kids[0]):
			e, ok := ofSegment(t.Kids[1], x, v, lo, hi)
			return App(v, App(Name("+"), lo, e)), ok
		}
	}
	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		r, ok := ofSegment(k, x, v, lo, hi)
		if !ok {
			return nil, false
		}
		kids[i] = r
	}
	return &Term{Kind: t.Kind, Kids: kids, Name: t.Name, Int: t.Int, Dec: t.Dec, Str: t.Str}, true
}

func isSegmentOfVar(a *Term) bool {
	return a.Kind == KApp && len(a.Kids) == 4 && a.Kids[0].Kind == KName && a.Kids[0].Name == SegmentName &&
		(a.Kids[1].Kind == KName || a.Kids[1].Kind == KBound)
}

// restrictDef is f|ᵢ, for a definition whose body is a borrow scope, and whether it is one.
func restrictDef(def *Term, i int) (*Term, bool) {
	if def == nil || def.Kind != KFn || i >= len(def.Params) {
		return nil, false
	}
	body := def.Closed()
	if body.Kind != KApp || len(body.Kids) < 3 || body.Kids[0].Kind != KName || body.Kids[0].Name != BorrowName {
		return nil, false
	}
	lam := body.Kids[len(body.Kids)-1]
	if lam.Kind != KFn || len(lam.Params) != len(body.Kids)-2 {
		return nil, false
	}
	// the place's position among the scope's, by the parameter it names
	at := -1
	for j, a := range body.Kids[1 : len(body.Kids)-1] {
		if a.Kind == KBound && a.Depth == 0 && a.Index == i {
			at = j
		}
	}
	if at < 0 {
		return nil, false
	}
	// the outer parameters after the i-th are two further on
	var shift func(t *Term, d int) *Term
	shift = func(t *Term, d int) *Term {
		switch {
		case t.Kind == KBound && t.Depth == d && t.Index > i:
			return Bound(t.Depth, t.Index+2)
		case t.Kind == KFn:
			return FnClosed(t.Params, shift(t.Closed(), d+1))
		case len(t.Kids) == 0:
			return t
		}
		kids := make([]*Term, len(t.Kids))
		for k, x := range t.Kids {
			kids[k] = shift(x, d)
		}
		return &Term{Kind: t.Kind, Kids: kids, Name: t.Name, Int: t.Int, Dec: t.Dec, Str: t.Str}
	}
	ends := func(d int) (*Term, *Term) { return Bound(d+1, i+1), Bound(d+1, i+2) } // under d binders of the scope
	isP := func(t *Term, d int) bool { return t.Kind == KBound && t.Depth == d && t.Index == at }
	// inside is e, an index of the segment, as the buffer's: lo + e, owing 0 ≤ e < hi − lo
	inside := func(e *Term, d int) *Term {
		if PlantSegmentStoreAtStart {
			return e
		}
		lo, hi := ends(d)
		dom := App(Name("if"), App(Name("<="), Int(0), e), App(Name("<"), e, App(Name("-"), hi, lo)), Bool(false))
		return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(SegmentDef), dom, App(Name("+"), lo, e)}}
	}
	var in func(t *Term, d int) *Term
	// path is a store's place: p, or a component of a row of it, p[e].l
	var path func(t *Term, d int) *Term
	path = func(t *Term, d int) *Term {
		if t.Kind == KApp && len(t.Kids) == 2 && isP(t.Kids[0], d) {
			return App(t.Kids[0], inside(in(t.Kids[1], d), d))
		}
		if isP(t, d) || t.Kind != KApp || len(t.Kids) == 0 {
			return t
		}
		kids := append([]*Term{path(t.Kids[0], d)}, t.Kids[1:]...)
		for k := 1; k < len(kids); k++ {
			kids[k] = in(kids[k], d)
		}
		return &Term{Kind: KApp, Kids: kids}
	}
	in = func(t *Term, d int) *Term {
		switch {
		case isP(t, d):
			lo, hi := ends(d)
			return App(Name(SegmentName), t, lo, hi)
		case t.Kind == KFn:
			return FnClosed(t.Params, in(t.Closed(), d+1))
		case len(t.Kids) == 0:
			return t
		}
		if t.Kind == KApp && t.Kids[0].Kind == KName && t.Kids[0].Name == "set" && len(t.Kids) == 3 && isP(t.Kids[1], d) {
			v := t.Kids[2]
			if v.Kind == KApp && len(v.Kids) == 4 && v.Kids[0].Kind == KName && v.Kids[0].Name == "set" {
				e := in(v.Kids[2], d)
				if isP(v.Kids[1], d) {
					e = inside(e, d)
				}
				return App(t.Kids[0], t.Kids[1], App(v.Kids[0], path(v.Kids[1], d), e, in(v.Kids[3], d)))
			}
		}
		// p handed to a call that lends it on, and a segment of p, stay of p: the former
		// composes, (p[lo:hi])[l:h]
		if t.Kind == KApp && t.Kids[0].Kind == KName && t.Kids[0].Name == SegmentName && len(t.Kids) == 4 && isP(t.Kids[1], d) {
			lo, hi := ends(d)
			l, h := in(t.Kids[2], d), in(t.Kids[3], d)
			dom := App(Name("if"), App(Name("<="), Int(0), l),
				App(Name("if"), App(Name("<="), l, h), App(Name("<="), h, App(Name("-"), hi, lo)), Bool(false)), Bool(false))
			from := &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(SegmentDef), dom, App(Name("+"), lo, l)}}
			return App(t.Kids[0], t.Kids[1], from, App(Name("+"), lo, h))
		}
		kids := make([]*Term, len(t.Kids))
		for k, x := range t.Kids {
			kids[k] = in(x, d)
		}
		return &Term{Kind: t.Kind, Kids: kids, Name: t.Name, Int: t.Int, Dec: t.Dec, Str: t.Str}
	}
	taken := map[string]bool{}
	for _, x := range def.Params {
		taken[x] = true
	}
	for _, x := range lam.Params {
		taken[x] = true
	}
	fresh := func(x string) string { // a restriction restricted again has the ends of both
		for taken[x] {
			x += "'"
		}
		taken[x] = true
		return x
	}
	params := append([]string(nil), def.Params[:i+1]...)
	params = append(params, fresh(def.Params[i]+"#lo"), fresh(def.Params[i]+"#hi"))
	params = append(params, def.Params[i+1:]...)
	scope := make([]*Term, len(body.Kids))
	scope[0] = body.Kids[0]
	for k, a := range body.Kids[1 : len(body.Kids)-1] {
		scope[k+1] = shift(a, 0)
	}
	scope[len(scope)-1] = FnClosed(lam.Params, in(shift(lam.Closed(), 1), 0))
	return FnClosed(params, &Term{Kind: KApp, Kids: scope}), true
}
