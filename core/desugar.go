package core

import (
	"fmt"
	"strings"
)

// D, DESUGARING — docs/spec/abstract.md §6.
//
// D maps a tree of Σ into today's core Λ⁺: the atom's seven term kinds, plus the
// forms Load still expands (`case`, `try`, `expect`, a cell's `#cell`, `build`,
// `build-map`, the variadic and out-cell rewrites). Choosing Λ⁺ makes D the
// reader's output, so every stage after the reader is unchanged.
//
// D is a homomorphism: one clause per operator, each a context applied to the
// images of its arguments, computed bottom-up. Each clause builds exactly the
// term the core has read for the form since before J (Theorem D3, held by
// cmd/check's byte-identical emission). A derived operator's clause is its
// definition's (abstract.md §2.7), written out.
//
// D is memoized per node, so the reader may ask for a subtree's image while it
// is still building the tree around it — a message quotes the term a program
// wrote, as the reader always has — and the image is computed once.
type desugarer struct {
	// treeOf is each definition's term's declaration tree (Form.Tree, frontend-research step 3)
	treeOf map[*Term]Expr
	// declOf is the declaration a definition's term is of (made)
	declOf map[*Term]Decl
	// secondOf are the claims a second definition's header writes (oversets.go), and logic which of the module's definitions its file says are the logic's
	secondOf map[*Term][]Written
	logic    map[string]string
	memo     map[Tail]*Term
	// lifting marks each anonymous λ that carries a claim (ClaimedLamName),
	// which placed lifts to a definition of its own (liftClaimed); roots are
	// the definitions' own λs, whose claims are their `sig`s
	lifting bool
	roots   map[*Lam]bool
	claimed []*Lam
	asked   map[*Apply]bool // the inclusions a condition asks (condition)
	bound   []string        // the enclosing λs' parameters, the innermost last
	numbers map[string]ends // the file's constants that are numbers, for a set that ends at one of them and a parameter (telescope.go)
}

// binds is whether x is a parameter of a λ around the term in hand.
func (d *desugarer) binds(x string) bool {
	for _, y := range d.bound {
		if y == x {
			return true
		}
	}
	return false
}

// PlantStaticSetUnread reads a binder's set that its definition is given as a set's name (TestABinderClaimsTheSetItsDefinitionIsGiven).
var PlantStaticSetUnread bool

func newDesugarer() *desugarer { return &desugarer{memo: map[Tail]*Term{}, roots: map[*Lam]bool{}} }

// term is D(a).
func (d *desugarer) term(a Tail) *Term {
	if t, ok := d.memo[a]; ok {
		return t
	}
	t := d.build(a)
	// A LINE IS AN ATTRIBUTE (set-aside-2026-12-10 §2): D's image of a node carries the node's line, unless it is already an inner
	// node's, whose line is nearer the text. PlantLineUncarried leaves every term lineless.
	if l := LineOf(a); l > 0 && t.Line == 0 && !PlantLineUncarried {
		t.Line = int32(l)
	}
	d.memo[a] = t
	return t
}

// PlantLineUncarried carries no line through D, so a refusal of the evaluator says none (TestARefusalSaysItsLine).
var PlantLineUncarried bool

// roundSet is a rounding's set as its canonical type, a string term, as an
// ascription's is: `Int` is the set int, as in a header.
func (d *desugarer) roundSet(e Expr) *Term {
	set := d.term(e)
	if set.Kind == KName && isLangSpelling(set.Name) && set.Name != NatSet {
		set = Name(unsetName(set.Name))
	}
	if ty := TypeTerm(rangeType(set)); ty != "" {
		set = Str(ty)
	}
	return set
}

func (d *desugarer) terms(as []Expr) []*Term {
	out := make([]*Term, len(as))
	for i, a := range as {
		out[i] = d.term(a)
	}
	return out
}

// suchThat is { x ∈ S : φ } where a value stands, (#such S (fn (x) φ)): a set is its membership (ADR 0308), and the logic holds one as its base and its condition. nil where s is no
// separation.
func (d *desugarer) suchThat(s Expr) *Term {
	a, ok := s.(*Apply)
	if !ok || len(a.Args) != 3 {
		return nil
	}
	h, ok := a.Fn.(*Var)
	x, isVar := a.Args[0].(*Var)
	if !ok || !isVar || h.Name != SepName {
		return nil
	}
	base := d.suchThat(a.Args[1])
	if base == nil {
		s := a.Args[1]
		if _, named := s.(*Var); !named && !PlantOpenSetNoValue { // its base a set's value, as the set alone would be
			if a, is := s.(*Apply); is && isIntSet(a) { // by its text, since a header holds no range where a value stands
				s = &Apply{Fn: &Var{Name: SetOfName}, Args: []Expr{s}}
			} else if b := setValue(s); b != nil {
				s = b
			}
		}
		base = d.term(s)
	}
	return App(Name(SuchName), base, Fn([]string{x.Name}, d.term(a.Args[2])))
}

// PlantConditionUngiven leaves a set with a condition the tree of its text where a law is given it, whose binder nothing binds (TestALawIsSaidOnce).
var PlantConditionUngiven bool

// PlantBinderSetDropped reads a binder's separation as a type's spelling, as before (TestABindersSetIsOwed).
var PlantBinderSetDropped bool

// condition is a condition's term. WHERE ONE IS, `S ⊆ T` IS ASKED OF TWO SETS (ADR 0314), itself or a part of a connective of it; anywhere else an operator on sets is refused, a set having no representation.
func (d *desugarer) condition(c Expr) *Term {
	var in func(xs ...Expr)
	in = func(xs ...Expr) {
		for _, x := range xs {
			switch x := x.(type) {
			case *Apply:
				if v, ok := x.Fn.(*Var); ok && v.Name == "⊆" && len(x.Args) == 2 {
					if d.asked == nil {
						d.asked = map[*Apply]bool{}
					}
					d.asked[x] = true
				}
			case *And:
				in(x.Xs...)
			case *Or:
				in(x.Xs...)
			case *Not:
				in(x.X)
			}
		}
	}
	in(c)
	return d.term(c)
}

func (d *desugarer) build(a Tail) *Term {
	switch a := a.(type) {
	case *Var:
		if a.Tag {
			return Name(TagSym(a.Name)) // a tag, which no binder binds (tagsym.go)
		}
		return Name(a.Name)
	case *Lit:
		return a.T
	case *EmptyList:
		return &Term{Kind: KApp}
	case *Lam:
		d.bound = append(d.bound, a.Params...)
		body := d.term(a.Body)
		d.bound = d.bound[:len(d.bound)-len(a.Params)]
		if a.Claim != nil && d.lifting && !d.roots[a] {
			// A CLAIMED λ is marked with its claim's index, and placed lifts it
			d.claimed = append(d.claimed, a)
			return App(Name(ClaimedLamName), Int(int64(len(d.claimed)-1)), Fn(a.Params, body))
		}
		if len(a.Borrows) > 0 {
			// A BORROWED PARAMETER IS A PLACE in the body (local.md §2.1).
			kids := []*Term{Name(BorrowName)}
			for _, p := range a.Borrows {
				kids = append(kids, Name(p))
			}
			body = App(kids[0], append(kids[1:], Fn(a.Borrows, body))...)
		}
		return Fn(a.Params, body)
	case *Apply:
		// MEMBERSHIP IS THE SET'S CHARACTERISTIC FUNCTION (ADR 0061, member.go)
		if v, ok := a.Fn.(*Var); ok && (v.Name == "∈" || v.Name == "∉") && len(a.Args) == 2 {
			return membership(v.Name == "∉", d.term(a.Args[0]), d.term(a.Args[1]))
		}
		if d.asked[a] {
			return App(Name(IncludedName), App(Name(SetOfName), Str(TypeTerm(d.term(a.Args[0])))), App(Name(SetOfName), Str(TypeTerm(d.term(a.Args[1])))))
		}
		if v, ok := a.Fn.(*Var); ok && v.Name == MemberName && len(a.Args) == 2 {
			return d.member(a.Args[0], a.Args[1]) // a separation inside a former (lift.go)
		}
		if v, ok := a.Fn.(*Var); ok && v.Name == SetOfName && len(a.Args) == 1 { // a set's name, a value (family.go)
			return App(Name(SetOfName), Str(TypeTerm(d.term(a.Args[0]))))
		}
		if v, ok := a.Fn.(*Var); ok && v.Name == MemberName && len(a.Args) == 4 { // what a function is applied to (domainsLifted)
			return App(Name(MemberName), d.term(a.Args[0]), d.term(a.Args[1]), Str(TypeTerm(d.term(a.Args[2]))), d.term(a.Args[3]))
		}
		// THE PRODUCT FORMER, Σ₀'s `tuple`: a tuple is a function on Fin n, and
		// its Church presentation makes the eliminator β itself (data.md §1).
		// `#k` starts no identifier, so nothing a program writes is captured.
		if v, ok := a.Fn.(*Var); ok && v.Name == "tuple" {
			return Fn([]string{"#k"}, &Term{Kind: KApp, Kids: append([]*Term{Name("#k")}, d.terms(a.Args)...)})
		}
		// A ROUNDING (ADR 0086, numbers.md §3), round(S, e) or round(S, e, 'm):
		// the set is static and carried as its canonical type, as an
		// ascription's is, and the mode as its name. (round "S" e "m").
		if v, ok := a.Fn.(*Var); ok && v.Name == RoundScopeName && len(a.Args) == 2 {
			return ScopeRounds(d.roundSet(a.Args[0]), d.term(a.Args[1]))
		}
		if v, ok := a.Fn.(*Var); ok && v.Name == RoundName && (len(a.Args) == 2 || len(a.Args) == 3) {
			set := d.roundSet(a.Args[0])
			mode := Str(RoundNearest)
			if len(a.Args) == 3 {
				if m, ok := a.Args[2].(*Var); ok && RoundModes[m.Name] {
					mode = Str(m.Name)
				} else {
					mode = d.term(a.Args[2]) // not a mode: the reducer refuses it, saying which
				}
			}
			return &Term{Kind: KApp, Kids: []*Term{Name(RoundName), set, d.term(a.Args[1]), mode}}
		}
		fn := d.term(a.Fn)
		if a.No != 0 {
			fn = numberedName(fn.Name, a.No)
		}
		args := d.terms(a.Args)
		// A SET WITH A CONDITION, GIVEN: to a law, whose parameter it is, or to a quantifier, once a set of sets is read at one, `Commutative(Even)` (suchThat).
		if v, ok := a.Fn.(*Var); ok && !PlantConditionUngiven && (v.Name == ForallName || v.Name == ExistsName || isWord(v.Name) && langSets[v.Name] == "") {
			for i, x := range a.Args {
				if s := d.suchThat(x); s != nil {
					args[i] = s
				}
			}
		}
		return &Term{Kind: KApp, Kids: append([]*Term{fn}, args...)}
	case *Index:
		return &Term{Kind: KApp, Kids: []*Term{d.term(a.Table), d.term(a.At)}}
	case *Let:
		return d.let(a.Binds, d.term(a.Body))
	case *TLet:
		return d.let(a.Binds, d.term(a.Body))
	case *Seq:
		return d.seq(a.Xs[:len(a.Xs)-1], d.term(a.Xs[len(a.Xs)-1]))
	case *TSeq:
		return d.seq(a.Xs, d.term(a.Last))
	case *If:
		return mkIf(d.condition(a.C), d.term(a.A), d.term(a.B))
	case *And:
		// (and a b …) = (if a (and b …) false), and (and) = true, its unit.
		if len(a.Xs) == 0 {
			return Bool(true)
		}
		t := d.term(a.Xs[len(a.Xs)-1])
		for i := len(a.Xs) - 2; i >= 0; i-- {
			t = conj(d.term(a.Xs[i]), t)
		}
		return t
	case *Or:
		// (or a b …) = (if a true (or b …)), and (or) = false.
		if len(a.Xs) == 0 {
			return Bool(false)
		}
		t := d.term(a.Xs[len(a.Xs)-1])
		for i := len(a.Xs) - 2; i >= 0; i-- {
			t = &Term{Kind: KApp, Kids: []*Term{Name("if"), d.term(a.Xs[i]), Bool(true), t}}
		}
		return t
	case *Not:
		return &Term{Kind: KApp, Kids: []*Term{Name("if"), d.term(a.X), Bool(false), Bool(true)}}
	case *Cond:
		guards := make([]*Term, len(a.Arms))
		bodies := make([]*Term, len(a.Arms))
		for i, arm := range a.Arms {
			if arm.Guard != nil {
				guards[i] = d.condition(arm.Guard)
			}
			bodies[i] = d.term(arm.Body)
		}
		return chain(guards, bodies)
	case *Loop:
		return d.loop(a)
	case *TLocal:
		return d.term(&Local{Binds: a.Binds, Body: tailExpr{a.Body}})
	case tailExpr:
		return d.term(a.Tail)
	case *Local:
		t := d.term(a.Body)
		for i := len(a.Binds) - 1; i >= 0; i-- {
			if a.Binds[i].Map {
				t = localMap(a.Binds[i].Name, d.term(a.Binds[i].Init), t)
				continue
			}
			if a.Binds[i].Place {
				t = localPlace(a.Binds[i].Name, d.term(a.Binds[i].Init), t)
				continue
			}
			t = localBinder(a.Binds[i].Name, d.term(a.Binds[i].Init), t)
		}
		return t
	case *Write:
		return d.write(a)
	case *The:
		if PlantBinderNumberDropped && a.No != 0 {
			return d.term(&The{Set: a.Set, E: a.E, Name: a.Name})
		}
		// THE CORE'S ASCRIPTION CARRIES ITS SET AS THE CANONICAL TYPE SPELLING,
		// the form AscribeWide writes and every consumer reads (the checker,
		// lowering, the rung above the word). Written as a term, a program's
		// `(the (int 0 9) e)` lowered `int` as a value and was refused
		// (examples/os/du.oro, the first program to write one).
		// A SET THE DEFINITION IS GIVEN, `fn id(E) { fn(v) { x ∈ E = v; x } }` (set-aside-2026-12-12 §3): E is a variable here, a static
		// set at each application (ADR 0213), so the ascription carries it and not a spelling; the evaluator reads the set it is.
		if v, ok := a.Set.(*Var); ok && d.binds(v.Name) && !PlantStaticSetUnread {
			return &Term{Kind: KApp, Kids: []*Term{numberedName(AscribeName, a.No), Name(v.Name), d.term(a.E)}}
		}
		// A BINDER IN A SEPARATION, or in a union, an intersection or a difference of ranges (setalg.go): x ∈ {t ∈ S : φ} = e is
		// x ∈ S = e and φ[x/t], owed where it is written, as a call owes a parameter's (separated). Read as a type's spelling, a
		// union's claim was dropped: `x ∈ 0..3 ∪ 5..9 = a` compiled for a = 4 (specj-2026-12-12). PlantBinderSetDropped.
		if a.Name != "" && !PlantBinderSetDropped {
			s := a.Set
			if n, ok := algebraic(s); ok {
				s = n
			}
			if x, base, phi, ok := separation(s); ok {
				return App(Fn([]string{a.Name}, App(Name(RequireWhereName), numberedStr(BinderClaim+strings.TrimPrefix(a.Name, "#"), a.No),
					d.term(renameExpr(phi, map[string]string{x: a.Name})), Name(a.Name))), d.term(&The{Set: base, E: a.E, Name: a.Name, No: a.No}))
			}
			if base, claim := lifted(s, &Var{Name: a.Name}); claim != nil {
				if PlantSeparationErased {
					return d.term(&The{Set: base, E: a.E, Name: a.Name, No: a.No})
				}
				return App(Fn([]string{a.Name}, App(Name(RequireWhereName), numberedStr(BinderClaim+strings.TrimPrefix(a.Name, "#"), a.No), d.term(claim), Name(a.Name))),
					d.term(&The{Set: base, E: a.E, Name: a.Name, No: a.No}))
			}
			if s != a.Set {
				return d.term(&The{Set: s, E: a.E, Name: a.Name, No: a.No})
			}
		}
		set := d.term(a.Set)
		ty := TypeTerm(set)
		if a.Name != "" {
			ty = AscribedSet(ty) // `x ∈ Int = e` claims ℤ, the consent (ADR 0147)
		}
		if ty != "" {
			set = Str(ty)
		}
		e := d.term(a.E)
		// A BINDER'S CLAIM IS AN OBLIGATION (ADR 0049, 0062): `b ∈ S = e` with S a
		// range marks e as a declared parameter's range marks an argument
		// (ADR 0028), decided by a literal, the intervals or the refinement layer,
		// or the program is refused. Only once it is proven is the(S; e) a set
		// the IR may read. Trusted, `x ∈ 0..5 = 10` compiled (ownbuf-2026-10-21).
		if _, _, isRange := IntRangeBig(ty); isRange && a.Name != "" {
			e = &Term{Kind: KApp, Kids: []*Term{Name(RequireName), numberedStr(ClaimDef, a.No), Str(a.Name), Str(ty), e}}
		} else if _, _, sum := Applied(ty); (sum || IsProd(ty)) && a.Name != "" && !strings.HasPrefix(ty, CallbackPrefix) && !PlantStructuredClaimUnowed {
			// A TUPLE'S OR A VARIANT'S SET: the claim is its components' (setclaim.go)
			return &Term{Kind: KApp, Kids: []*Term{Name(RequireName), numberedStr(ClaimDef, a.No), Str(a.Name), Str(ty), e}}
		} else if ty == "" && a.Name != "" {
			// A SET NAMING A CONSTANT, `0..size_buf`, is canonical only once
			// reduction has unfolded it: the reducer makes the mark then (ClaimName).
			// Its J spelling rides along: the reducer meets the set's ends as
			// bound terms, which print as indices.
			e = &Term{Kind: KApp, Kids: []*Term{Name(ClaimName), numberedStr(a.Name, a.No), d.term(a.Set), e, Str(showSetTerm(d.term(a.Set)))}}
		}
		t := &Term{Kind: KApp, Kids: []*Term{numberedName(AscribeName, a.No), set, e}}
		// A TABLE'S SET IS A FORMULA (ADR 0170), a binder's as a parameter's: its value is
		// bound, and the claim on the name is the one a call owes of an argument
		if a.Name != "" && claimsElements(ty) && !PlantBinderTableUnowed {
			claim := App(Name(SortClaimName), Str(ty), Name(a.Name), Str("1"))
			return App(Fn([]string{a.Name}, App(Name(RequireWhereName), numberedStr(BinderClaim+strings.TrimPrefix(a.Name, "#"), a.No), claim,
				&Term{Kind: KApp, Kids: []*Term{numberedName(AscribeName, a.No), set, Name(a.Name)}})), e)
		}
		return t
	case *Case:
		kids := []*Term{Name("case"), d.term(a.Scrut)}
		for _, arm := range a.Arms {
			pat, body := armApart(d.term(arm.Pat), d.term(arm.Body))
			kids = append(kids, pat, body)
		}
		return &Term{Kind: KApp, Kids: kids}
	case *TCase:
		kids := []*Term{Name("case"), d.term(a.Scrut)}
		for _, arm := range a.Arms {
			pat, body := armApart(d.term(arm.Pat), d.term(arm.Body))
			kids = append(kids, pat, body)
		}
		return &Term{Kind: KApp, Kids: kids}
	case *TIf:
		return &Term{Kind: KApp, Kids: []*Term{Name("if"), d.term(a.C), d.term(a.A), d.term(a.B)}}
	case *TRound:
		if PlantRoundedTailUnrounded {
			return d.term(a.Body)
		}
		return ScopeRounds(d.roundSet(a.Set), d.term(a.Body))
	case *Monad:
		return d.monad(a.Form, a.Items, d.term(a.Body))
	case *TMonad:
		return d.monad(a.Form, a.Items, d.term(a.Body))
	case *Again:
		return &Term{Kind: KApp, Kids: append([]*Term{Name("again")}, d.terms(a.Args)...)}
	}
	panic(fmt.Sprintf("desugar: a provisional tree reached D: %T", a))
}

// armBinderSuffix marks an arm's binder in the core's `case`, unwritable.
const armBinderSuffix = "#arm"

// armApart is an arm with its pattern's binders named apart from every name a program
// writes (Barendregt's convention, ADR 0036). A core `case` holds its arms as terms, a
// pattern's binder a name and no binding operator, so a λ built around it, an enclosing
// binding of the same name, would close over the pattern too: `b = 3; case e { 'some(b)
// -> … }` was refused as a pattern that is (some #0.0). Elimination gives the binder its
// own λ and name (expandCase).
func armApart(pat, body *Term) (*Term, *Term) {
	if PlantArmBinderShared {
		return pat, body
	}
	binds := map[string]string{}
	bind := func(t *Term) *Term {
		if t.Name == "_" {
			return t
		}
		binds[t.Name] = t.Name + armBinderSuffix
		return Name(binds[t.Name])
	}
	var guards []*Term
	var walk func(t *Term, root bool) *Term
	walk = func(t *Term, root bool) *Term {
		switch {
		case t.Kind == KName && !root:
			return bind(t)
		case t.Kind != KApp || len(t.Kids) < 2 || t.Kids[0].Kind != KName:
			return t
		}
		kids := append([]*Term(nil), t.Kids...)
		switch t.Kids[0].Name {
		case PatLitMark:
		case PatNameMark, PatInMark:
			kids[1] = bind(kids[1])
		case PatIfMark:
			kids[1] = walk(kids[1], root)
			guards = append(guards, t)
		case PatTagMark:
			for i := 2; i < len(kids); i++ {
				kids[i] = walk(kids[i], false)
			}
		default: // a tag applied to its payload's pattern, or a product
			for i := 1; i < len(kids); i++ {
				kids[i] = walk(kids[i], false)
			}
		}
		out := &Term{Kind: KApp, Kids: kids}
		if !PlantArmLineLost {
			out.Line = t.Line
		}
		if len(guards) > 0 && guards[len(guards)-1] == t {
			kids[2] = renameFree(kids[2], binds)
		}
		return out
	}
	p := walk(pat, true)
	return p, renameFree(body, binds)
}

// PlantArmLineLost leaves an arm's pattern no line, so what does not match it is refused at the definition's (TestARefusalNamesTheFunctionItsLineIsIn).
var PlantArmLineLost bool

// PlantArmBinderShared leaves an arm's binder the name the program wrote
// (TestAnArmsBinderIsItsOwn).
var PlantArmBinderShared bool

// let is a binder group around a body, folded from the right: a name binds by
// the redex ((fn (x) body) e), β's own, and a tuple of names by applying the
// value to a continuation, the product's eliminator (binding.md, data.md §3.2).
// `_` is respelled unwritable, as `seq`'s binder is (discards).
func (d *desugarer) let(binds []LetBind, body *Term) *Term {
	t := body
	for i := len(binds) - 1; i >= 0; i-- {
		b := binds[i]
		v := d.term(b.Value)
		switch p := b.Pat.(type) {
		case *PVar:
			t = &Term{Kind: KApp, Kids: []*Term{Fn(discards([]string{p.Name}), t), v}}
		case *PWild:
			t = &Term{Kind: KApp, Kids: []*Term{Fn(discards([]string{"_"}), t), v}}
		case *PTuple:
			t = &Term{Kind: KApp, Kids: []*Term{v, Fn(discards(p.Names), t)}}
		}
	}
	return t
}

// write is assignment by its equations (spec/local.md §2.1): a place with no
// index takes the value, `x := e` ↦ (set x e), the cell's write; an element is
// the place's store on its current version, `b[i] := e` ↦ (set b (set b i e)),
// McCarthy's; a record's component is the curried store, `b[i][j] := e` ↦
// (set b (set (b i) j e)).
//
// A COMPONENT OF A RECORD IS A LENS PUT IN THE STATE MONAD, e >>= λv. modify (put_l v):
// the value is evaluated, and the place read after it, `p.l := e` ↦ let v = e in
// p := p with { l : v }, so whatever e's own effects wrote in the rest of p stays, the
// frame rule's {p.l ↦ _} p.l := e {p.l ↦ v} (Reynolds 2002).
//
// SEVERAL PLACES ARE WRITTEN CONCURRENTLY: every index and every value is bound first, in
// the state before, then each place written in order, `x̄[ī] := ē` ↦
// let j̄ = ī, t̄ = ē in x₁[j₁] := t₁; …; xₖ[jₖ] := tₖ (Dijkstra 1975; Gries 1981).
func (d *desugarer) write(w *Write) *Term {
	var names []string
	var bound []*Term
	bind := func(prefix string, v *Term) *Term {
		n := prefix + itoaInt(len(names)+1)
		names, bound = append(names, n), append(bound, v)
		return Name(n)
	}
	several := len(w.Places) > 1
	at := make([][]*Term, len(w.Places))
	values := make([]*Term, len(w.Places))
	for k, p := range w.Places {
		for _, e := range p.At {
			i := d.term(e)
			if (several && !PlantIndexReadAfter || len(p.Path) > 0) && i.Kind != KInt {
				i = bind("#wi", i)
			}
			at[k] = append(at[k], i)
		}
	}
	for k, p := range w.Places {
		v := d.term(w.Values[k])
		if len(p.Path) > 0 && PlantPlaceReadFirst {
			v = withPath(d.element(p, at[k]), p.Path, v)
		}
		if several || len(p.Path) > 0 && !PlantPlaceReadFirst {
			v = bind("#w", v)
		}
		values[k] = v
	}
	one := func(k int) *Term {
		p, v := w.Places[k], values[k]
		if len(p.Path) > 0 && !PlantPlaceReadFirst {
			v = withPath(d.element(p, at[k]), p.Path, v)
		}
		if n := len(p.At); n > 0 {
			v = App(Name("set"), d.element(p, at[k][:n-1]), at[k][n-1], v)
		}
		return App(Name("set"), d.element(p, nil), v)
	}
	t := one(len(w.Places) - 1)
	for k := len(w.Places) - 2; k >= 0; k-- {
		t = App(Fn([]string{"#_"}, t), one(k))
	}
	if len(names) == 0 {
		return t
	}
	return App(Fn(names, t), bound...)
}

// element is place p at its first indices: of a table in a record, `p.l[i]`, the table is the place, a component of the record's (McCarthy and
// Painter's compound selectors; the lens of a composite is the lenses' composite).
func (d *desugarer) element(p Place, at []*Term) *Term {
	t := Name(p.Name)
	for _, l := range p.In {
		t = App(Name(GetName), Str(l), t)
	}
	for _, i := range at {
		t = App(t, i)
	}
	return t
}

// withPath is base with { path : v }, the base bound once.
func withPath(base *Term, path []string, v *Term) *Term {
	var up func(from *Term, path []string) *Term
	up = func(from *Term, path []string) *Term {
		inner := v
		if len(path) > 1 {
			inner = up(App(Name(GetName), Str(path[0]), from), path[1:])
		}
		return App(Name(WithName), Str(path[0]), from, inner)
	}
	return App(Fn([]string{"#wb"}, up(Name("#wb"), path)), base)
}

// PlantPlaceReadFirst reads the place before the value written in its component, as before:
// what the value's own effects wrote in the other components is lost, and of two components
// written at once the first (TestAComponentsWriteIsItsOwn). PlantIndexReadAfter reads an
// index where its place is written, after the places before it.
var PlantPlaceReadFirst, PlantIndexReadAfter bool

func itoaInt(n int) string { return fmt.Sprint(n) }

// seq is a binding whose name is discarded: (seq a b) = ((fn (#_) b) a).
func (d *desugarer) seq(pre []Expr, last *Term) *Term {
	t := last
	for i := len(pre) - 1; i >= 0; i-- {
		t = &Term{Kind: KApp, Kids: []*Term{Fn([]string{"#_"}, t), d.term(pre[i])}}
	}
	return t
}

func (d *desugarer) monad(form string, items []Expr, body *Term) *Term {
	kids := append([]*Term{Name(form)}, d.terms(items)...)
	if len(items) > 1 && !PlantTryBinderShared { // its pattern binds in what follows as an arm's does, whatever the value's name is
		kids[1], body = armApart(kids[1], body)
	}
	return &Term{Kind: KApp, Kids: append(kids, body)}
}

// PlantTryBinderShared leaves the pattern of a `try` under a binding of its name, as before (TestATrysBinderIsItsOwn).
var PlantTryBinderShared bool

// loop is ADR 0015's loop, or match.md's: the arms fold into a chain of `if`
// over the state, a match arm's patterns becoming its guard and renaming its
// body, and the loop name is dropped when nothing jumps back (loopOrLet).
func (d *desugarer) loop(a *Loop) *Term {
	guards := make([]*Term, len(a.Arms))
	bodies := make([]*Term, len(a.Arms))
	for i, arm := range a.Arms {
		switch {
		case arm.Else:
			bodies[i] = d.term(arm.Body)
		case !a.Match:
			guards[i] = d.condition(arm.Guard)
			bodies[i] = d.term(arm.Body)
		default:
			guard, binds := d.matchArm(arm, a.Vars)
			guards[i] = guard
			bodies[i] = renameFree(d.term(arm.Body), binds)
		}
	}
	body := chain(guards, bodies)
	if a.Invariant != nil && !hasAgain(body) && !PlantInvariantOfNoRoundUnasked {
		// one that never goes round is a binding, and I a claim of what it binds, at its head: over a loop's state it was asked of nobody
		return loopOrLet(a.Vars, &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), numberedStr(LoopInvariantDef, a.No), d.term(a.Invariant), body}}, d.terms(a.Inits))
	}
	t := loopOrLet(a.Vars, body, d.terms(a.Inits))
	if a.Invariant != nil {
		// HOARE'S RULE (j.md §2.8): `invariant I` is the mark of a claim over the
		// loop's state, I as a λ over its variables, decided by the refinement
		// layer: I(z⃗) at entry, kept by every `again`, assumed in the body. A
		// mark's value is its body's, and its condition is never run.
		t = &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), numberedStr(LoopInvariantDef, a.No), Fn(a.Vars, d.term(a.Invariant)), t}}
	}
	return t
}

// PlantInvariantOfNoRoundUnasked leaves the invariant of a loop that never goes round to the loop that it is not (TestALoopThatNeverGoesRoundKeepsItsWord).
var PlantInvariantOfNoRoundUnasked bool

// LoopInvariantDef labels a loop's invariant's mark, whose condition is the
// invariant as a λ over the loop's variables (j.md §2.8).
const LoopInvariantDef = "a loop's invariant"

// LoopInvariantProven labels the same mark once decided. A proven claim is a
// fact (ADR 0049), and Hoare's rule assumes I in the body, so the decided mark
// is not erased with the others (StripRequires): the refinement layer reads it,
// as it reads a claim's set, and lowering reads it as its body.
const LoopInvariantProven = "a loop's invariant, proven"

// matchArm is a match arm's guard, its patterns' tests conjoined with its
// `when`, and the renaming its name patterns make.
func (d *desugarer) matchArm(arm LoopArm, vars []string) (*Term, map[string]string) {
	guard, binds := matchGuard(arm.Pats, vars)
	if arm.When != nil {
		c := renameFree(d.term(arm.When), binds)
		if guard.Kind == KBool && guard.IsTrue() {
			// Patterns that test nothing: the `when` IS the guard.
			guard = c
		} else {
			guard = &Term{Kind: KApp, Kids: []*Term{Name("if"), guard, c, Bool(false)}}
		}
	}
	return guard, binds
}

// chain folds guarded arms, the last unguarded, into a right-nested chain of
// `if`: the first guard that holds selects its body (McCarthy 1960), and the
// last body is the chain's tail, so no test is emitted for it.
func chain(guards, bodies []*Term) *Term {
	body := bodies[len(bodies)-1]
	for i := len(bodies) - 2; i >= 0; i-- {
		body = mkIf(guards[i], bodies[i], body)
	}
	return body
}

// matchGuard turns one match arm's patterns into a guard and a renaming. A name
// pattern is a rename rather than a `let`: the pattern variable is another name
// for the state variable, and renaming needs no binder (match.md §2).
func matchGuard(pats []Pat, vars []string) (*Term, map[string]string) {
	var tests []*Term
	binds := map[string]string{}
	for i, p := range pats {
		v := Name(vars[i])
		switch p := p.(type) {
		case *PVar:
			binds[p.Name] = vars[i]
		case *PLit:
			switch {
			case p.T.Kind == KBool && p.T.IsTrue():
				tests = append(tests, v)
			case p.T.Kind == KBool:
				tests = append(tests, &Term{Kind: KApp, Kids: []*Term{Name("if"), v, Bool(false), Bool(true)}})
			default:
				tests = append(tests, &Term{Kind: KApp, Kids: []*Term{Name("="), v, p.T}})
			}
		}
	}
	if len(tests) == 0 {
		return Bool(true), binds
	}
	guard := tests[len(tests)-1]
	for i := len(tests) - 2; i >= 0; i-- {
		// Conjunction, spelled the way `and` desugars: (if a b false).
		guard = &Term{Kind: KApp, Kids: []*Term{Name("if"), tests[i], guard, Bool(false)}}
	}
	return guard, binds
}

// showSetTerm spells a claim's set as J writes it: a range lo..hi, or the
// term's J otherwise.
func showSetTerm(t *Term) string {
	if t != nil && t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "int" {
		end := func(k *Term) *Term {
			if k.Kind == KName && (k.Name == "inf" || k.Name == "-inf" || k.Name == "+inf") {
				return nil
			}
			return k
		}
		return showEnds(end(t.Kids[1]), end(t.Kids[2]))
	}
	return ShowTerm(t)
}

// localMap is the scope t of a map of capacity c. IT IS IN {m : len(m) <= c} (maps.md §6, hamza's B′), so the capacity is bound once, where the program wrote it, and the place's scope carries it: each insert is marked with the
// binder's claim. `#cap-m` is apart along the scope chain, since a `var` may not be shadowed inside its own scope (noShadow).
func localMap(m string, c, t *Term) *Term {
	cv := CapacityPrefix + m
	t = &Term{Kind: KApp, Kids: []*Term{Name(MapPlaceName), Name(m), Fn([]string{m}, t), Name(cv)}}
	t = &Term{Kind: KApp, Kids: []*Term{Name("build-map"), Name(cv), Fn([]string{m}, t)}}
	return App(Fn([]string{cv}, t), c)
}

// tailExpr carries a tail where Local's body is read, for D alone: D's term of a tail and of an expression are one function.
type tailExpr struct{ Tail }

func (tailExpr) exprSort() {}

// PlantLocalAroundJump refuses a `var` around a jump, as before ADR 0205 item 4 was built.
var PlantLocalAroundJump bool

// isIntSet is whether a set is (int lo hi).
func isIntSet(a *Apply) bool {
	v, ok := a.Fn.(*Var)
	return ok && v.Name == "int" && len(a.Args) == 2
}
