package core

import (
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strings"
)

// A PATTERN IS A SUBSET OF THE SCRUTINEE'S SET, AND ITS ARMS A PARTITION (ADR
// 0056, ADR 0162). Types are sets, so a pattern denotes one:
//
//	⟦_⟧ = ⟦x⟧ = S       ⟦c⟧ = {c}       ⟦x ∈ T⟧ = S ∩ T
//	⟦'c(p)⟧ = ι_c(⟦p⟧)   ⟦p if φ⟧ = {v ∈ ⟦p⟧ : φ(v)}     (Zermelo's separation)
//
// Arms are tried in order, so the i-th receives Dᵢ = Pᵢ ∖ (P₁ ∪ … ∪ Pᵢ₋₁), and the
// Dᵢ are pairwise disjoint by construction. A match is then a total function on S
// exactly when they cover it, and an arm means something exactly when its Dᵢ is
// not empty: Maranget's exhaustiveness and usefulness (*Warnings for pattern
// matching*, 2007), here in the Boolean algebra the types already are.
//
// THE LAST ARM CARRIES NO TEST, as a variant's always has (expandCase). What earns
// that is Dₙ ⊆ Pₙ, equivalently P₁ ∪ … ∪ Pₙ ⊇ S:
//
//   - where the patterns alone decide it, by the regions below;
//   - otherwise it is an OBLIGATION at the last arm, the assertion of Pₙ under the
//     path's facts, which are the negations of the arms above it. So `case h { 0
//     -> a … 6 -> g }` with h = n % 7 needs no `else`: the logic proves h = 6 where
//     h ∉ {0, …, 5}, and the emitted code does no seventh comparison.
//
// Every test is the characteristic function of its set, χ_{a..b}(v) = a ≤ v ∧
// v ≤ b, so nothing reaches a backend but `if` and comparisons.

const (
	// PatNameMark is a name binding the whole value, (#pat-name x).
	PatNameMark = "#pat-name"
	// PatLitMark is a literal, (#pat-lit c).
	PatLitMark = "#pat-lit"
	// PatInMark is a name with its set, (#pat-in x S).
	PatInMark = "#pat-in"
	// PatIfMark is a pattern under a guard, (#pat-if p φ).
	PatIfMark = "#pat-if"
	// PatTupleMark is a product of patterns, (#pat-tuple p₁ … pₙ): ⟦p₁⟧ × … × ⟦pₙ⟧.
	PatTupleMark = "#pat-tuple"
	// CaseCoverDef labels the last arm's obligation, (#reqw CaseCoverDef Pₙ body).
	CaseCoverDef = "a case's last arm"
)

// IsAssertion reports a where-mark that is a claim the program makes at its point:
// decided by the logic from the facts there, and in Γ after it.
func IsAssertion(def string) bool { return def == AssertDef || def == CaseCoverDef }

// PlantCaseCoverDropped takes the last arm with no obligation: a value no arm
// matches then runs the last arm's body (TestTheLastArmIsEarned).
var PlantCaseCoverDropped bool

// PlantBoxDifferenceLosesAnEdge starts the part above at hi + 2, losing one value
// in a box difference: the arms then seem to cover it, and that value runs the
// last arm (TestAProductOfPatternsIsDecidedOnBoxes).
var PlantBoxDifferenceLosesAnEdge bool

// PlantNestedTagBinds reads a tag inside a tag's pattern as a binder, as before
// ADR 0162: `'full('a)` matched every 'full (TestATagInATagIsNoBinder).
var PlantNestedTagBinds bool

var (
	casePartName  = regexp.MustCompile(`#v(-[0-9]+-)?([0-9]+)\b`)
	caseValueName = regexp.MustCompile(`#v(-[0-9]+)?`)
)

// ShowCaseCover is an obligation's text with the case's binders named: the value,
// or a part of a tuple.
func ShowCaseCover(s string) string {
	s = casePartName.ReplaceAllString(s, "part $2")
	return caseValueName.ReplaceAllString(s, "the value")
}

// ---- the reader's side ----

// casePattern reads j.md §2.8's pattern and optional guard. A pattern is read as
// an expression, then taken apart, with the tokens saying what D would erase: a
// tag and a name are one term kind.
func (p *parser) casePattern() (Expr, error) {
	start, line := p.i, p.peek().line
	x, err := p.expr()
	if err != nil {
		return nil, err
	}
	tags := 0
	for _, t := range p.toks[start:p.i] {
		if t.kind == tTag {
			tags++
		}
	}
	if tags > 1 && !PlantNestedTagBinds {
		return nil, fmt.Errorf("line %d: a tag inside a tag's pattern is not built: a payload's pattern is a name, "+
			"`_`, a literal or `x ∈ S`. Bind the payload and take it apart with a second case, "+
			"`'c(k) -> case k { … }`", line)
	}
	pat, err := p.patternOf(x, tags > 0, true, line)
	if err != nil {
		return nil, err
	}
	if p.accept("if") {
		g, err := p.expr()
		if err != nil {
			return nil, err
		}
		pat = &Apply{Fn: &Var{Name: PatIfMark}, Args: []Expr{pat, g}}
	}
	return pat, nil
}

func (p *parser) patternOf(x Expr, tagged, root bool, line int) (Expr, error) {
	switch e := x.(type) {
	case *Var:
		if tagged && root {
			return e, nil
		}
		if strings.Contains(e.Name, ".") {
			return nil, fmt.Errorf("line %d: %s is no pattern: a pattern's name binds, so it is a plain name", line, ShowName(e.Name))
		}
		if !root || e.Name == "_" {
			return e, nil // a payload's binder, or `_`
		}
		return &Apply{Fn: &Var{Name: PatNameMark}, Args: []Expr{e}}, nil
	case *Lit:
		_, integer := closedBig(e.T)
		if !integer && e.T.Kind != KBool {
			return nil, fmt.Errorf("line %d: %s is no literal pattern: a literal pattern is an integer or a "+
				"Boolean, the sets whose equality the language has (book §5.7)", line, ShowTerm(e.T))
		}
		return &Apply{Fn: &Var{Name: PatLitMark}, Args: []Expr{e}}, nil
	case *Apply:
		v, ok := e.Fn.(*Var)
		if !ok {
			break
		}
		if v.Name == "∈" && len(e.Args) == 2 && !tagged {
			n, ok := e.Args[0].(*Var)
			if !ok || strings.Contains(n.Name, ".") {
				return nil, fmt.Errorf("line %d: the left of a pattern's `∈` is the name it binds", line)
			}
			return &Apply{Fn: &Var{Name: PatInMark}, Args: []Expr{n, p.toSet(e.Args[1], "")}}, nil
		}
		if v.Name == "tuple" && root {
			// A PRODUCT OF PATTERNS, ⟦p₁⟧ × … × ⟦pₙ⟧: each part is a payload's
			// pattern, a name, `_`, a literal or `x ∈ S`
			if tagged {
				return nil, fmt.Errorf("line %d: a tag inside a tuple pattern is not built: a part's pattern is a name, "+
					"`_`, a literal or `x ∈ S`", line)
			}
			parts := make([]Expr, len(e.Args))
			for i, a := range e.Args {
				if b, ok := a.(*Apply); ok && !isPatternSub(b) {
					return nil, fmt.Errorf("line %d: %s is no part of a tuple pattern: it is a name, `_`, a literal or `x ∈ S`", line, ShowTerm(Desugar(a)))
				}
				sub, err := p.patternOf(a, false, false, line)
				if err != nil {
					return nil, err
				}
				parts[i] = sub
			}
			return &Apply{Fn: &Var{Name: PatTupleMark}, Args: parts}, nil
		}
		if root && !LanguageSignature[v.Name] {
			// a constructor applied to its payload's pattern, written with its
			// tag or, in a core test's source, by its bare name
			args := make([]Expr, len(e.Args))
			for i, a := range e.Args {
				if b, ok := a.(*Apply); ok && !isPatternSub(b) {
					return nil, fmt.Errorf("line %d: %s is no payload pattern: it is a name, `_`, a literal or `x ∈ S`", line, ShowTerm(Desugar(a)))
				}
				sub, err := p.patternOf(a, false, false, line)
				if err != nil {
					return nil, err
				}
				args[i] = sub
			}
			return &Apply{Fn: e.Fn, Args: args}, nil
		}
	}
	return nil, fmt.Errorf("line %d: %s is no pattern: a pattern is a tag, a tuple, a name, `_`, a literal or `x ∈ S`",
		line, ShowTerm(Desugar(x)))
}

// isPatternSub is an application a payload's pattern may be: `x ∈ S`.
func isPatternSub(a *Apply) bool {
	v, ok := a.Fn.(*Var)
	return ok && v.Name == "∈"
}

// ---- regions: the Boolean algebra the patterns are decided in ----

// region is a finite union of intervals of ℤ, an end nil where it is unbounded,
// sorted and disjoint: enough to decide P ⊆ Q on the patterns that have constant
// ends. A pattern whose ends are not constants has no region, and neither covers
// nor is covered here; the last arm's obligation still decides it.
type interval struct{ lo, hi *big.Int }

type region []interval

func allInts() region { return region{{nil, nil}} }

func (r region) union(s region) region {
	all := append(append(region{}, r...), s...)
	sort.Slice(all, func(i, j int) bool { return loLess(all[i].lo, all[j].lo) })
	var out region
	for _, iv := range all {
		if n := len(out); n > 0 && adjoins(out[n-1].hi, iv.lo) {
			if out[n-1].hi != nil && (iv.hi == nil || iv.hi.Cmp(out[n-1].hi) > 0) {
				out[n-1].hi = iv.hi
			}
			continue
		}
		out = append(out, iv)
	}
	return out
}

func loLess(a, b *big.Int) bool {
	if a == nil || b == nil {
		return a == nil && b != nil
	}
	return a.Cmp(b) < 0
}

// adjoins: an interval ending at hi and one starting at lo have no integer between.
func adjoins(hi, lo *big.Int) bool {
	if hi == nil || lo == nil {
		return true
	}
	return new(big.Int).Add(hi, big.NewInt(1)).Cmp(lo) >= 0
}

// A BOX IS A PRODUCT OF INTERVALS, one per part of the value, and a pattern on a
// tuple denotes a finite union of boxes: P × Q with P and Q unions of intervals.
// What the arms leave is kept as a union of boxes, and an arm takes its region out
// of it by box difference: a box minus a box is at most two boxes per dimension,
// the part below and the part above in each coordinate, so the algebra stays in
// finite unions of boxes and P ⊆ Q is decided exactly on constant patterns.
type box []interval

// meets is a ∩ b ≠ ∅.
func (a box) meets(b box) bool {
	for d := range a {
		lo, hi := a[d].lo, a[d].hi
		if b[d].lo != nil && (lo == nil || b[d].lo.Cmp(lo) > 0) {
			lo = b[d].lo
		}
		if b[d].hi != nil && (hi == nil || b[d].hi.Cmp(hi) < 0) {
			hi = b[d].hi
		}
		if lo != nil && hi != nil && lo.Cmp(hi) > 0 {
			return false
		}
	}
	return true
}

// minus is a ∖ b as disjoint boxes.
func (a box) minus(b box) []box {
	if !a.meets(b) {
		return []box{a}
	}
	var out []box
	cur := append(box(nil), a...)
	one := big.NewInt(1)
	for d := range cur {
		if b[d].lo != nil && (cur[d].lo == nil || cur[d].lo.Cmp(b[d].lo) < 0) {
			below := append(box(nil), cur...)
			below[d] = interval{cur[d].lo, new(big.Int).Sub(b[d].lo, one)}
			out = append(out, below)
			cur[d] = interval{b[d].lo, cur[d].hi}
		}
		if b[d].hi != nil && (cur[d].hi == nil || cur[d].hi.Cmp(b[d].hi) > 0) {
			above := append(box(nil), cur...)
			above[d] = interval{new(big.Int).Add(b[d].hi, one), cur[d].hi}
			if PlantBoxDifferenceLosesAnEdge {
				above[d].lo.Add(above[d].lo, one)
			}
			out = append(out, above)
			cur[d] = interval{cur[d].lo, b[d].hi}
		}
	}
	return out
}

// boxesOf is the product of each part's region.
func boxesOf(parts []region) []box {
	out := []box{{}}
	for _, r := range parts {
		var next []box
		for _, b := range out {
			for _, iv := range r {
				next = append(next, append(append(box(nil), b...), iv))
			}
		}
		out = next
	}
	return out
}

// setRegion is an integer set's region, if its ends are constants.
func setRegion(s *Term) (region, bool) {
	switch {
	case s.Kind == KName && s.Name == "int":
		return allInts(), true
	case headIs(s, "int") && len(s.Kids) == 3:
		end := func(t *Term) (*big.Int, bool) {
			if t.Kind == KName && (t.Name == "+inf" || t.Name == "-inf") {
				return nil, true
			}
			return closedBig(t)
		}
		lo, ok1 := end(s.Kids[1])
		hi, ok2 := end(s.Kids[2])
		if !ok1 || !ok2 {
			return nil, false
		}
		if lo != nil && hi != nil && lo.Cmp(hi) > 0 {
			return region{}, true
		}
		return region{{lo, hi}}, true
	case headIs(s, "∪") && len(s.Kids) == 3:
		a, ok1 := setRegion(s.Kids[1])
		b, ok2 := setRegion(s.Kids[2])
		if ok1 && ok2 {
			return a.union(b), true
		}
	}
	return nil, false
}

// ---- χ: a set's characteristic function ----

func andTerm(a, b *Term) *Term {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return App(Name("if"), a, b, Bool(false))
}

func orTerm(a, b *Term) *Term {
	if a == nil || b == nil {
		return nil
	}
	return App(Name("if"), a, Bool(true), b)
}

// PlantChiOpenAbove tests a range's upper end strictly, χ_{a..b}(v) = a ≤ v ∧ v <
// b: then 9 ∉ 0..9 (TestMembershipIsTheCharacteristicFunction).
var PlantChiOpenAbove bool

// chi is χ_S(v), nil where it is true of every integer.
func chi(s, v *Term) (*Term, error) {
	switch {
	case s.Kind == KName && s.Name == "int":
		return nil, nil
	case headIs(s, "int") && len(s.Kids) == 3:
		var lo, hi *Term
		if k := s.Kids[1]; !(k.Kind == KName && k.Name == "-inf") {
			lo = App(Name("<="), k, v)
		}
		if k := s.Kids[2]; !(k.Kind == KName && k.Name == "+inf") {
			hi = App(Name("<="), v, k)
			if PlantChiOpenAbove {
				hi = App(Name("<"), v, k)
			}
		}
		return andTerm(lo, hi), nil
	case (headIs(s, "∪") || headIs(s, "∩") || headIs(s, "∖")) && len(s.Kids) == 3:
		a, err := chi(s.Kids[1], v)
		if err != nil {
			return nil, err
		}
		b, err := chi(s.Kids[2], v)
		if err != nil {
			return nil, err
		}
		switch s.Kids[0].Name {
		case "∪":
			return orTerm(a, b), nil
		case "∩":
			return andTerm(a, b), nil
		}
		if b == nil {
			return Bool(false), nil // S ∖ ℤ is empty
		}
		return andTerm(a, App(Name("if"), b, Bool(false), Bool(true))), nil
	}
	return nil, fmt.Errorf("case: a pattern's set is an integer range or a union, intersection or "+
		"difference of them, so that membership is a test; got %s", ShowSet(TypeTerm(s)))
}

// ---- the elimination ----

// scalar is a pattern on one value: a name, a literal or a set, any of them absent
// for `_`.
type scalar struct {
	name string
	lit  *Term
	set  *Term
}

func readScalar(t *Term) (scalar, bool) {
	switch {
	case t.Kind == KName:
		if t.Name == "_" {
			return scalar{}, true
		}
		return scalar{name: t.Name}, true
	case headIs(t, PatNameMark):
		return scalar{name: t.Kids[1].Name}, true
	case headIs(t, PatLitMark):
		return scalar{lit: t.Kids[1]}, true
	case headIs(t, PatInMark):
		s := scalar{name: t.Kids[1].Name, set: t.Kids[2]}
		if s.name == "_" {
			s.name = ""
		}
		return s, true
	}
	return scalar{}, false
}

// test is χ of the pattern on v, nil where it holds of every value.
func (s scalar) test(v *Term) (*Term, error) {
	switch {
	case s.lit != nil && s.lit.Kind == KBool:
		if s.lit.IsTrue() {
			return v, nil
		}
		return App(Name("if"), v, Bool(false), Bool(true)), nil
	case s.lit != nil:
		return App(Name("="), v, s.lit), nil
	case s.set != nil:
		return chi(s.set, v)
	}
	return nil, nil
}

// region is the pattern's region; for a Boolean, false is 0 and true is 1.
func (s scalar) region() (region, bool) {
	switch {
	case s.lit != nil && s.lit.Kind == KBool:
		n := big.NewInt(0)
		if s.lit.IsTrue() {
			n = big.NewInt(1)
		}
		return region{{n, n}}, true
	case s.lit != nil:
		n, ok := closedBig(s.lit)
		if !ok {
			return nil, false
		}
		return region{{n, n}}, true
	case s.set != nil:
		return setRegion(s.set)
	}
	return allInts(), true
}

func (s scalar) show() string {
	switch {
	case s.lit != nil:
		return ShowTerm(s.lit)
	case s.set != nil && s.name != "":
		return Spell(s.name) + " ∈ " + showSetTerm(s.set)
	case s.set != nil:
		return "_ ∈ " + showSetTerm(s.set)
	case s.name != "":
		return Spell(s.name)
	}
	return "_"
}

type patArm struct {
	isElse  bool
	variant string // "" where the pattern is on the whole value
	local   string
	tag     string
	sub     scalar
	parts   []scalar // a tuple pattern's, one per part
	guard   *Term
	body    *Term
}

func (a patArm) show() string {
	s := a.sub.show()
	if a.parts != nil {
		var ps []string
		for _, p := range a.parts {
			ps = append(ps, p.show())
		}
		s = "(" + strings.Join(ps, ", ") + ")"
	}
	if a.variant != "" {
		s = "'" + ShowName(a.local)
		if a.sub.name != "" || a.sub.lit != nil || a.sub.set != nil {
			s += "(" + a.sub.show() + ")"
		}
	}
	if a.guard != nil {
		s += " if …"
	}
	return s
}

// isPatternCase reports a case with a pattern past a tag and its one binder. A case
// without one keeps its elimination, and every emitted program its text.
func isPatternCase(rest []*Term) bool {
	marked := func(t *Term) bool {
		return headIs(t, PatNameMark) || headIs(t, PatLitMark) || headIs(t, PatInMark) || headIs(t, PatIfMark) ||
			headIs(t, PatTupleMark)
	}
	for i := 0; i < len(rest); i += 2 {
		p := rest[i]
		if marked(p) || p.Kind == KName && p.Name == "_" || p.Kind == KApp && len(p.Kids) == 2 && marked(p.Kids[1]) {
			return true
		}
	}
	return false
}

// patternCase is the elimination of a case with patterns: a chain of χ's in the
// arms' order, its last arm earned (see the head of this file).
func patternCase(scrut *Term, rest []*Term, look ctorLookup) (*Term, error) {
	var arms []patArm
	var on *sumRef
	var boolLit, intLit bool
	for i := 0; i < len(rest); i += 2 {
		pat := rest[i]
		body, err := expandCase(rest[i+1], look)
		if err != nil {
			return nil, err
		}
		a := patArm{body: body}
		if headIs(pat, PatIfMark) {
			if a.guard, err = expandCase(pat.Kids[2], look); err != nil {
				return nil, err
			}
			pat = pat.Kids[1]
		}
		s, plain := readScalar(pat)
		switch {
		case headIs(pat, PatTupleMark):
			for _, k := range pat.Kids[1:] {
				part, ok := readScalar(k)
				if !ok {
					return nil, fmt.Errorf("case: %s is no part of a tuple pattern", ShowTerm(k))
				}
				a.parts = append(a.parts, part)
			}
		case pat.Kind == KName && pat.Name == "else":
			if i+2 != len(rest) {
				return nil, fmt.Errorf("case: `else` must be the last clause; the ones after it could never be reached")
			}
			a.isElse = true
		case plain && !(pat.Kind == KName && pat.Name != "_"):
			a.sub = s
		default:
			// a tag, with its payload's pattern
			head := pat
			if pat.Kind == KApp {
				if len(pat.Kids) != 2 {
					return nil, fmt.Errorf("case: a clause pattern is a tag with one pattern for its payload; got %s", pat)
				}
				head = pat.Kids[0]
				sub, ok := readScalar(pat.Kids[1])
				if !ok {
					return nil, fmt.Errorf("case: %s is no payload pattern", ShowTerm(pat.Kids[1]))
				}
				a.sub = sub
			}
			if head.Kind != KName {
				return nil, fmt.Errorf("case: %s is no pattern", ShowTerm(head))
			}
			ctor, err := look(head.Name)
			if err != nil {
				return nil, err
			}
			if on != nil && ctor.ref.key != on.key {
				return nil, fmt.Errorf("case: %s is a constructor of %s, but this case is on %s — one case "+
					"eliminates one variant type", head.Name, ctor.ref.key, on.key)
			}
			on = &ctor.ref
			a.variant, a.local, a.tag = head.Name, ctor.local, ctor.tag
			if pat.Kind == KApp && ctor.ref.sum.payloadOf(ctor.local) == "" {
				return nil, fmt.Errorf("case: %s carries no payload, so it has nothing to match — write `%s`", head.Name, head.Name)
			}
		}
		if a.variant == "" && a.sub.lit != nil {
			if a.sub.lit.Kind == KBool {
				boolLit = true
			} else {
				intLit = true
			}
		}
		arms = append(arms, a)
	}
	// A TUPLE'S PARTS each have a set, an integer's or a Boolean's, read off the
	// literals in that position, and every tuple pattern has the same arity.
	arity := -1
	var boolPart []bool
	for _, a := range arms {
		if a.parts == nil {
			continue
		}
		if arity >= 0 && len(a.parts) != arity {
			return nil, fmt.Errorf("case: %s has %d parts and another arm %d: one case takes one tuple apart", a.show(), len(a.parts), arity)
		}
		arity = len(a.parts)
		if boolPart == nil {
			boolPart = make([]bool, arity)
		}
	}
	if arity >= 0 {
		if on != nil || boolLit || intLit {
			return nil, fmt.Errorf("case: a tuple pattern and a pattern on a tag, an integer or a Boolean do not mix: the case is on a tuple")
		}
		for j := 0; j < arity; j++ {
			isInt, isBool := false, false
			for _, a := range arms {
				if a.parts == nil {
					continue
				}
				switch p := a.parts[j]; {
				case p.lit != nil && p.lit.Kind == KBool:
					isBool = true
				case p.lit != nil, p.set != nil:
					isInt = true
				}
			}
			if isInt && isBool {
				return nil, fmt.Errorf("case: part %d of the tuple is matched by an integer and by a Boolean", j+1)
			}
			boolPart[j] = isBool
		}
		for _, a := range arms {
			if a.parts == nil && !a.isElse && (a.sub.lit != nil || a.sub.set != nil) {
				return nil, fmt.Errorf("case: %s is a pattern on an integer, and this case is on a tuple", a.sub.show())
			}
		}
	}
	if boolLit && (intLit || on != nil) || intLit && on != nil {
		return nil, fmt.Errorf("case: its patterns are of different sets: tags, integers and Booleans do not mix")
	}
	for _, a := range arms {
		if on != nil && a.variant == "" && !a.isElse && (a.sub.lit != nil || a.sub.set != nil) {
			return nil, fmt.Errorf("case: %s is a pattern on an integer, and this case is on the variant %s", a.sub.show(), on.key)
		}
		if boolLit && a.sub.set != nil {
			return nil, fmt.Errorf("case: %s is a pattern on an integer, and this case is on a Boolean", a.sub.show())
		}
	}

	last := arms[len(arms)-1]
	complete, err := decideArms(arms, on, boolLit, boolPart)
	if err != nil {
		return nil, err
	}
	if !last.isElse && !complete && hasOwnAgain(last.body) {
		return nil, fmt.Errorf("case: the last arm, %s, jumps, and whether the arms cover the value is proven at "+
			"that arm, where an obligation before a jump is not built: write it as `else`", last.show())
	}

	// Binders fresh for every body and guard (ADR 0036, finding 53).
	var parts []*Term
	for _, a := range arms {
		parts = append(parts, a.body)
		if a.guard != nil {
			parts = append(parts, a.guard)
		}
	}
	slots := 0
	if on != nil {
		slots = len(on.sum.Slots())
	}
	k := freshGeneration(parts, slots, func(t *Term) *Term { return t })
	seen := map[string]bool{}
	for _, t := range parts {
		namesIn(t, seen)
	}
	valueName := "#v"
	for j := 1; seen[valueName]; j++ {
		valueName = fmt.Sprintf("#v-%d", j)
	}
	// a tuple's parts, #v1 … #vn, apart from every name the arms hold
	partName := func(j int) string { return fmt.Sprintf("#v%d", j+1) }
	for g := 1; ; g++ {
		clash := false
		for j := 0; j < arity; j++ {
			clash = clash || seen[partName(j)]
		}
		if !clash {
			break
		}
		gen := g
		partName = func(j int) string { return fmt.Sprintf("#v-%d-%d", gen, j+1) }
	}

	// what an arm's name means, and the arm's test
	bindIn := func(a patArm, t *Term) *Term {
		if a.parts != nil {
			names := map[string]string{}
			for j, p := range a.parts {
				if p.name != "" {
					names[p.name] = partName(j)
				}
			}
			return renameFree(t, names)
		}
		if a.sub.name == "" {
			return t
		}
		switch {
		case arity >= 0:
			// the whole tuple, rebuilt by the product's η
			kids := []*Term{Name("#k")}
			for j := 0; j < arity; j++ {
				kids = append(kids, Name(partName(j)))
			}
			return App(Fn([]string{a.sub.name}, t), Fn([]string{"#k"}, &Term{Kind: KApp, Kids: kids}))
		case on == nil:
			return renameFree(t, map[string]string{a.sub.name: valueName})
		case a.variant != "":
			return renameFree(t, map[string]string{a.sub.name: slotName(on.sum.SlotOf(a.local), k)})
		}
		// the whole value of a variant, rebuilt by the product's η
		kids := []*Term{Name("#k"), Name(tagName(k))}
		for j := 0; j < slots; j++ {
			kids = append(kids, Name(slotName(j, k)))
		}
		return App(Fn([]string{a.sub.name}, t), Fn([]string{"#k"}, &Term{Kind: KApp, Kids: kids}))
	}
	// testOf is the arm's χ. In an obligation a tag is its integer, the index of
	// its variant: a claim's term is not unfolded, so `c#tag` would stay opaque.
	testOf := func(a patArm, claim bool) (*Term, error) {
		var on1 *Term
		v := Name(valueName)
		if arity >= 0 {
			var t *Term
			for j, p := range a.parts {
				pt, err := p.test(Name(partName(j)))
				if err != nil {
					return nil, err
				}
				t = andTerm(t, pt)
			}
			return andTerm(t, guardOf(a, bindIn)), nil
		}
		if on != nil {
			if a.variant == "" {
				return guardOf(a, bindIn), nil
			}
			on1 = App(Name("="), Name(tagName(k)), Name(a.tag))
			if claim {
				on1 = App(Name("="), Name(tagName(k)), Int(int64(variantIndex(on.sum, a.local))))
			}
			v = Name(slotName(on.sum.SlotOf(a.local), k))
		}
		t, err := a.sub.test(v)
		if err != nil {
			return nil, err
		}
		return andTerm(andTerm(on1, t), guardOf(a, bindIn)), nil
	}

	body := bindIn(last, last.body)
	if !last.isElse && !complete && !PlantCaseCoverDropped {
		o, err := testOf(last, true)
		if err != nil {
			return nil, err
		}
		if on != nil {
			// the tag is one of the declaration's, a variant being closed
			var some *Term
			for j := range on.sum.Variants {
				eq := App(Name("="), Name(tagName(k)), Int(int64(j)))
				if some == nil {
					some = eq
				} else {
					some = App(Name("if"), some, Bool(true), eq)
				}
			}
			o = App(Name(ImpliesName), some, o)
		}
		if o != nil {
			body = App(Name(RequireWhereName), Str(CaseCoverDef), o, body)
		}
	}
	for i := len(arms) - 2; i >= 0; i-- {
		t, err := testOf(arms[i], false)
		if err != nil {
			return nil, err
		}
		body = App(Name("if"), t, bindIn(arms[i], arms[i].body), body)
	}
	if arity >= 0 {
		// a tuple is eliminated by application to a function of its parts
		params := make([]string, arity)
		for j := range params {
			params[j] = partName(j)
		}
		return &Term{Kind: KApp, Kids: []*Term{scrut, Fn(params, body)}}, nil
	}
	if on == nil {
		return App(Fn([]string{valueName}, body), scrut), nil
	}
	params := []string{tagName(k)}
	for j := 0; j < slots; j++ {
		params = append(params, slotName(j, k))
	}
	return &Term{Kind: KApp, Kids: []*Term{scrut, Fn(params, body)}}, nil
}

func guardOf(a patArm, bindIn func(patArm, *Term) *Term) *Term {
	if a.guard == nil {
		return nil
	}
	return bindIn(a, a.guard)
}

// variantIndex is a constructor's tag, its position in the declaration (read.go).
func variantIndex(s *Sum, local string) int {
	for i, v := range s.Variants {
		if v.Name == local {
			return i
		}
	}
	return -1
}

// decideArms is the Boolean algebra's half. What the arms above leave is a union of
// boxes, per variant on a variant's case; an arm whose region meets none of it is
// refused, an unguarded arm with constant patterns takes its region out, a variant
// no arm can reach is refused, and it reports whether nothing is left.
func decideArms(arms []patArm, on *sumRef, isBool bool, boolPart []bool) (bool, error) {
	ints := interval{}
	bools := interval{big.NewInt(0), big.NewInt(1)}
	universe := box{ints}
	switch {
	case boolPart != nil:
		universe = make(box, len(boolPart))
		for j, isB := range boolPart {
			universe[j] = ints
			if isB {
				universe[j] = bools
			}
		}
	case isBool:
		universe = box{bools}
	}
	names := []string{""} // the variants on a variant's case; "" otherwise
	if on != nil {
		names = names[:0]
		for _, v := range on.sum.Variants {
			names = append(names, v.Name)
		}
	}
	left := map[string][]box{}
	for _, n := range names {
		left[n] = []box{universe}
	}
	empty := func() bool {
		for _, n := range names {
			if len(left[n]) > 0 {
				return false
			}
		}
		return true
	}
	for _, a := range arms {
		if a.isElse {
			if empty() {
				if on != nil {
					return false, fmt.Errorf("case on %s: every variant is matched, so `else` is dead code — remove it", on.sum.Name)
				}
				return false, fmt.Errorf("case: every value is matched above it, so `else` is dead code — remove it")
			}
			continue
		}
		var taken []box
		known := true
		switch {
		case a.parts != nil:
			var rs []region
			for _, p := range a.parts {
				r, ok := p.region()
				known = known && ok
				rs = append(rs, r)
			}
			if known {
				taken = boxesOf(rs)
			}
		case boolPart != nil:
			taken = []box{universe} // `_` or a name, the whole tuple
		default:
			r, ok := a.sub.region()
			known = ok
			taken = boxesOf([]region{r})
		}
		of := names
		if a.variant != "" {
			of = []string{a.local}
		}
		if !known {
			continue
		}
		dead := true
		for _, n := range of {
			for _, l := range left[n] {
				for _, r := range taken {
					if l.meets(r) {
						dead = false
					}
				}
			}
		}
		if dead {
			return false, fmt.Errorf("case: the arm %s can never be chosen: every value it matches is taken by the arms above it", a.show())
		}
		if a.guard == nil {
			for _, n := range of {
				for _, r := range taken {
					var next []box
					for _, l := range left[n] {
						next = append(next, l.minus(r)...)
					}
					left[n] = next
				}
			}
		}
	}
	if empty() {
		return true, nil
	}
	last := arms[len(arms)-1]
	if on != nil && !last.isElse {
		// A VARIANT NO ARM NAMES has no way to be proven: the old count's message
		var missing []string
		catchAll := false
		named := map[string]bool{}
		for _, a := range arms {
			if a.variant == "" {
				catchAll = true
			}
			named[a.local] = true
		}
		for _, v := range on.sum.Variants {
			if !named[v.Name] {
				missing = append(missing, v.Name)
			}
		}
		if len(missing) > 0 && !catchAll {
			sort.Strings(missing)
			return false, fmt.Errorf("case on %s is not exhaustive: %s %s unmatched. Add %s a clause, or an `else`",
				on.sum.Name, strings.Join(missing, ", "), plural(len(missing), "is", "are"), plural(len(missing), "it", "them"))
		}
	}
	return false, nil
}
