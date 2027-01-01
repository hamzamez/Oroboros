package core

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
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
	// PatTagMark is a tag below the root, (#pat-tag c) or (#pat-tag c p): ι_c(⟦p⟧).
	PatTagMark = "#pat-tag"
	// CaseCoverDef labels the last arm's obligation, (#reqw CaseCoverDef Pₙ body).
	CaseCoverDef = "a case's last arm"
)

// CaseLeaves says which constructors a `case` has no arm for.
func CaseLeaves(set string, missing []string) string {
	missing = slices.Sorted(slices.Values(missing))
	return fmt.Sprintf("case on %s is not exhaustive: %s %s unmatched. Add %s a clause, or an `else`",
		ShowSet(set), strings.Join(missing, ", "), plural(len(missing), "is", "are"), plural(len(missing), "it", "them"))
}

// PlantTagsCoverUnasked refuses a `case` that leaves a constructor out whatever its value's set, as before (TestACaseNeedsNoArmForWhatItsSetLeavesOut).
var PlantTagsCoverUnasked bool

// PlantCaseCoverDropped takes the last arm with no obligation: a value no arm
// matches then runs the last arm's body (TestTheLastArmIsEarned).
var PlantCaseCoverDropped bool

// PlantSinglePieceDropped loses every piece of one integer when a column of
// integers is cut at its patterns' ends: the arms then seem to cover the value,
// and it runs the last arm (TestAProductOfPatternsIsDecided).
var PlantSinglePieceDropped bool

// PlantNestedTagBinds reads a tag below a pattern's root as a binder, as before
// ADR 0162: `'full('a)` matched every 'full (TestATagInATagIsNoBinder).
var PlantNestedTagBinds bool

var (
	casePartName  = regexp.MustCompile(`#v(-[0-9]+-)?([0-9]+)\b`)
	caseInnerName = regexp.MustCompile(`#q[0-9]+-[0-9]+`)
	caseValueName = regexp.MustCompile(`#v(-[0-9]+)?`)
)

// ShowCaseCover is an obligation's text with the case's binders named: the value,
// or a part of a tuple.
func ShowCaseCover(s string) string {
	s = caseInnerName.ReplaceAllString(s, "a part")
	s = casePartName.ReplaceAllString(s, "part $2")
	return caseValueName.ReplaceAllString(s, "the value")
}

// ---- the reader's side ----

// casePattern reads j.md §2.8's pattern and optional guard. A pattern is read as
// an expression, then taken apart; a tag and a name are told apart by the token,
// which D would erase (Var.Tag).
func (p *parser) casePattern() (Expr, error) {
	line := p.peek().line
	x, err := p.expr()
	if err != nil {
		return nil, err
	}
	pat, err := p.patternOf(x, true, line)
	if err != nil {
		return nil, err
	}
	markLine(pat, line) // what is made of it is written where it is, not where the `case` is
	if p.accept("if") {
		g, err := p.expr()
		if err != nil {
			return nil, err
		}
		pat = &Apply{Fn: &Var{Name: PatIfMark}, Args: []Expr{pat, g}}
	}
	return pat, nil
}

// PlantNestedTagIsAName has the tag of a pattern inside another a name as any, so that a variable of its spelling takes its place (TestATagInAPatternIsNoVariable).
var PlantNestedTagIsAName bool

// patternOf is the pattern x is. At the root a tag keeps the spelling every case
// had, so a case of tags alone keeps its elimination; below it, a tag is
// (#pat-tag c p), and a name is a binder.
func (p *parser) patternOf(x Expr, root bool, line int) (Expr, error) {
	tagAt := func(c *Var, payload []Expr) (Expr, error) {
		if root {
			if len(payload) == 0 {
				return c, nil
			}
		}
		args := []Expr{&Var{Name: c.Name, Tag: c.Tag && !PlantNestedTagIsAName}}
		for _, a := range payload {
			sub, err := p.patternOf(a, false, line)
			if err != nil {
				return nil, err
			}
			args = append(args, sub)
		}
		if root {
			return &Apply{Fn: c, Args: args[1:]}, nil
		}
		return &Apply{Fn: &Var{Name: PatTagMark}, Args: args}, nil
	}
	switch e := x.(type) {
	case *Var:
		if e.Tag && !(PlantNestedTagBinds && !root) {
			return tagAt(e, nil)
		}
		if root && !e.Tag && strings.Contains(e.Name, ".") {
			return nil, fmt.Errorf("line %d: %s is no pattern: a pattern's name binds, so it is a plain name", line, ShowName(e.Name))
		}
		if root && e.Name != "_" {
			// a bare name at the root binds; a core test's unquoted constructor
			// is read as the name it is spelled as, and Load resolves it
			return &Apply{Fn: &Var{Name: PatNameMark}, Args: []Expr{&Var{Name: e.Name}}}, nil
		}
		return &Var{Name: e.Name}, nil // a binder below the root, or `_`
	case *Lit:
		_, integer := closedBig(e.T)
		if !integer && e.T.Kind != KBool && (e.T.Kind != KStr || PlantNoStringPattern) {
			return nil, fmt.Errorf("line %d: %s is no literal pattern: a literal pattern is an integer, a Boolean or a string, "+
				"whose equality is one of values; a number with a fraction is compared by a guard (ADR 0162)", line, ShowTerm(e.T))
		}
		return &Apply{Fn: &Var{Name: PatLitMark}, Args: []Expr{e}}, nil
	case *Apply:
		v, ok := e.Fn.(*Var)
		if !ok {
			break
		}
		if v.Name == "∈" && len(e.Args) == 2 && !v.Tag {
			n, ok := e.Args[0].(*Var)
			if !ok || n.Tag || strings.Contains(n.Name, ".") {
				return nil, fmt.Errorf("line %d: the left of a pattern's `∈` is the name it binds", line)
			}
			return &Apply{Fn: &Var{Name: PatInMark}, Args: []Expr{&Var{Name: n.Name}, p.toSet(e.Args[1], "")}}, nil
		}
		if v.Name == "tuple" && !v.Tag {
			// A PRODUCT OF PATTERNS, ⟦p₁⟧ × … × ⟦pₙ⟧
			parts := make([]Expr, len(e.Args))
			for i, a := range e.Args {
				sub, err := p.patternOf(a, false, line)
				if err != nil {
					return nil, err
				}
				parts[i] = sub
			}
			return &Apply{Fn: &Var{Name: PatTupleMark}, Args: parts}, nil
		}
		if v.Tag || root && !LanguageSignature[v.Name] {
			// a constructor applied to its payload's pattern, written with its
			// tag or, in a core test's source, by its bare name
			if PlantNestedTagBinds && !root {
				break
			}
			return tagAt(&Var{Name: v.Name, Tag: true}, e.Args)
		}
	}
	return nil, fmt.Errorf("line %d: %s is no pattern: a pattern is a tag, a tuple, a name, `_`, a literal or `x ∈ S`",
		line, ShowTerm(Desugar(x)))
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
	case headIs(s, SepName) && len(s.Kids) == 4 && s.Kids[1].Kind == KName && !HasFormula(s.Kids[3]) && !PlantSeparationUntested:
		// {y ∈ B : φ} IS TESTED BY χ_B ∧ φ where φ runs, a quantifier never (ADR 0229)
		base, err := chi(s.Kids[2], v)
		if err != nil {
			return nil, err
		}
		phi := App(Fn([]string{s.Kids[1].Name}, s.Kids[3]), v)
		if v.Kind == KName {
			phi = renameFree(s.Kids[3], map[string]string{s.Kids[1].Name: v.Name})
		}
		return andTerm(base, phi), nil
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

// PlantSeparationUntested refuses a separation as a test, as before (TestAReplacementIsItsImage).
var PlantSeparationUntested bool

// PlantNoStringPattern refuses a string literal as a pattern, as before (TestAStringLiteralIsAPattern).
var PlantNoStringPattern bool

// PlantStringPointNoLead reads a string's bytes as a number with no leading 1, so "" and "\u{0}" are one point and the second's arm
// is said to be dead (TestAStringLiteralIsAPattern).
var PlantStringPointNoLead bool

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
	case s.lit != nil && s.lit.Kind == KStr:
		// A STRING LITERAL IS A POINT of Σ*, an infinite discrete set, and s ↦ the integer 1·bytes(s) reads in base 256 is injective
		// (the leading 1 keeps a first NUL), so the coverage decided on integer points is exact on strings (ADR 0162 item 9)
		lead := []byte{1}
		if PlantStringPointNoLead {
			lead = nil
		}
		n := new(big.Int).SetBytes(append(lead, s.lit.Str...))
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

// ---- a pattern as a tree ----

type pkind int

const (
	pWild   pkind = iota // `_`, or a name binding the value
	pScalar              // a literal or `x ∈ S`, with an optional name
	pTag                 // ι_c(p), its payload's pattern p or none
	pTuple               // p₁ × … × pₙ
)

// pnode is a pattern after its constructors are resolved.
type pnode struct {
	kind pkind
	sc   scalar   // pScalar's test, and pWild's or pScalar's name
	ref  ctorRef  // pTag's constructor
	idx  int      // pTag's variant: its index in the declaration
	kids []*pnode // pTag: its payload's pattern, or none; pTuple: the parts
	line int32    // pTuple: where it is written, 0 where none is known
}

func (n *pnode) show() string {
	switch n.kind {
	case pTag:
		s := "'" + ShowName(n.ref.local)
		if len(n.kids) == 1 {
			s += "(" + n.kids[0].show() + ")"
		}
		return s
	case pTuple:
		var ps []string
		for _, k := range n.kids {
			ps = append(ps, k.show())
		}
		return "(" + strings.Join(ps, ", ") + ")"
	}
	return n.sc.show()
}

// known: every constant the pattern holds is one the reader folded, so its
// region is decided here; a set with a variable end is decided by the logic.
func (n *pnode) known() bool {
	if n.kind == pScalar {
		_, ok := n.sc.region()
		return ok
	}
	for _, k := range n.kids {
		if !k.known() {
			return false
		}
	}
	return true
}

// readPat is a pattern's tree. At the root a name is a tag (the spelling every
// case had); below it, a name binds and a tag is (#pat-tag c p).
func readPat(t *Term, look ctorLookup, root bool) (*pnode, error) {
	tag := func(head *Term, sub *Term) (*pnode, error) {
		if head.Kind != KName {
			return nil, fmt.Errorf("case: %s is no pattern", ShowTerm(head))
		}
		ctor, err := look(head.Name)
		if err != nil {
			return nil, err
		}
		n := &pnode{kind: pTag, ref: ctor, idx: variantIndex(ctor.ref.sum, ctor.local)}
		payload := ctor.ref.sum.payloadOf(ctor.local) != ""
		if sub != nil {
			if !payload {
				return nil, fmt.Errorf("case: %s carries no payload, so it has nothing to match — write `%s`", head.Name, head.Name)
			}
			k, err := readPat(sub, look, false)
			if err != nil {
				return nil, err
			}
			n.kids = []*pnode{k}
		}
		return n, nil
	}
	switch {
	case t.Kind == KName && t.Name == "_":
		return &pnode{kind: pWild}, nil
	case t.Kind == KName && !root:
		return &pnode{kind: pWild, sc: scalar{name: t.Name}}, nil
	case t.Kind == KName:
		return tag(t, nil)
	case headIs(t, PatNameMark):
		return &pnode{kind: pWild, sc: scalar{name: t.Kids[1].Name}}, nil
	case headIs(t, PatLitMark), headIs(t, PatInMark):
		s, _ := readScalar(t)
		return &pnode{kind: pScalar, sc: s}, nil
	case headIs(t, PatTupleMark):
		n := &pnode{kind: pTuple, line: t.Line}
		for _, k := range t.Kids[1:] {
			c, err := readPat(k, look, false)
			if err != nil {
				return nil, err
			}
			n.kids = append(n.kids, c)
		}
		return n, nil
	case headIs(t, PatTagMark) && (len(t.Kids) == 2 || len(t.Kids) == 3):
		var sub *Term
		if len(t.Kids) == 3 {
			sub = t.Kids[2]
		}
		return tag(t.Kids[1], sub)
	case t.Kind == KApp && len(t.Kids) == 2 && root:
		return tag(t.Kids[0], t.Kids[1])
	case t.Kind == KApp && len(t.Kids) > 2 && root:
		return nil, fmt.Errorf("case: a clause pattern is a tag with one pattern for its payload; got %s", t)
	}
	return nil, fmt.Errorf("case: %s is no pattern", ShowTerm(t))
}

type patArm struct {
	isElse bool
	pat    *pnode
	guard  *Term
	body   *Term
}

func (a patArm) show() string {
	s := a.pat.show()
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
			headIs(t, PatTupleMark) || headIs(t, PatTagMark)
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
		if pat.Kind == KName && pat.Name == "else" {
			if i+2 != len(rest) {
				return nil, fmt.Errorf("case: `else` must be the last clause; the ones after it could never be reached")
			}
			a.isElse = true
			a.pat = &pnode{kind: pWild}
		} else if a.pat, err = readPat(pat, look, true); err != nil {
			return nil, err
		}
		arms = append(arms, a)
	}

	// THE REGIME is the root's: a variant, a tuple or a scalar
	var on *sumRef
	arity, isBool, isInt := -1, false, false
	for _, a := range arms {
		switch n := a.pat; n.kind {
		case pTag:
			if on != nil && n.ref.ref.key != on.key {
				return nil, fmt.Errorf("case: %s is a constructor of %s, but this case is on %s — one case "+
					"eliminates one variant type", ShowName(n.ref.local), n.ref.ref.key, on.key)
			}
			r := n.ref.ref
			on = &r
		case pTuple:
			if arity >= 0 && len(n.kids) != arity {
				return nil, fmt.Errorf("case: %s has %d parts and another arm %d: one case takes one tuple apart", n.show(), len(n.kids), arity)
			}
			arity = len(n.kids)
		case pScalar:
			if n.sc.lit != nil && n.sc.lit.Kind == KBool {
				isBool = true
			} else {
				isInt = true
			}
			if n.sc.set != nil && isBool {
				return nil, fmt.Errorf("case: %s is a pattern on an integer, and this case is on a Boolean", n.show())
			}
		}
	}
	switch {
	case arity >= 0 && (on != nil || isBool || isInt):
		return nil, fmt.Errorf("case: a tuple pattern and a pattern on a tag, an integer or a Boolean do not mix: the case is on a tuple")
	case on != nil && (isBool || isInt):
		for _, a := range arms {
			if a.pat.kind == pScalar {
				return nil, fmt.Errorf("case: %s is a pattern on an integer, and this case is on the variant %s", a.pat.show(), on.key)
			}
		}
	case isBool && isInt:
		return nil, fmt.Errorf("case: its patterns are of different sets: tags, integers and Booleans do not mix")
	}

	last := arms[len(arms)-1]
	complete, missing, left, err := decideArms(arms, on)
	if err == nil && (hasOwnAgain(last.body) || PlantTagsCoverUnasked) {
		if len(missing) > 0 {
			err = fmt.Errorf("%s", CaseLeaves(on.sum.Name, missing))
		} else if left != "" {
			err = fmt.Errorf("%s", left)
		}
	}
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
	// the names a pattern below the root takes a value apart into
	gq := 0
	for {
		clash := false
		for n := range seen {
			if strings.HasPrefix(n, fmt.Sprintf("#q%d-", gq)) {
				clash = true
				break
			}
		}
		if !clash {
			break
		}
		gq++
	}
	inner := 0
	fresh := func() string { inner++; return fmt.Sprintf("#q%d-%d", gq, inner) }
	m := &matcher{fresh: fresh}

	// what an arm tests and binds: at the root the value is already taken apart
	armOf := func(a patArm, claim bool) (*Term, func(*Term) *Term, error) {
		m.claim = claim
		n := a.pat
		switch {
		case a.isElse:
			return nil, idWrap, nil
		case arity >= 0 && n.kind == pTuple:
			var vals []*Term
			for j := range n.kids {
				vals = append(vals, Name(partName(j)))
			}
			return m.all(n.kids, vals)
		case on != nil && n.kind == pTag:
			eq := m.tagTest(Name(tagName(k)), n)
			if m.alone && len(on.sum.Variants) > 1 {
				eq = nil
			}
			if len(n.kids) == 0 {
				return eq, idWrap, nil
			}
			t, w, err := m.node(n.kids[0], Name(slotName(on.sum.SlotOf(n.ref.local), k)))
			return andTerm(eq, t), w, err
		case n.kind == pWild && n.sc.name != "" && (arity >= 0 || on != nil):
			// the whole value, rebuilt by the product's η
			kids := []*Term{Name("#k")}
			if on != nil {
				kids = append(kids, Name(tagName(k)))
				for j := 0; j < slots; j++ {
					kids = append(kids, Name(slotName(j, k)))
				}
			} else {
				for j := 0; j < arity; j++ {
					kids = append(kids, Name(partName(j)))
				}
			}
			whole := Fn([]string{"#k"}, &Term{Kind: KApp, Kids: kids})
			x := n.sc.name
			return nil, func(b *Term) *Term { return App(Fn([]string{x}, b), whole) }, nil
		case n.kind == pWild && (arity >= 0 || on != nil):
			return nil, idWrap, nil
		}
		return m.node(n, Name(valueName))
	}
	full := func(a patArm, claim bool) (*Term, func(*Term) *Term, error) {
		t, w, err := armOf(a, claim)
		if err != nil {
			return nil, nil, err
		}
		if a.guard != nil {
			t = andTerm(t, w(a.guard))
		}
		return t, w, nil
	}

	_, lw, err := full(last, false)
	if err != nil {
		return nil, err
	}
	body := lw(last.body)
	if !last.isElse {
		m.alone = true
		t, _, err := armOf(last, false)
		m.alone = false
		if err != nil {
			return nil, err
		}
		if t != nil {
			body = ofItsSet(t, body)
		}
	}
	if !last.isElse && !complete && !PlantCaseCoverDropped {
		o, _, err := full(last, true)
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
			def := CaseCoverDef
			if left != "" {
				def += SaidSep + left
			}
			body = App(Name(RequireWhereName), Str(def), o, body)
		}
	}
	if len(missing) > 0 && !PlantCaseCoverDropped {
		var none *Term // the value is of none that has no arm
		for i := len(missing) - 1; i >= 0; i-- {
			j := slices.IndexFunc(on.sum.Variants, func(v Variant) bool { return v.Name == missing[i] })
			not := App(Name("if"), App(Name("="), Name(tagName(k)), Int(int64(j))), Bool(false), Bool(true))
			if none == nil {
				none = not
			} else {
				none = App(Name("if"), not, none, Bool(false))
			}
		}
		body = App(Name(RequireWhereName), Str(strings.Join(append([]string{CaseCoverDef, ShowSet(on.sum.Name)}, missing...), SaidSep)), none, body)
	}
	for i := len(arms) - 2; i >= 0; i-- {
		t, w, err := full(arms[i], false)
		if err != nil {
			return nil, err
		}
		body = App(Name("if"), t, w(arms[i].body), body)
	}
	switch {
	case arity >= 0:
		// a tuple is eliminated by application to a function of its parts
		params := make([]string, arity)
		for j := range params {
			params[j] = partName(j)
		}
		return &Term{Kind: KApp, Kids: []*Term{scrut, Fn(params, body)}}, nil
	case on == nil:
		return App(Fn([]string{valueName}, body), scrut), nil
	}
	params := []string{tagName(k)}
	for j := 0; j < slots; j++ {
		params = append(params, slotName(j, k))
	}
	return &Term{Kind: KApp, Kids: []*Term{scrut, Fn(params, body)}}, nil
}

func idWrap(b *Term) *Term { return b }

// matcher writes a pattern's test and the binding of its names over a value term.
// Below the root a tag's value and a tuple's are taken apart by application, the
// product's own eliminator: (v (fn (t s…) …)) and (v (fn (x₁ … xₙ) …)).
type matcher struct {
	alone bool // the tests of sets of one case, and no others: those of an arm that every value left is in
	claim bool // in an obligation a tag is its integer, which a claim's term keeps
	fresh func() string
}

func (m *matcher) tagTest(t *Term, n *pnode) *Term {
	if m.claim {
		return App(Name("="), t, Int(int64(n.idx)))
	}
	return App(Name("="), t, Name(n.ref.tag))
}

// node is n's test on v, nil where it holds of every value, and the binding of
// its names around a body.
func (m *matcher) node(n *pnode, v *Term) (*Term, func(*Term) *Term, error) {
	bind := func(name string) func(*Term) *Term {
		if name == "" {
			return idWrap
		}
		// a value a pattern takes apart is a variable, the elimination's binder,
		// so the name is that variable: substituted, the atoms a claim reads stay
		// as the program wrote them
		if v.Kind == KName {
			return func(b *Term) *Term { return renameFree(b, map[string]string{name: v.Name}) }
		}
		return func(b *Term) *Term { return App(Fn([]string{name}, b), v) }
	}
	switch n.kind {
	case pWild:
		return nil, bind(n.sc.name), nil
	case pScalar:
		t, err := n.sc.test(v)
		if m.alone {
			t = nil
		}
		return t, bind(n.sc.name), err
	case pTag:
		sum := n.ref.ref.sum
		t := m.fresh()
		params := []string{t}
		for range sum.Slots() {
			params = append(params, m.fresh())
		}
		test := m.tagTest(Name(t), n)
		if m.alone && len(sum.Variants) > 1 {
			test = nil
		}
		w := idWrap
		if len(n.kids) == 1 {
			kt, kw, err := m.node(n.kids[0], Name(params[1+sum.SlotOf(n.ref.local)]))
			if err != nil {
				return nil, nil, err
			}
			test = andTerm(test, kt)
			w = kw
		}
		var out *Term
		if test != nil {
			out = App(v, Fn(params, test))
		}
		if !n.binds() {
			return out, idWrap, nil
		}
		return out, func(b *Term) *Term { return App(v, Fn(params, w(b))) }, nil
	case pTuple:
		params := make([]string, len(n.kids))
		vals := make([]*Term, len(n.kids))
		for j := range params {
			params[j] = m.fresh()
			vals[j] = Name(params[j])
		}
		t, w, err := m.all(n.kids, vals)
		if err != nil {
			return nil, nil, err
		}
		var test *Term
		if t != nil {
			test = n.apart(v, params, t)
		}
		if !n.binds() {
			return test, idWrap, nil
		}
		return test, func(b *Term) *Term { return n.apart(v, params, w(b)) }, nil
	}
	return nil, idWrap, nil
}

// apart is the product v taken apart by the tuple n, at the line n is written on: a tuple of another arity is refused there.
func (n *pnode) apart(v *Term, params []string, b *Term) *Term {
	t := App(v, Fn(params, b))
	t.Line = n.line
	return t
}

// binds: the pattern names a part of the value, so a body needs it taken apart.
func (n *pnode) binds() bool {
	if n.sc.name != "" {
		return true
	}
	for _, k := range n.kids {
		if k.binds() {
			return true
		}
	}
	return false
}

// all is the conjunction of each pattern's test on its value, and their bindings.
func (m *matcher) all(ns []*pnode, vs []*Term) (*Term, func(*Term) *Term, error) {
	var test *Term
	var ws []func(*Term) *Term
	for j, n := range ns {
		t, w, err := m.node(n, vs[j])
		if err != nil {
			return nil, nil, err
		}
		test = andTerm(test, t)
		ws = append(ws, w)
	}
	return test, func(b *Term) *Term {
		for j := len(ws) - 1; j >= 0; j-- {
			b = ws[j](b)
		}
		return b
	}, nil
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

// ---- usefulness: what the patterns alone decide ----

// decideArms is Maranget's usefulness (*Warnings for pattern matching*, JFP 2007)
// on the arms as a pattern matrix. A row q is useful after rows P when some value
// matches q and no row of P: U(P, q). Then an arm i is dead when U(P₁…ᵢ₋₁, pᵢ) is
// false, the arms cover the set when U(P, _) is false, and `else` is dead when the
// arms before it cover it. The recursion takes a column apart by its head
// constructors: a variant by its tags, a tuple by its parts, and a column of
// integers by the pieces its patterns' ends cut ℤ into, finitely many, each inside
// or outside every pattern. A guarded row, or one whose set has a variable end,
// covers nothing here; the last arm's obligation decides what this does not.
//
// missing are the constructors no arm names, and left what the arms leave besides, for their obligations to be refused with. IT WAS A REFUSAL HERE, no fact being able to cover a constructor; a set may leave one out since ADR 0308, `c ∈ Colour ∖ 'blue`, and a guard says it of a value
// (`if c != 'blue { case c { … } }`), so that the arms cover the value is a claim there too, one rule for tags and integers (the book's finding 396).
func decideArms(arms []patArm, on *sumRef) (complete bool, missing []string, left string, err error) {
	d := &decider{}
	var rows [][]*pnode
	for _, a := range arms {
		if a.isElse {
			if !d.useful(rows, []*pnode{{kind: pWild}}) {
				if on != nil {
					return false, nil, "", fmt.Errorf("case on %s: every variant is matched, so `else` is dead code — remove it", on.sum.Name)
				}
				return false, nil, "", fmt.Errorf("case: every value is matched above it, so `else` is dead code — remove it")
			}
			continue
		}
		if !d.useful(rows, []*pnode{a.pat}) {
			if d.err != nil {
				return false, nil, "", d.err
			}
			return false, nil, "", fmt.Errorf("case: the arm %s can never be chosen: every value it matches is taken by the arms above it", a.pat.show())
		}
		if d.err != nil {
			return false, nil, "", d.err
		}
		if a.guard == nil && a.pat.known() {
			rows = append(rows, []*pnode{a.pat})
		}
	}
	complete = !d.useful(rows, []*pnode{{kind: pWild}})
	if d.err != nil {
		return false, nil, "", d.err
	}
	if complete {
		return true, nil, "", nil
	}
	last := arms[len(arms)-1]
	decided := true // every arm is in rows: none guarded, none with a variable end
	for _, a := range arms {
		decided = decided && (a.isElse || a.guard == nil && a.pat.known())
	}
	if on != nil && !last.isElse {
		// A CONSTRUCTOR NO ARM NAMES: its value may be in a set without it, `Colour ∖ 'blue`, which the proof knows and the arms do not. What the arms leave besides is said below
		catchAll := false
		named := map[string]bool{}
		for _, a := range arms {
			if a.pat.kind != pTag {
				catchAll = true
			} else {
				named[a.pat.ref.local] = true
			}
		}
		for i, v := range on.sum.Variants {
			if !named[v.Name] && !catchAll {
				missing = append(missing, v.Name)
				n := &pnode{kind: pTag, idx: i, ref: ctorRef{ref: *on, local: v.Name}}
				if v.Payload != "" {
					n.kids = wilds(1)
				}
				rows = append(rows, []*pnode{n})
			}
		}
		if len(missing) > 0 {
			if complete = !d.useful(rows, []*pnode{{kind: pWild}}); complete || d.err != nil {
				return complete, missing, "", d.err
			}
		}
	}
	// A VALUE NO ARM MATCHES, named (Maranget's algorithm I), where every arm is
	// decided here and the value differs from them in its tags alone.
	if decided && !last.isElse {
		if w := witness(rows, 1); w != nil && !w[0].hasPiece() {
			return false, missing, fmt.Sprintf("case is not exhaustive: %s is matched by no arm. Add the arm, or an `else`", w[0].show()), nil
		}
	}
	return false, missing, "", nil
}

// hasPiece: the witness names an integer, which the scrutinee's facts may exclude.
func (n *pnode) hasPiece() bool {
	if n.kind == pScalar {
		return true
	}
	for _, k := range n.kids {
		if k.hasPiece() {
			return true
		}
	}
	return false
}

// witness is Maranget's I(P, n): a vector of n patterns matched by no row of P, or
// nil when every value is matched.
func witness(P [][]*pnode, n int) []*pnode {
	if n == 0 {
		if len(P) == 0 {
			return []*pnode{}
		}
		return nil
	}
	var sum *Sum
	var proto *pnode
	tuple, ints, bools := -1, false, false
	for _, h := range heads(P) {
		switch h.kind {
		case pTag:
			sum, proto = h.ref.ref.sum, h
		case pTuple:
			tuple = len(h.kids)
		case pScalar:
			if h.sc.lit != nil && h.sc.lit.Kind == KBool {
				bools = true
			} else if h.known() {
				ints = true
			}
		}
	}
	prepend := func(h *pnode, w []*pnode) []*pnode { return append([]*pnode{h}, w...) }
	switch {
	case tuple >= 0:
		w := witness(specTuple(P, tuple), tuple+n-1)
		if w == nil {
			return nil
		}
		return prepend(&pnode{kind: pTuple, kids: w[:tuple]}, w[tuple:])
	case sum != nil:
		arity := func(c int) int {
			if sum.payloadOf(sum.Variants[c].Name) != "" {
				return 1
			}
			return 0
		}
		tagged := func(c int, kids []*pnode) *pnode {
			v := sum.Variants[c].Name
			r := proto.ref
			r.tag = TagSym(strings.TrimSuffix(strings.TrimSuffix(r.tag, "#tag"), TagSym(r.local))+v) + "#tag"
			r.local = v
			t := &pnode{kind: pTag, ref: r, idx: c}
			if arity(c) == 1 {
				t.kids = []*pnode{{kind: pWild}}
				if len(kids) == 1 {
					t.kids = kids
				}
			}
			return t
		}
		present := map[int]bool{}
		for _, h := range heads(P) {
			if h.kind == pTag {
				present[h.idx] = true
			}
		}
		if len(present) == len(sum.Variants) {
			for c := range sum.Variants {
				if w := witness(specTag(P, c, arity(c)), arity(c)+n-1); w != nil {
					return prepend(tagged(c, w[:arity(c)]), w[arity(c):])
				}
			}
			return nil
		}
		w := witness(defaultRows(P), n-1)
		if w == nil {
			return nil
		}
		for c := range sum.Variants {
			if !present[c] {
				return prepend(tagged(c, nil), w)
			}
		}
	case ints || bools:
		universe := interval{}
		if bools {
			universe = interval{big.NewInt(0), big.NewInt(1)}
		}
		for _, p := range cut(heads(P), universe) {
			if w := witness(specInt(P, p), n-1); w != nil {
				lo := p.lo
				if lo == nil {
					lo = p.hi
				}
				lit := IntLiteral(lo.String())
				if bools {
					lit = Bool(lo.Sign() != 0)
				}
				return prepend(&pnode{kind: pScalar, sc: scalar{lit: lit}}, w)
			}
		}
		return nil
	}
	w := witness(defaultRows(P), n-1)
	if w == nil {
		return nil
	}
	return prepend(&pnode{kind: pWild}, w)
}

type decider struct{ err error }

func wilds(n int) []*pnode {
	out := make([]*pnode, n)
	for i := range out {
		out[i] = &pnode{kind: pWild}
	}
	return out
}

func isWild(n *pnode) bool { return n.kind == pWild || n.kind == pScalar && !n.known() }

// useful is U(P, q).
func (d *decider) useful(P [][]*pnode, q []*pnode) bool {
	if d.err != nil {
		return true
	}
	if len(q) == 0 {
		return len(P) == 0
	}
	h := q[0]
	// the column's kind, from its heads
	var sum *Sum
	var key string
	tuple, ints, bools := -1, false, false
	for _, n := range append(heads(P), h) {
		switch n.kind {
		case pTag:
			if sum != nil && n.ref.ref.key != key {
				d.err = fmt.Errorf("case: %s is a constructor of %s, and another pattern in its place is of %s", n.show(), ShowSet(n.ref.ref.key), ShowSet(key))
				return true
			}
			sum, key = n.ref.ref.sum, n.ref.ref.key
		case pTuple:
			tuple = len(n.kids)
		case pScalar:
			if n.sc.lit != nil && n.sc.lit.Kind == KBool {
				bools = true
			} else {
				ints = true
			}
		}
	}
	if (sum != nil && (tuple >= 0 || ints || bools)) || (tuple >= 0 && (ints || bools)) || ints && bools {
		d.err = fmt.Errorf("case: its patterns are of different sets in one place: tags, tuples, integers and Booleans do not mix")
		return true
	}
	rest := q[1:]
	switch {
	case tuple >= 0:
		args := wilds(tuple)
		if h.kind == pTuple {
			args = h.kids
		}
		return d.useful(specTuple(P, tuple), append(append([]*pnode(nil), args...), rest...))
	case sum != nil:
		arity := func(c int) int {
			if sum.payloadOf(sum.Variants[c].Name) != "" {
				return 1
			}
			return 0
		}
		if h.kind == pTag {
			args := wilds(arity(h.idx))
			if len(h.kids) == 1 {
				args = h.kids
			}
			return d.useful(specTag(P, h.idx, arity(h.idx)), append(append([]*pnode(nil), args...), rest...))
		}
		present := map[int]bool{}
		for _, n := range heads(P) {
			if n.kind == pTag {
				present[n.idx] = true
			}
		}
		if len(present) == len(sum.Variants) {
			for c := range sum.Variants {
				if d.useful(specTag(P, c, arity(c)), append(wilds(arity(c)), rest...)) {
					return true
				}
			}
			return false
		}
		return d.useful(defaultRows(P), rest)
	case ints || bools:
		universe := interval{}
		if bools {
			universe = interval{big.NewInt(0), big.NewInt(1)}
		}
		pieces := cut(append(heads(P), h), universe)
		if !isWild(h) {
			r, _ := h.sc.region()
			for _, p := range pieces {
				if region(r).holds(p) && d.useful(specInt(P, p), rest) {
					return true
				}
			}
			return false
		}
		covered := true
		for _, p := range pieces {
			in := false
			for _, n := range heads(P) {
				if !isWild(n) {
					if r, _ := n.sc.region(); region(r).holds(p) {
						in = true
						break
					}
				}
			}
			covered = covered && in
		}
		if covered {
			for _, p := range pieces {
				if d.useful(specInt(P, p), rest) {
					return true
				}
			}
			return false
		}
		return d.useful(defaultRows(P), rest)
	}
	return d.useful(defaultRows(P), rest)
}

func heads(P [][]*pnode) []*pnode {
	out := make([]*pnode, 0, len(P))
	for _, r := range P {
		out = append(out, r[0])
	}
	return out
}

// specTag is S(c, P): the rows whose head admits tag c, its payload's pattern first.
func specTag(P [][]*pnode, c, arity int) [][]*pnode {
	var out [][]*pnode
	for _, r := range P {
		switch n := r[0]; {
		case n.kind == pTag && n.idx == c:
			args := wilds(arity)
			if len(n.kids) == 1 {
				args = n.kids
			}
			out = append(out, append(append([]*pnode(nil), args...), r[1:]...))
		case isWild(n):
			out = append(out, append(wilds(arity), r[1:]...))
		}
	}
	return out
}

// specTuple is the rows with their head tuple's parts in its place.
func specTuple(P [][]*pnode, n int) [][]*pnode {
	var out [][]*pnode
	for _, r := range P {
		if r[0].kind == pTuple {
			out = append(out, append(append([]*pnode(nil), r[0].kids...), r[1:]...))
		} else {
			out = append(out, append(wilds(n), r[1:]...))
		}
	}
	return out
}

// specInt is the rows whose head holds the piece p.
func specInt(P [][]*pnode, p interval) [][]*pnode {
	var out [][]*pnode
	for _, r := range P {
		n := r[0]
		if isWild(n) {
			out = append(out, r[1:])
			continue
		}
		if reg, _ := n.sc.region(); region(reg).holds(p) {
			out = append(out, r[1:])
		}
	}
	return out
}

// defaultRows is D(P): the rows whose head admits every value.
func defaultRows(P [][]*pnode) [][]*pnode {
	var out [][]*pnode
	for _, r := range P {
		if isWild(r[0]) {
			out = append(out, r[1:])
		}
	}
	return out
}

// cut is the pieces the patterns' ends cut the universe into: every pattern
// holds each piece wholly or not at all.
func cut(ns []*pnode, universe interval) []interval {
	var at []*big.Int
	for _, n := range ns {
		if isWild(n) {
			continue
		}
		r, _ := n.sc.region()
		for _, iv := range r {
			if iv.lo != nil {
				at = append(at, iv.lo)
			}
			if iv.hi != nil {
				at = append(at, new(big.Int).Add(iv.hi, big.NewInt(1)))
			}
		}
	}
	if universe.lo != nil {
		at = append(at, universe.lo)
	}
	if universe.hi != nil {
		at = append(at, new(big.Int).Add(universe.hi, big.NewInt(1)))
	}
	sort.Slice(at, func(i, j int) bool { return at[i].Cmp(at[j]) < 0 })
	var cuts []*big.Int
	for _, c := range at {
		if len(cuts) == 0 || cuts[len(cuts)-1].Cmp(c) != 0 {
			cuts = append(cuts, c)
		}
	}
	var pieces []interval
	lo := (*big.Int)(nil)
	for _, c := range cuts {
		pieces = append(pieces, interval{lo, new(big.Int).Sub(c, big.NewInt(1))})
		lo = c
	}
	pieces = append(pieces, interval{lo, nil})
	var out []interval
	for _, p := range pieces {
		if !(region{universe}).holds(p) {
			continue
		}
		if PlantSinglePieceDropped && p.lo != nil && p.hi != nil && p.lo.Cmp(p.hi) == 0 {
			continue
		}
		out = append(out, p)
	}
	return out
}

// holds is p ⊆ r.
func (r region) holds(p interval) bool {
	for _, o := range r {
		if (o.lo == nil || p.lo != nil && o.lo.Cmp(p.lo) <= 0) && (o.hi == nil || p.hi != nil && p.hi.Cmp(o.hi) <= 0) {
			return true
		}
	}
	return false
}
