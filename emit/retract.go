package emit

// A FALLIBLE HOST CALL IS THE HOST'S PRODUCT COMPOSED WITH A RETRACTION
// (spec/errors.md §4, ADR 0040).
//
// A host does not give the coproduct. Go's `error` is 1 + E, its absent point
// `nil` inside its own values, a niche the target declares once:
//
//	(repr error (niche (host expr "%s == nil")))
//
// A declaration whose result is a marked variant, an option, or a tuple with
// one of them as a factor, means the host's product composed with a retraction
// r. For each declared result R, H(R) is the list of host values behind it and
// r rebuilds R from them, factor by factor:
//
//	H(T)                  = [T]               r = the value
//	H((tuple))            = []                r = (tuple)
//	H((option E))         = [E]               r(e) = none if niche(e), else (some e)
//	H((V T E))            = H(T) ++ [E]       r(t̄, e) = s (r t̄) if niche(e), else c e
//	H((tuple R₁ … Rₙ))    = H(R₁) ++ … ++ H(Rₙ)    r = (tuple r₁ … rₙ)
//
// where V is a variant marked (success s) with exactly one other constructor
// c, whose payload is E. H is a functor on result shapes and r is natural in
// each factor, so the construction composes: `ReadFile` is a sum, `Read` a
// tuple with an option factor, and both use the one niche.
//
// The loader realizes it by δ, nothing new: the declaration becomes the raw
// host call, #raw:MODULE:NAME, declaring H(R), and a definition NAME in the target's
// library (D_T) that applies r. Where the sum is eliminated in the same
// program, reduction removes it and the host's own `if err != nil` remains.
// A `#` cannot be written in a program, so the raw call, the host's product,
// is out of a program's reach: the product leak (errors-2026-10-04) is gone.

import (
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// needsRetraction reports whether a declared result is a variant, an option, or
// a tuple with one of them as a factor.
func needsRetraction(t *core.Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == core.KApp && len(t.Kids) >= 2 && t.Kids[0].Kind == core.KName &&
		!typeFormer(t.Kids[0].Name) {
		return true
	}
	if comps, ok := tupleComponents(t); ok {
		for _, c := range comps {
			if needsRetraction(c) {
				return true
			}
		}
	}
	return false
}

func typeFormer(n string) bool {
	switch n {
	case "tuple", "array", "buffer", "map", "int", core.FloatSetName:
		return true
	case core.F64GridName: // `set { a ∈ F64 : 0 <= a && a <= 1 }`, which a named set was and one written in a result was not (raylib's wall 64)
		return !PlantResultsSetUnread
	}
	return false
}

// PlantResultsSetUnread takes a set of decimals written in a result for a variant's name, as before (TestAHostsAnswerIsInItsSetOfDecimals).
var PlantResultsSetUnread bool

// tupleComponents reads `(tuple A B …)` as the reader leaves it, the Church
// term `(fn (#k) (#k A B …))`, and the unit `(fn (#k) (#k))`.
func tupleComponents(t *core.Term) ([]*core.Term, bool) {
	if t.Kind != core.KFn || len(t.Params) != 1 || !strings.HasPrefix(t.Params[0], "#k") {
		return nil, false
	}
	b := t.Body()
	if b.Kind != core.KApp || len(b.Kids) == 0 || b.Kids[0].Kind != core.KName || b.Kids[0].Name != t.Params[0] {
		return nil, false
	}
	return b.Kids[1:], true
}

// shape is a declared result as the retraction reads it.
type shape struct {
	ty      string   // a leaf: one host value of this type
	unit    bool     // (tuple): no host value
	elems   []*shape // a tuple
	option  string   // (option E): E's type
	payload *shape   // a variant: its success payload's shape
	succ    string   // a variant: the success constructor, as the definition spells it
	fail    string   // a variant: the other constructor
	err     string   // a variant: E's type
	flag    bool     // (option E) given as (v, ok): (comma-ok)
	niche   string   // the declaration's own niche test, where it has one (ADR 0146)
}

// declNiche gives every option and variant of the shape the declaration's
// niche test n, in place of its type's.
func (s *shape) declNiche(n string) {
	s.niche = n
	for _, e := range s.elems {
		e.declNiche(n)
	}
	if s.payload != nil {
		s.payload.declNiche(n)
	}
}

// commaOk marks the options the host gives as (v, ok): the answer, or each of its components that is one.
func (s *shape) commaOk() {
	s.flag = s.option != ""
	for _, e := range s.elems {
		e.commaOk()
	}
}

// retractions replaces every declaration with a Retract result (retract.go's
// header) by its raw host call and a definition in its module's library.
func (tg *Target) retractions() error {
	var names []string
	for n, p := range tg.Prims.All() {
		if p.Retract != nil || len(p.OptArgs) > 0 || tg.optionCallback(p) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, q := range names {
		if err := tg.retract(q); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	// ONCE, when each is done: at each, every name of the target was walked and sorted for each fallible one, a third of the load of Go's
	// library (stdmerge-2026-12-22)
	gone := map[string]bool{}
	for _, q := range names {
		gone[q] = true
	}
	tg.Names = slices.DeleteFunc(tg.Names, func(n string) bool { return gone[n] })
	sort.Strings(tg.Names)
	return nil
}

func (tg *Target) retract(q string) error {
	p := tg.Prims.At(q)
	mod, local := q, q
	if i := strings.LastIndex(q, "."); i >= 0 {
		mod, local = q[:i], q[i+1:]
	}
	// The result's variant resolves where the declaration was written; an
	// included copy lives in another module, which then needs that module's
	// `use` for the definition core will resolve.
	home := p.RetractIn
	if home == "" {
		home = mod
	}
	var sh *shape
	if p.Retract != nil {
		var err error
		if sh, err = tg.shapeOf(p.Retract, home); err != nil {
			return err
		}
	} else {
		// NO FALLIBLE RESULT, ONLY AN OPTIONAL ARGUMENT: r is the identity on
		// the host's values, a leaf each
		switch {
		case p.Result != "":
			sh = &shape{ty: p.Result}
		case len(p.Results) > 0:
			sh = &shape{elems: []*shape{}}
			for _, x := range p.Results {
				sh.elems = append(sh.elems, &shape{ty: x})
			}
		default:
			return fmt.Errorf("an optional argument on a declaration with no result is not built")
		}
	}
	if p.CommaOk {
		// (comma-ok): the host gives the option as (v, ok) (spec/typevalues.md §7), each of a product's its own (channels-2026-12-24)
		sh.commaOk()
	}
	if home != mod {
		for _, f := range tg.Defs[home] {
			if f.Kind == "use" && !hasUse(tg.Defs[mod], f) {
				if tg.Defs == nil {
					tg.Defs = map[string][]core.Form{}
				}
				tg.Defs[mod] = append(tg.Defs[mod], f)
			}
		}
	}
	// The types derived from the result as written resolve where it was written, as its variant does and as every declaration's do (names.go); the
	// declaration's own were resolved before this pass, and before a companion was given it.
	in := bindStatic(p.Static, func(n string) string { return tg.setNamed(home, n) })
	sh.resolve(func(ty string) string { return mapTypeNames(ty, in) })
	host := sh.host()
	if len(host) == 0 {
		return fmt.Errorf("the declared result carries no host value")
	}
	// AN `ensures` OVER COMPONENTS NAMES THEM BY POSITION, and the raw call keeps
	// it, so the declared tuple's components must be its host values one for one:
	// a factor that is no host value, or several, shifts every position after it.
	if len(p.InPlace) > 0 && !sh.onePerComponent() {
		return fmt.Errorf("it writes a buffer in place, and its result's host values are not one per " +
			"component, so the in-place position would name another value (ADR 0070)")
	}
	if p.Ensures != nil && mentionsComponent(p.Ensures) && !sh.onePerComponent() {
		return fmt.Errorf("its `ensure` names components of a result whose host values are not " +
			"one per component, so a position would name another value")
	}
	// THE RAW CALL, the host's own product, under a name no program can write.
	raw := p
	raw.Name, raw.Retract = RawName(q), nil
	raw.Result, raw.Results = "", nil
	if len(host) == 1 {
		raw.Result = host[0]
	} else {
		raw.Results = host
	}
	tg.DeletePrim(q)
	tg.SetPrim(raw.Name, raw)
	tg.Names = append(tg.Names, raw.Name) // q's own name leaves with the others', after the last (retractions)
	// THE DECLARATION'S NICHE (ADR 0146 item 4): Win32's failure is each
	// function's sentinel, n_f, so the retraction r_f tests the host value
	// against it, NULL or all ones, by the LLVM layer's own test of that
	// point, typed at the result's kind.
	if p.Niche != "" {
		test := "llvm.is-null"
		if (p.Niche == "-1") != PlantNicheSwapped {
			test = "llvm.is-all-ones"
		}
		t, ok := tg.Prims.Get(test)
		if !ok {
			return fmt.Errorf("its niche is %s, which this target cannot test: no %s", p.Niche, test)
		}
		for _, e := range sh.niches() {
			n := "#niche:" + strings.ReplaceAll(q, ".", ":") + ":" + strings.ReplaceAll(e, ".", ":")
			form := t.Form
			if rep := tg.KindRep(e); rep != "" && rep != "ptr" { // the number itself, of its own width
				form = "icmp eq %1, " + map[bool]string{true: "0", false: "-1"}[test == "llvm.is-null"]
			}
			tg.SetPrim(n, Prim{Name: n, Args: []string{e}, Names: []string{"h"}, Result: "bool", Kind: "expr", Form: form, Pure: true})
			tg.Names = append(tg.Names, n)
			sh.declNiche(n)
		}
	}
	// The niche tests it needs, one primitive per type.
	for _, e := range sh.niches() {
		if p.Niche != "" {
			break
		}
		if err := tg.nicheTest(e, "its failure"); err != nil {
			return err
		}
	}
	// WHAT IT PROMISES OF A RESULT THAT MAY FAIL is of the value, and the raw call answers the host's: r of it, `if e == nil { 'ok(()) } else { 'err(e) }`, stands there.
	if p.Ensures != nil && !PlantPromiseOfTheRawError {
		sub := map[string]*core.Term{}
		for j, e := range sh.elems {
			if e.payload != nil || e.option != "" {
				at := 0
				sub[core.ResultComponent(j)] = e.build([]string{core.ResultComponent(j)}, &at)
			}
		}
		if len(sub) > 0 {
			raw.Ensures = core.Rename2(p.Ensures, sub)
			tg.SetPrim(raw.Name, raw)
		}
	}
	// THE DEFINITION: NAME applies r to the raw call's values.
	params := make([]string, len(p.Args))
	for i := range params {
		params[i] = fmt.Sprintf("#a%d", i+1)
	}
	args := make([]*core.Term, len(params))
	for i, a := range params {
		args[i] = core.Name(a)
	}
	// THE SECTION AT AN OPTIONAL ARGUMENT (ADR 0146 item 5): s(some(h)) = h,
	// s(none) = NULL of the kind, so r ∘ s = id where NULL is the niche. NULL
	// is the LLVM layer's own null, typed at K.
	for _, i := range p.OptArgs {
		k := raw.Args[i]
		none, err := tg.absent(k)
		if err != nil {
			return err
		}
		h := fmt.Sprintf("#o%d", i+1)
		// a handle or a pointer passed where an option is wanted is the
		// checker's to refuse, in its words (caseOnNoVariant)
		args[i] = core.App(core.Name("case"), args[i],
			core.App(core.Name(core.SomeName()), core.Name(h)), core.Name(h),
			core.Name(core.NoneName()), none)
	}
	// A CALLBACK WHOSE CLAIM HAS OPTIONS is composed with their encodings
	// (ADR 0190 item 2, absent.go), and the raw call takes the host's function.
	for i := range p.Args {
		q, isCall := strings.CutPrefix(p.Args[i], CallbackPrefix)
		if !isCall || !tg.claimOptions(q) {
			continue
		}
		lam, rq, err := tg.encodeCallback(q, args[i], false)
		if err != nil {
			return err
		}
		args[i] = lam
		raw.Args = append([]string(nil), raw.Args...)
		raw.Args[i] = CallbackPrefix + rq
		tg.SetPrim(raw.Name, raw)
	}
	// UNDER STATIC PARAMETERS the definition is a static λ that binds them and
	// passes them to the raw call, which they instantiate (spec/typevalues.md §6):
	// (def AsType (E) (fn (#a1) (((#raw … E) #a1) …))).
	var head *core.Term = core.Name(raw.Name)
	if len(p.Static) > 0 {
		head = core.App(head)
		for _, sp := range p.Static {
			head.Kids = append(head.Kids, core.Name(sp.Name))
		}
	}
	call := &core.Term{Kind: core.KApp, Kids: append([]*core.Term{head}, args...)}
	hs := make([]string, len(host))
	for i := range hs {
		hs[i] = fmt.Sprintf("#h%d", i+1)
	}
	next := 0
	body := sh.build(hs, &next)
	var def *core.Term
	if len(hs) == 1 {
		def = core.App(core.Fn(hs, body), call)
	} else {
		def = core.App(call, core.Fn(hs, body))
	}
	if tg.Defs == nil {
		tg.Defs = map[string][]core.Form{}
	}
	value := core.Fn(params, def)
	if len(p.Static) > 0 {
		value = core.Fn(staticNamesOf(p.Static), value)
	}
	tg.Defs[mod] = append(tg.Defs[mod], core.Form{Kind: "def", Name: local, Term: value, Made: true})
	if len(p.Static) == 0 {
		if tg.retracted == nil {
			tg.retracted = map[string]retracted{}
		}
		tg.retracted[raw.Name] = retracted{mod: mod, local: local, shape: sh, decl: p}
	}
	return nil
}

// PlantPromiseOfTheRawError leaves a promise of a result that may fail over the host's error, which says nothing (TestAClaimOnAResultThatMayFail).
var PlantPromiseOfTheRawError bool

// retracted is what the definition of a raw call was made from.
type retracted struct {
	mod, local string
	shape      *shape
	decl       Prim
}

// lendRetracted is NAME#lend over the raw call's lending variant v (lend.go):
// the same r after it, and at the callback the same f̂, with the lent buffer
// threaded beside both, since f ↦ s ∘ f ∘ r is a functor and B ⊗ − commutes
// with it: (B ⊗ P) → (B ⊗ R) is encoded by 1_B ⊗ r and 1_B ⊗ s.
func (tg *Target) lendRetracted(v Prim, at int) error {
	rt, ok := tg.retracted[v.LendOf]
	if !ok || len(rt.decl.OptArgs) > 0 {
		return nil
	}
	n := len(rt.decl.Args)
	k := v.Lends()
	params := make([]string, n+k)
	args := make([]*core.Term, n+k)
	for i := range params {
		params[i] = fmt.Sprintf("#a%d", i+1)
		args[i] = core.Name(params[i])
	}
	if q, isCall := strings.CutPrefix(rt.decl.Args[at], CallbackPrefix); isCall && tg.claimOptions(q) {
		lam, _, err := tg.encodeCallback(q, args[at], true)
		if err != nil {
			return err
		}
		args[at] = lam
	}
	host := rt.shape.host()
	hs := make([]string, len(host))
	for i := range hs {
		hs[i] = fmt.Sprintf("#h%d", i+1)
	}
	next := 0
	var bs []string
	var bt []*core.Term
	for i := 0; i < k; i++ {
		bs = append(bs, fmt.Sprintf("#b%d", i+1))
		bt = append(bt, core.Name(bs[i]))
	}
	body := core.Fn([]string{core.TupleBinder}, core.App(core.Name(core.TupleBinder), append(bt, rt.shape.build(hs, &next))...))
	def := core.App(&core.Term{Kind: core.KApp, Kids: append([]*core.Term{core.Name(v.Name)}, args...)},
		core.Fn(append(bs, hs...), body))
	tg.Defs[rt.mod] = append(tg.Defs[rt.mod], core.Form{Kind: "def", Name: LendName(rt.local, k), Term: core.Fn(params, def)})
	return nil
}

func staticNamesOf(ps []StaticParam) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Name
	}
	return out
}

// RawName and nicheName are the loader's own primitives. A `#` keeps a program
// from writing them, and they contain no `.`, because core reads a dotted name
// as an import's alias and any other name a module does not define as a
// primitive (core/reduce.go, resolve).
func RawName(q string) string { return "#raw:" + strings.ReplaceAll(q, ".", ":") }
func hasUse(fs []core.Form, u core.Form) bool {
	for _, f := range fs {
		if f.Kind == "use" && f.Name == u.Name && f.Alias == u.Alias {
			return true
		}
	}
	return false
}

func nicheName(ty string) string { return "#niche:" + strings.ReplaceAll(ty, ".", ":") }

// DeclaredName inverts RawName: the name a raw call was declared under, which is
// the host's own declaration and is checked against the host under that name
// (gauntlet/stdlib, TestHandDeclarationsAgreeWithTheHost). A module path has no
// `.`, so every `:` after the prefix was one.
func DeclaredName(raw string) (string, bool) {
	if !strings.HasPrefix(raw, "#raw:") {
		return "", false
	}
	return strings.ReplaceAll(strings.TrimPrefix(raw, "#raw:"), ":", "."), true
}

// spelled is how a diagnostic names a primitive: a raw call by the declaration
// the program wrote, since `#raw:…` is the compiler's own name for it.
func spelled(name string) string {
	if d, ok := DeclaredName(name); ok {
		return d
	}
	return name
}

// resolve maps every type in the shape.
func (s *shape) resolve(f func(string) string) {
	if s.ty != "" {
		s.ty = f(s.ty)
	}
	if s.option != "" {
		s.option = f(s.option)
	}
	if s.err != "" {
		s.err = f(s.err)
	}
	for _, e := range s.elems {
		e.resolve(f)
	}
	if s.payload != nil {
		s.payload.resolve(f)
	}
}

// host is H(R): the host's values behind a declared result, in order.
func (s *shape) host() []string {
	switch {
	case s.unit:
		return nil
	case s.ty != "":
		return []string{s.ty}
	case s.option != "" && s.flag:
		return []string{s.option, "bool"}
	case s.option != "":
		return []string{s.option}
	case s.elems != nil:
		var out []string
		for _, e := range s.elems {
			out = append(out, e.host()...)
		}
		return out
	}
	return append(s.payload.host(), s.err)
}

func (s *shape) niches() []string {
	switch {
	case s.option != "" && s.flag:
		return nil
	case s.option != "":
		return []string{s.option}
	case s.elems != nil:
		var out []string
		for _, e := range s.elems {
			out = append(out, e.niches()...)
		}
		return out
	case s.payload != nil:
		return append(s.payload.niches(), s.err)
	}
	return nil
}

// build is r: the term that rebuilds the declared result from the host values
// hs[*next:], consuming them in H's order.
func (s *shape) build(hs []string, next *int) *core.Term {
	take := func() *core.Term {
		n := core.Name(hs[*next])
		*next++
		return n
	}
	niche := func(ty string, v *core.Term) *core.Term {
		if s.niche != "" {
			return core.App(core.Name(s.niche), v)
		}
		return core.App(core.Name(nicheName(ty)), v)
	}
	switch {
	case s.unit:
		return core.Fn([]string{"#k"}, &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name("#k")}})
	case s.ty != "":
		return take()
	case s.option != "" && s.flag:
		e, ok := take(), take()
		return core.App(core.Name("if"), ok, core.App(core.Name(core.SomeName()), e), core.Name(core.NoneName()))
	case s.option != "":
		e := take()
		return core.App(core.Name("if"), niche(s.option, e), core.Name(core.NoneName()), core.App(core.Name(core.SomeName()), e))
	case s.elems != nil:
		kids := []*core.Term{core.Name("#k")}
		for _, e := range s.elems {
			kids = append(kids, e.build(hs, next))
		}
		return core.Fn([]string{"#k"}, &core.Term{Kind: core.KApp, Kids: kids})
	}
	ok := s.payload.build(hs, next)
	e := take()
	return core.App(core.Name("if"), niche(s.err, e),
		core.App(core.Name(s.succ), ok), core.App(core.Name(s.fail), e))
}

// shapeOf reads a declared result in module mod.
func (tg *Target) shapeOf(t *core.Term, mod string) (*shape, error) {
	if comps, ok := tupleComponents(t); ok {
		if len(comps) == 0 {
			return &shape{unit: true}, nil
		}
		s := &shape{elems: []*shape{}}
		for _, c := range comps {
			e, err := tg.shapeOf(c, mod)
			if err != nil {
				return nil, err
			}
			s.elems = append(s.elems, e)
		}
		return s, nil
	}
	if t.Kind == core.KApp && len(t.Kids) >= 2 && t.Kids[0].Kind == core.KName && !typeFormer(t.Kids[0].Name) {
		head := t.Kids[0].Name
		if head == "option" {
			if len(t.Kids) != 2 {
				return nil, fmt.Errorf("Option(E) takes one set")
			}
			if ty := core.TypeName(t.Kids[1]); ty != "" {
				return &shape{option: ty}, nil
			}
			// a set a constructor makes, `Option(Handle(T))`: it had no name, and an option of nothing was dereferenced (golib-system-2026-12-23)
			e, err := tg.shapeOf(t.Kids[1], mod)
			if err != nil {
				return nil, err
			}
			if e.ty == "" {
				return nil, fmt.Errorf("Option(%s) is no result a host gives: an Option's set is one value of the host's", core.ShowTerm(t.Kids[1]))
			}
			return &shape{option: e.ty}, nil
		}
		// A TARGET'S OWN FORMER applied is a host set, not a variant (ADR 0220 item 4)
		// its name found as every name is, the module's own first (ADR 0073): bare, it was read for a variant of the module `` (golib-net-2026-12-22)
		if q := tg.named(mod, head, func(k string) bool { _, ok := tg.Formers[k]; return ok && (k == head || !PlantFormerByPath) }); q != "" {
			return &shape{ty: core.TypeTerm(core.App(core.Name(q), t.Kids[1:]...))}, nil
		}
		return tg.variantShape(head, t.Kids[1:], mod)
	}
	ty := core.TypeName(t)
	if ty == "" {
		return nil, fmt.Errorf("%s is not a type", t)
	}
	return &shape{ty: ty}, nil
}

// PlantFormerByPath finds a set constructor in a result by its whole path alone, as before (TestAModulesOwnConstructorIsBare).
var PlantFormerByPath bool

// variantShape reads `(A.V T E)`: the variant V of the library module the
// module's `(use … as A)` names, marked (success s), with one other
// constructor c whose payload is E.
func (tg *Target) variantShape(head string, args []*core.Term, mod string) (*shape, error) {
	alias, vname, path := "", head, ""
	if strings.Contains(head, ".") { // by a `use` of its own module, which the definition the retraction makes speaks through
		alias, vname, _ = strings.Cut(head, ".")
		path = moduleOf(tg.through(mod, head, func(string) bool { return true }))
	}
	if path == "" && alias == "" {
		return nil, fmt.Errorf("its result is in %s, which module %s neither declares nor is inside one that does", core.ShowSet(head), mod)
	}
	if path == "" {
		return nil, fmt.Errorf("its result names %s, and module %s has no `use` for %s", core.ShowSet(head), mod, core.ShowName(alias))
	}
	sum, err := tg.readVariant(path, vname)
	if err != nil {
		return nil, err
	}
	if sum.Success == "" {
		return nil, fmt.Errorf("variant %s marks no `success` constructor, so it is not a "+
			"model of the exception monad (spec/errors.md §2)", head)
	}
	if len(args) != len(sum.Params) {
		return nil, fmt.Errorf("%s(…) takes %d type arguments, not %d", core.ShowSet(head), len(sum.Params), len(args))
	}
	sigma := map[string]*core.Term{}
	for i, p := range sum.Params {
		sigma[p] = args[i]
	}
	instance := func(payload string) (*core.Term, bool) {
		if a, ok := sigma[payload]; ok {
			return a, true
		}
		if payload == "" {
			return nil, false
		}
		return core.Name(payload), true
	}
	s := &shape{succ: core.TagSym(alias + "." + sum.Success)}
	var others []core.Variant
	for _, v := range sum.Variants {
		if v.Name == sum.Success {
			pt, ok := instance(v.Payload)
			if !ok {
				s.payload = &shape{unit: true}
				continue
			}
			ps, err := tg.shapeOf(pt, mod)
			if err != nil {
				return nil, err
			}
			s.payload = ps
			continue
		}
		others = append(others, v)
	}
	if len(others) != 1 {
		return nil, fmt.Errorf("variant %s has %d constructors besides its success; a host's "+
			"failure is one value, so a retraction needs exactly one (spec/errors.md §4.1)", head, len(others))
	}
	et, ok := instance(others[0].Payload)
	if !ok {
		return nil, fmt.Errorf("variant %s's failure constructor %s carries nothing, so it cannot "+
			"carry the host's error", head, others[0].Name)
	}
	s.fail = core.TagSym(alias + "." + others[0].Name)
	s.err = core.TypeName(et)
	return s, nil
}

// libModule is a library module as readVariant found it: its forms, or why
// none were read.
type libModule struct {
	forms []core.Form
	err   error
	found bool // on the library path at all
}

// PlantLibFormsUnshared reads the module again at every call, as before the
// memo: the answers are the same and only the time differs
// (TestReadVariantIsMemoized).
var PlantLibFormsUnshared bool

// readVariant finds variant name in the library module at path.
func (tg *Target) readVariant(path, name string) (*core.Sum, error) {
	m, ok := tg.libForms[path]
	if !ok || PlantLibFormsUnshared {
		m = tg.readLibModule(path)
		if tg.libForms == nil {
			tg.libForms = map[string]libModule{}
		}
		tg.libForms[path] = m
	}
	if !m.found {
		return nil, fmt.Errorf("library module %s is not on the library path %v", path, tg.OwnLibs)
	}
	if m.err != nil {
		return nil, m.err
	}
	for _, f := range m.forms {
		if f.Kind == "sum" && f.Sum != nil && f.Sum.Name == name {
			return f.Sum, nil
		}
	}
	return nil, fmt.Errorf("library module %s declares no variant %s", path, name)
}

// libReads counts readLibModule's reads of a file, for the memo's test.
var libReads tally.N

// readLibModule reads the library module at path from the first library
// directory that holds it, by its exact name.
func (tg *Target) readLibModule(path string) libModule {
	file, ok := core.OnPath(tg.OwnLibs, path)
	if !ok {
		return libModule{}
	}
	b, err := core.ReadSource(file)
	if err != nil {
		return libModule{err: err, found: true}
	}
	libReads.Inc()
	forms, err := core.ReadModule(string(b), file, path)
	return libModule{forms: forms, err: err, found: true}
}

// mentionsComponent reports whether a term names a component of a tuple result.
func mentionsComponent(t *core.Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == core.KName && strings.HasPrefix(t.Name, core.ResultName+"#") {
		return true
	}
	for _, k := range t.Kids {
		if mentionsComponent(k) {
			return true
		}
	}
	return false
}

// onePerComponent reports a tuple whose every component is one host value.
func (s *shape) onePerComponent() bool {
	if s.elems == nil {
		return false
	}
	for _, e := range s.elems {
		if len(e.host()) != 1 {
			return false
		}
	}
	return true
}

// PlantNicheSwapped tests each declaration's failure against the other
// sentinel, −1 as NULL: CreateFileA of a missing file then answers 'some, and
// the program opens what does not exist (TestAHandleIsAHostTypeAndItsFailureANiche).
var PlantNicheSwapped bool

// composeThrows composes each raw call of a declaration marked `throws` with the target's run (ADR 0222): a method that
// throws is a Kleisli arrow A → T B of the exception monad T X = X + E, the declaration's coproduct result(B, error)
// retracted to its raw call with two destinations, the value and the error; the run, the same natural transformation
// at every such call, puts the call in its `${call}` and the destinations in `${r}0` and `${r}1`. Call keeps the call
// alone for the host checks. A `throws` declaration whose raw call is not of two destinations, or on a target that
// states no run, is refused. PlantThrowsUnrun leaves the call alone, unrun.
func (tg *Target) composeThrows() error {
	var names []string
	for n, p := range tg.Prims.All() {
		if p.Throws {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		if !strings.HasPrefix(n, "#raw:") {
			if _, retracted := tg.Prims.Get(RawName(n)); retracted {
				continue // the declaration, defined over its raw call
			}
			return fmt.Errorf("%s throws, and its result is no result(B, error): a throwing call's run gives its value or "+
				"its error (ADR 0222), and nothing reads which", core.ShowName(n))
		}
		key, word := "throws", "expr"
		if len(p.Results) == 0 { // Result((), E): its error alone
			key, word = "throws stmt", "stmt"
		}
		run, ok := tg.Runs[key]
		if !ok {
			return fmt.Errorf("%s throws, and target %s states no run: write `repr throws host %s \"…\"` (ADR 0222)",
				core.ShowName(n), tg.Name, word)
		}
		if len(p.Results) != 2 && (len(p.Results) != 0 || p.Result == "") {
			return fmt.Errorf("%s throws and gives %d results: the run is of a call of one value, or of none (ADR 0222)", core.ShowName(n), len(p.Results))
		}
		if p.Kind != word {
			return fmt.Errorf("%s throws and is a host %s: a call of a value is `host expr`, and one of none `host stmt`, since its run reads its value or has none to read", core.ShowName(n), p.Kind)
		}
		p.Kind = "expr" // what it is once it is run: its error a value
		p.Call = p.Form
		if !PlantThrowsUnrun {
			p.Form = strings.NewReplacer("${call}", p.Form, "${r}0", "%r0", "${r}1", "%r1").Replace(run)
		}
		tg.SetPrim(n, p)
	}
	return nil
}

// PlantThrowsUnrun leaves a throwing declaration's call unrun: the call alone, nothing caught (TestAThrowingCallIsRun).
var PlantThrowsUnrun bool
