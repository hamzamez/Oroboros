package core

import (
	"fmt"
	"sort"
	"strings"
)

// `case` is the sum's eliminator, and it expands HERE rather than in the reader
// because the reader sees one file and a sum may be declared in another.
//
//	(case r
//	  (ok v)  body1
//	  (err e) body2)
//
// becomes
//
//	(r (fn (#t #p)
//	     (if (= #t ok#tag) body1[v := #p]
//	                       body2[e := #p])))
//
// `r` is the tag/payload PRODUCT that a constructor builds — `(values 0 x)`,
// which is `(fn (#k) (#k 0 x))` — so applying it to a two-parameter function is
// just the product's own elimination, already built on all four targets
// (values.md). Nothing new reaches the reducer: no term kind, no rule.
//
// Two consequences worth stating.
//
// The STATIC case is free and always was (sums-research.md §0): `(case (ok 3) …)`
// beta-reduces to `body1[v := 3]` with no tag anywhere in the residual, which is
// the Church-encoded sum working exactly as the research said it did.
//
// The LAST clause carries no test. That is not an optimisation, it is what
// exhaustiveness buys: the clauses cover the declared variants, so once the
// others are excluded the last one is the only thing left. `checkCase` is what
// earns it, and an `else` clause is how a deliberately partial match says so.
func expandCase(t *Term, look ctorLookup) (*Term, error) {
	if t == nil {
		return t, nil
	}
	if t.Kind == KApp && len(t.Kids) > 0 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "case" {
		return caseForm(t, look)
	}
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName &&
		(t.Kids[0].Name == "try" || t.Kids[0].Name == "expect") {
		c, err := monadForm(t, look)
		if err != nil {
			return nil, err
		}
		return caseForm(c, look)
	}
	if len(t.Kids) == 0 {
		return t, nil
	}
	out := *t
	out.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		x, err := expandCase(k, look)
		if err != nil {
			return nil, err
		}
		out.Kids[i] = x
	}
	return &out, nil
}

// A VARIANT TYPE IS ITS DECLARATION, NOT ITS SPELLING (spec/data.md §5.5.1).
//
// Resolution is a renaming ρ from what a module can write to the declarations
// it means, and the one law it must obey is INJECTIVITY on declarations that
// differ: two `result`s in modules a and b are two types because ρ sends them to
// `a.result` and `b.result`. The old table was keyed by the spelling, which is ρ
// composed with forgetting the module — not injective — so the later declaration
// overwrote the earlier.
//
// A `case` pattern is a constructor, and a constructor is a NAME, so it resolves
// by exactly the rule every other name in the module does (`Module.resolve`):
// unqualified in the module's own declarations, `alias.c` through a `use`. A
// global table had made patterns the one kind of name that ignored scope, with
// three measured consequences — a root module's variant captured by a module
// that never imported it, an imported one written unqualified accepted with its
// tag left free, and the qualified spelling refused.
type sumRef struct {
	key string // the declaration's qualified name; the language's `option` is "option"
	sum *Sum
	// slots are the instance's slot types, the DECLARATION's slots under the
	// substitution: two slots stay two when an instance makes their types
	// equal, because the constructors' terms are built from the declaration.
	slots []string
}

// ctorRef is a constructor after resolution: the variant type it belongs to,
// its local name in that declaration, and the spelling of its tag in the
// module that wrote the pattern — which `Module.resolve` then qualifies exactly
// as it qualifies the constructor itself.
type ctorRef struct {
	ref   sumRef
	local string
	tag   string
}

type ctorLookup func(spelling string) (ctorRef, error)

// sumKey is ρ on a declaration: its module path and its name. The language's
// `option` is the declaration with no path (langSums).
func sumKey(path string, s *Sum) string { return qualify(path, s.Name) }

func caseForm(t *Term, look ctorLookup) (*Term, error) {
	if len(t.Kids) > 1 && receives(t.Kids[1]) {
		return receiveForm(t, look)
	}
	return caseOf(t, look)
}

func caseOf(t *Term, look ctorLookup) (*Term, error) {
	if len(t.Kids) < 4 {
		return nil, fmt.Errorf("a `case` has at least one arm, `PATTERN -> VALUE`: with none it has no value")
	}
	scrut, err := expandCase(t.Kids[1], look)
	if err != nil {
		return nil, err
	}
	rest := t.Kids[2:]
	if len(rest)%2 != 0 {
		return nil, fmt.Errorf("case: every clause is a pattern and a body, so the "+
			"clause list has an even length; got %d terms", len(rest))
	}
	// A PATTERN PAST A TAG AND ITS BINDER is a subset of the scrutinee's set
	// (ADR 0162, pattern.go).
	if isPatternCase(rest) {
		return patternCase(scrut, rest, look)
	}

	type clause struct {
		variant string // the pattern's spelling; "" for else
		bind    string // "" when the variant carries nothing, or it is else
		tag     string // the tag's spelling in this module
		body    *Term
	}
	var cls []clause
	var on *sumRef
	seen := map[string]bool{}
	for i := 0; i < len(rest); i += 2 {
		pat, raw := rest[i], rest[i+1]
		body, err := expandCase(raw, look)
		if err != nil {
			return nil, err
		}
		var c clause
		switch {
		case pat.Kind == KName && pat.Name == "else":
			if i+2 != len(rest) {
				return nil, fmt.Errorf("case: `else` must be the last clause; the ones " +
					"after it could never be reached")
			}
			c = clause{body: body}
		case pat.Kind == KName:
			c = clause{variant: pat.Name, body: body}
		case pat.Kind == KApp && len(pat.Kids) == 2 &&
			pat.Kids[0].Kind == KName && pat.Kids[1].Kind == KName:
			c = clause{variant: pat.Kids[0].Name, bind: pat.Kids[1].Name, body: body}
		default:
			return nil, fmt.Errorf("case: a clause pattern is a constructor, a constructor "+
				"and one binding — `(ok v)` — or `else`; got %s", pat)
		}
		if c.variant != "" {
			ctor, err := look(c.variant)
			if err != nil {
				return nil, err
			}
			// By IDENTITY of the declaration, which is its key — not by pointer,
			// since every module holds its own copy of `option`, and not by
			// spelling, which is the non-injective map this replaced.
			if on != nil && ctor.ref.key != on.key {
				return nil, fmt.Errorf("case: %s is a constructor of %s, but this case is "+
					"on %s — one case eliminates one variant type", c.variant, ctor.ref.key, on.key)
			}
			on = &ctor.ref
			if seen[ctor.local] {
				return nil, fmt.Errorf("case: %s is matched twice", c.variant)
			}
			seen[ctor.local] = true
			if c.bind != "" && ctor.ref.sum.payloadOf(ctor.local) == "" {
				return nil, fmt.Errorf("case: %s carries no payload, so `(%s %s)` has "+
					"nothing to bind — write `%s`", c.variant, c.variant, c.bind, c.variant)
			}
			c.tag = ctor.tag
		}
		cls = append(cls, c)
	}
	if on == nil {
		return nil, fmt.Errorf("case: no clause names a constructor, so there is nothing to " +
			"eliminate — use `if` or `match`")
	}
	whole := cls[len(cls)-1].variant == ""
	if !whole && len(seen) < len(on.sum.Variants) {
		return patternCase(scrut, rest, look) // whether the value is of those left out is a claim (decideArms)
	}
	if err := checkCase(on.sum, seen, whole); err != nil {
		return nil, err
	}

	// Innermost first: the LAST clause is unconditional, which is what
	// exhaustiveness earns — see the comment on expandCase. Each clause binds
	// the slot ITS constructor writes, and no other: Theorem R's decoder, which
	// is what makes an unselected slot's `#any` unobservable.
	slotOf := func(c clause) int {
		if c.variant == "" {
			return -1
		}
		ctor, _ := look(c.variant)
		return on.sum.SlotOf(ctor.local)
	}
	// THE BINDERS ARE FRESH FOR THE CLAUSES (Barendregt's convention, ADR 0036).
	// A clause's pattern variable is renamed to its slot's binder, and a clause
	// body may hold another `case`, already expanded, whose own binders carry
	// the same compiler spellings. Renamed to `#p` under an inner `#p`, the outer
	// payload is a term no source can write, and every pass that opens a λ and
	// closes it again by its hints (`Fn(t.Params, f(t.Body()))`) then captures
	// it: `'just(x) -> case … { 'just(y) -> 10 * x + y }` computed 10 * y + y
	// (the book's finding 53). So the spellings are the first generation k none
	// of the bodies mentions, and a case with no case inside keeps `#t`, `#p`.
	k := freshGeneration(cls, len(on.sum.Slots()), func(c clause) *Term { return c.body })
	if PlantCaseBinderCaptures {
		k = 0
	}
	tag := tagName(k)
	last := cls[len(cls)-1]
	body := renameFree(last.body, bindOf(last.bind, slotOf(last), k))
	if len(on.sum.Variants) == 1 && last.variant != "" {
		body = ofItsSet(App(Name("="), Name(tag), Name(last.tag)), body)
	}
	for i := len(cls) - 2; i >= 0; i-- {
		c := cls[i]
		test := &Term{Kind: KApp, Kids: []*Term{
			Name("="), Name(tag), Name(c.tag)}}
		body = &Term{Kind: KApp, Kids: []*Term{
			Name("if"), test, renameFree(c.body, bindOf(c.bind, slotOf(c), k)), body}}
	}
	params := []string{tag}
	for j := range on.sum.Slots() {
		params = append(params, slotName(j, k))
	}
	return &Term{Kind: KApp, Line: t.Line, Kids: []*Term{scrut, Fn(params, body)}}, nil
}

// ofItsSet is the last arm of a case, which has no test, of a set of one case: no arm asks whose value it is, and 'a(3) was taken apart as a 'b. Its tag is asked, which holds as the program is staged
// and leaves nothing behind; the other way is into ∅, and owes nothing (ADR 0331).
func ofItsSet(test, body *Term) *Term {
	if PlantOneCaseUnasked {
		return body
	}
	return App(Name("if"), test, body, App(Name("abandon"), Str("a value of another set")))
}

// PlantOneCaseUnasked asks nothing of what a case of one arm takes apart (TestASetMayHaveOneCase).
var PlantOneCaseUnasked bool

// PlantCaseBinderCaptures gives every case the generation-0 spellings, the
// capture of finding 53: TestTwoPayloadsInScopeAreTwoNames must catch it.
var PlantCaseBinderCaptures bool

// tagName and slotName are a case's binders in generation k: `#t` and
// SlotName(j) in generation 0, so a case with no case inside is unchanged.
func tagName(k int) string {
	if k == 0 {
		return "#t"
	}
	return fmt.Sprintf("#t-%d", k)
}

func slotName(j, k int) string {
	if k == 0 {
		return SlotName(j)
	}
	return fmt.Sprintf("%s-%d", SlotName(j), k)
}

// freshGeneration is the least k whose binders (the tag's and n slots') occur
// in none of the bodies, as a free name or as a binder's hint: fresh for
// every term they will be closed over and apart from every binder inside.
func freshGeneration[C any](cls []C, n int, body func(C) *Term) int {
	seen := map[string]bool{}
	for _, c := range cls {
		namesIn(body(c), seen)
	}
	for k := 0; ; k++ {
		clash := seen[tagName(k)]
		for j := 0; j < n && !clash; j++ {
			clash = seen[slotName(j, k)]
		}
		if !clash {
			return k
		}
	}
}

// namesIn adds every name t mentions to seen: its free names and every
// binder's hint.
func namesIn(t *Term, seen map[string]bool) {
	if t == nil {
		return
	}
	if t.Kind == KName {
		seen[t.Name] = true
	}
	for _, p := range t.Params {
		seen[p] = true
	}
	for _, k := range t.Kids {
		namesIn(k, seen)
	}
}

func bindOf(name string, slot, k int) map[string]string {
	if name == "" || slot < 0 {
		return nil
	}
	return map[string]string{name: slotName(slot, k)}
}

// instantiate is σ = [A⃗/T⃗] applied to a declaration: every payload that names a
// parameter becomes the argument in its position. Substitution on a flat
// payload is the whole homomorphism, because a payload is a type name and a
// parameter can only occur as the whole of one.
func (s *Sum) instantiate(args []string) *Sum {
	sigma := map[string]string{}
	for i, p := range s.Params {
		sigma[p] = args[i]
	}
	out := &Sum{Name: s.Name}
	for _, v := range s.Variants {
		if a, ok := sigma[v.Payload]; ok {
			v.Payload = a
		}
		out.Variants = append(out.Variants, v)
	}
	return out
}

func (s *Sum) has(variant string) bool {
	for _, v := range s.Variants {
		if v.Name == variant {
			return true
		}
	}
	return false
}

// SlotTypes are the declaration's slots under σ = [args/Params], the types a
// value of the instance carries after its tag (data.md §5.5.5). A slot no
// constructor writes, an enum's, and a slot of the unit, are represented by
// the integer 0, so their type at a boundary is `int` (data.md §3.6: 1 is
// represented by {0} ⊂ int).
func (s *Sum) SlotTypes(args []string) []string {
	sigma := map[string]string{}
	for i, p := range s.Params {
		if i < len(args) {
			sigma[p] = args[i]
		}
	}
	var out []string
	for _, ty := range s.Slots() {
		if a, ok := sigma[ty]; ok {
			ty = a
		}
		if ty == "" || ty == UnitType {
			ty = "int"
		}
		out = append(out, ty)
	}
	return out
}

// Payloads are the constructors' payload sets under σ = [args/Params], by constructor.
func (s *Sum) Payloads(args []string) map[string]string {
	out := map[string]string{}
	for i, p := range s.Params {
		if i >= len(args) {
			break
		}
		for _, v := range s.Variants {
			if v.Payload == p {
				out[v.Name] = args[i]
			}
		}
	}
	return out
}

func (s *Sum) payloadOf(variant string) string {
	for _, v := range s.Variants {
		if v.Name == variant {
			return v.Payload
		}
	}
	return ""
}

// checkCase is exhaustiveness, and it is the reason the last clause needs no
// test. A sum is CLOSED and FINITE by construction, so "did the clauses cover
// it" is decidable by counting — which is the cheap half of what
// sums-research.md §5.2 says pattern-matching costs, and the expensive half
// (nested patterns, ML's usefulness algorithm) is not owed because our patterns
// are flat.
func checkCase(sum *Sum, seen map[string]bool, hasElse bool) error {
	if hasElse {
		if len(seen) == len(sum.Variants) {
			return fmt.Errorf("case on %s: every variant is matched, so `else` is dead "+
				"code — remove it", sum.Name)
		}
		return nil
	}
	var missing []string
	for _, v := range sum.Variants {
		if !seen[v.Name] {
			missing = append(missing, v.Name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("case on %s is not exhaustive: %s %s unmatched. Add %s a clause, "+
			"or an `else`", sum.Name, strings.Join(missing, ", "),
			plural(len(missing), "is", "are"), plural(len(missing), "it", "them"))
	}
	return nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// `try` AND `expect` ELIMINATE A MODEL OF THE EXCEPTION MONAD (spec/errors.md
// §5, §8, ADR 0040).
//
//	(try (s x) e body)         ⟶  (case e (s x) body  (c₁ y) (c₁ y)          … )
//	(expect (s x) e why body)  ⟶  (case e (s x) body  (c₁ y) (abandon why)   … )
//
// A variant marked (success s) is a model of A + R, the exception monad with
// E = R. `try` is its bind: it continues on s and returns every other
// constructor unchanged. `expect` is total: it continues on s, and on any other
// constructor it is crash : R → 0, the language's `abandon`, which ends the
// process with the reason. The pattern names s because the language types a sum
// by the constructors a program writes, as `case` does: it resolves the variant
// here, where the program is loaded, and s is checked to be the variant's
// marked success. Then the term is an ordinary exhaustive `case`, which
// reduction fuses with the constructor it meets, so neither costs anything
// inside a program (errors-2026-10-04 §3).
//
// The monad laws hold in every model, because they depend only on that shape:
// (try (s x) (s v) M) = M[v/x]; (try (s x) e (s x)) = e; and nested binds
// reassociate.
func monadForm(t *Term, look ctorLookup) (*Term, error) {
	form := t.Kids[0].Name
	want, shape := 4, "(try (ok x) e body)"
	if form == "expect" {
		want, shape = 5, "(expect (ok x) e \"why\" body)"
	}
	if len(t.Kids) != want {
		return nil, fmt.Errorf("%s takes a success pattern, a value%s and a body, %s; got %s",
			form, map[bool]string{true: ", a reason", false: ""}[form == "expect"], shape, t)
	}
	pat := t.Kids[1]
	var spelling string
	switch {
	case pat.Kind == KApp && len(pat.Kids) == 2 && pat.Kids[0].Kind == KName && pat.Kids[1].Kind == KName:
		spelling = pat.Kids[0].Name
	case pat.Kind == KName:
		spelling = pat.Name
	default:
		return nil, fmt.Errorf("%s: the pattern is the success constructor, (ok x), or a bare "+
			"constructor that carries nothing; got %s", form, pat)
	}
	ref, err := look(spelling)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", form, err)
	}
	s := ref.ref.sum
	if s.Success == "" {
		return nil, fmt.Errorf("%s: %s does not say which of its values is the success, the one %s goes on with: its set marks "+
			"it, set %s = 'c(T) ∪ … success 'c (spec/errors.md §2)", form, SetJName(s.Name), form, SetJName(s.Name))
	}
	if ref.local != s.Success {
		return nil, fmt.Errorf("%s: '%s is not the success of %s, which is '%s: "+
			"%s continues on success alone", form, ref.local, s.Name, s.Success, form)
	}
	prefix := strings.TrimSuffix(TagWord(spelling), ref.local)
	value, body := t.Kids[2], t.Kids[3]
	var why *Term
	if form == "expect" {
		why, body = t.Kids[3], t.Kids[4]
	}
	kids := []*Term{Name("case"), value, pat, body}
	for _, v := range s.Variants {
		if v.Name == s.Success {
			continue
		}
		c := Name(TagSym(prefix + v.Name))
		var lhs, rhs *Term
		if v.Payload == "" {
			lhs, rhs = c, c
		} else {
			y := Name("#e")
			lhs = &Term{Kind: KApp, Kids: []*Term{c, y}}
			rhs = &Term{Kind: KApp, Kids: []*Term{Name(TagSym(prefix + v.Name)), y}}
		}
		if form == "expect" {
			rhs = &Term{Kind: KApp, Kids: []*Term{Name("abandon"), why}}
		}
		kids = append(kids, lhs, rhs)
	}
	return &Term{Kind: KApp, Kids: kids}, nil
}
