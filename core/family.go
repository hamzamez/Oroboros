package core

import (
	"slices"
	"strings"
)

// A DEFINITION OVER SETS IS A FAMILY (ADR 0063, 0066; docs/setparam-research.md). `fn push(S, t ∈ Array(S) inout, n ∈ Nat inout, x ∈ S) ()` is one function for each set S, and its member at 0..9 is what
// it says with 0..9 in the place of S: its header's sets, its claims and its body. A member is made where it is called (eval/family.go), is named as a host's instance is, `push#[int 0 9]`, and is then a
// definition as any other, its claims decided once.

// SetMark begins a name that is a set, by its canonical text: what a member's formulas and body have where the family's name S.
const SetMark = "#set:"

// SetOfName is a set where a value stands, by its text: (#setof "array int 0 9"), what `set Row = Array(0..9)` makes of the name Row (setValue).
const SetOfName = "#setof"

// IncludedName is S ⊆ T where a condition asks it, of two sets by their texts: (#included (#setof "S") (#setof "int 0 255")). S is given while compiling (ADR 0311), so it is a truth value known there (ADR 0314).
const IncludedName = "#included"

// SetNamed is the set a name of SetMark's is.
func SetNamed(n string) (string, bool) { return strings.CutPrefix(n, SetMark) }

// FamilyAt are the parameters of a header that are sets: each with no set of its own and named as one by the header, in a parameter's set, a result's, or a formula's quantifier.
// named are the names a set's text has (emit.TypeNames).
func FamilyAt(sig *Sig, named func(string) []string) (at []int) {
	if sig == nil {
		return nil
	}
	var is map[string]bool
	note := func(ty string) {
		for _, n := range named(ty) {
			is[n] = true
		}
	}
	var formula func(t *Term)
	formula = func(t *Term) {
		if t == nil {
			return
		}
		if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && (t.Kids[0].Name == ForallName || t.Kids[0].Name == ExistsName) && t.Kids[1].Kind == KName {
			is[t.Kids[1].Name] = true
		}
		for _, k := range t.Kids {
			formula(k)
		}
	}
	for i, p := range sig.Params {
		if !p.Unstated || p.Name == "" {
			continue
		}
		if is == nil {
			is = map[string]bool{}
			for _, q := range sig.Params {
				note(q.Type)
				if q.Arrow != nil {
					doms, res, _ := ArrowParts(q.Arrow)
					for _, d := range append(append([]*Term(nil), doms...), res) {
						note(TypeTerm(d))
					}
				}
			}
			note(sig.Result)
			if !PlantGivenClauseIsItsName {
				note(sig.Takes)
			}
			for _, r := range append(append([]string(nil), sig.Results...), sig.Whole...) {
				note(r)
			}
			formula(sig.Where)
			formula(sig.Ensures)
		}
		if is[p.Name] || p.IsSet {
			at = append(at, i)
		}
	}
	return at
}

// AtAnySet is a family's header at ℤ in the place of each of its sets, for its other names to be asked.
func AtAnySet(sig *Sig, at []int, in func(string, map[string]string) string) *Sig {
	sets := map[string]string{}
	for _, i := range at {
		sets[sig.Params[i].Name] = "int"
	}
	_, s := Member(Fn(make([]string, len(sig.Params)), Int(0)), sig, at, sets, func(ty string) string { return in(ty, sets) })
	return s
}

// PlantMemberArrowUnowed owes nothing of what a function given to a member answers (TestAHeaderNamesASetItIsGiven).
var PlantMemberArrowUnowed bool

// with is two sentences as one, either of them none.
func with(a, b *Term) *Term {
	if a == nil || b == nil {
		if a == nil {
			return b
		}
		return a
	}
	return conj(a, b)
}

// Member is a family's definition and header at the sets it is given, those at `at` its parameters no more. sub is a set's text with the sets in the place of their names.
func Member(def *Term, sig *Sig, at []int, sets map[string]string, sub func(string) string) (*Term, *Sig) {
	drop := map[int]bool{}
	for _, i := range at {
		drop[i] = true
	}
	in := map[string]*Term{}
	for n, ty := range sets {
		in[n] = Name(SetMark + ty)
	}
	of := func(t *Term) *Term {
		if t == nil {
			return nil
		}
		return setsIn(subst(t, in), sub)
	}
	all := func(ts []string) []string {
		if ts == nil {
			return nil
		}
		out := make([]string, len(ts))
		for i, t := range ts {
			out[i] = sub(t)
		}
		return out
	}
	s := *sig
	s.Params = nil
	s.Result, s.Results, s.Whole, s.Takes = sub(sig.Result), all(sig.Results), all(sig.Whole), sub(sig.Takes)
	s.Where, s.Written, s.Ensures, s.Claim = of(sig.Where), of(sig.Written), of(sig.Ensures), of(sig.Claim)
	for i, p := range sig.Params {
		if drop[i] {
			continue
		}
		was := p.Type
		p.Type = sub(p.Type)
		if p.Arrow != nil {
			p.Arrow = of(p.Arrow)
		}
		// a range is what it says of a value too, and a function's answer's range a sentence of the `where`, as the reader writes both of a header's (readSig)
		if was != p.Type && p.Arrow == nil {
			s.Where = with(s.Where, rangePremise(p.Type, Name(p.Name)))
		}
		if p.Arrow != nil && !PlantArrowCodomainDropped && !PlantMemberArrowUnowed {
			if c := arrowCodomain(p); c != nil && arrowCodomain(sig.Params[i]) == nil {
				s.Where, s.Laws = with(s.Where, c), s.Laws || s.Written == nil
				s.Written = with(s.Written, c)
			}
		}
		s.Params = append(s.Params, p)
	}
	s.Packs = nil
	if !PlantMembersRecordForgotten { // each where it is among what is left: a call of itself writes the record
		for _, k := range sig.Packs {
			before := 0
			for _, i := range at {
				if sig.WrittenAt(i) < k.At {
					before++
				}
			}
			k.At -= before
			s.Packs = append(s.Packs, k)
		}
	}
	b := def.Body()
	var ps []string
	for i, p := range def.Params {
		if !drop[i] {
			ps = append(ps, p)
		} else if ty, ok := sets[sig.Params[i].Name]; ok {
			in[p] = Name(SetMark + ty)
		}
	}
	out := Fn(ps, of(b))
	out.Line = def.Line
	return out, &s
}

// PlantMembersRecordForgotten has a member forget which of its parameters are one record's, as before: it did not know a call of itself that writes one (TestAMemberTakesARecord).
var PlantMembersRecordForgotten bool

// memberDot stands for a dot in a set's text in a member's name, whose module is what is before its last dot.
const memberDot = "·"

// AtSets is the member's name, f#[S₁,…,Sₙ], as a host's instance is named (emit.InstanceName).
func AtSets(f string, sets []string) string {
	return f + "#[" + strings.ReplaceAll(strings.Join(sets, ","), ".", memberDot) + "]"
}

// AddMember makes the member of family f named n, a definition of the program's as any other, with its own claims: each has a number of its own, or one asked of a member would stand for another's
// (claimno.go; TestAMembersClaimIsItsOwn).
func (r *Resolved) AddMember(f, n string, at []int, sets map[string]string, sub func(string) string, cases func(*Term) *Term) {
	d, s := Member(r.Defs[f], r.Sigs[f], at, sets, sub)
	d = cases(d)
	was, now := map[int64]Written{}, map[int64]int64{}
	for _, home := range []string{f, LiftedOutOf(f)} {
		for _, w := range r.Written[home] {
			was[w.No] = w
		}
	}
	var out []Written
	of := func(no int64) int64 {
		w, ok := was[no]
		if !ok || no == 0 {
			return no
		}
		if now[no] == 0 {
			now[no] = claimSeq.Add(1)
			w.No, w.Def = now[no], n
			out = append(out, w)
		}
		return now[no]
	}
	for i := range s.Params {
		s.Params[i].No = of(s.Params[i].No)
	}
	s.WhereNo, s.ResultNo, s.EnsureNo, s.TakesNo = of(s.WhereNo), of(s.ResultNo), of(s.EnsureNo), of(s.TakesNo)
	// a function of the logic and a theorem call themselves, and at the set it is of a member calls itself
	arity, written := len(r.Sigs[f].Params), slices.Clone(at)
	if !PlantMembersRecordForgotten {
		arity = r.Sigs[f].WrittenArity()
		for k, i := range at {
			written[k] = r.Sigs[f].WrittenAt(i)
		}
	}
	itself := func(t *Term) bool {
		if r.Logic[f] == "" || t.Kind != KApp || t.Kids[0].Kind != KName || t.Kids[0].Name != f || len(t.Kids) != arity+1 {
			return false
		}
		for k, i := range at {
			if ty, ok := SetNamed(t.Kids[written[k]+1].Name); !ok || t.Kids[written[k]+1].Kind != KName || ty != sets[r.Sigs[f].Params[i].Name] {
				return false
			}
		}
		return true
	}
	var walk func(t *Term) *Term
	walk = func(t *Term) *Term {
		if itself(t) {
			c := *t
			c.Kids = []*Term{Name(n)}
			for i, k := range t.Kids[1:] {
				if !slices.Contains(written, i) {
					c.Kids = append(c.Kids, k)
				}
			}
			t = &c
		}
		if t.Int != 0 && (t.Kind == KStr || t.Kind == KName) {
			c := *t
			c.Int = of(t.Int)
			return &c
		}
		if len(t.Kids) == 0 {
			return t
		}
		c := *t
		c.Kids = make([]*Term, len(t.Kids))
		for i, k := range t.Kids {
			c.Kids[i] = walk(k)
		}
		return &c
	}
	r.Defs[n], r.Sigs[n], r.own[n] = walk(d), s, r.own[f]
	if out != nil {
		r.Written[n] = out
	}
	if k := r.Logic[f]; k != "" {
		r.Logic[n] = k
	}
}

// setsIn is a term with sub done on each set it holds as text: an ascription's, a lifted claim's.
func setsIn(t *Term, sub func(string) string) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*Term, len(t.Kids))
	at, member := 0, false
	if t.Kind == KApp {
		at, member = claimSetAt(t), IsMember(t)
	}
	for i, k := range t.Kids {
		if k.Kind == KStr && (i > 0 && i == at || member && i%2 == 1) {
			c := *k
			c.Str = sub(k.Str)
			out.Kids[i] = &c
			continue
		}
		out.Kids[i] = setsIn(k, sub)
	}
	return &out
}
