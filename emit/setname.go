package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A SET'S NAME DENOTES A SET (spec/typevalues.md §1a, ADR 0073). A header's set
// is a term of the set algebra, and its denotation ⟦·⟧ is defined by structural
// recursion: a homomorphism from the free algebra of set expressions into sets,
// total exactly when every atom is bound in the environment of named sets,
//
//	Γ_T = the language's sets ∪ dom(T's types),
//
// the language's sets being the open elements `?` and `?int`, the ranges, and
// the formers (`array`, `buffer`, `cell`, `map`, products), and the target's
// types the ones its files declare, the language's base sets among them (`int`,
// `bool`, `f64`, `string`, `any`). So ⊢ S set is a scope check, the twin of a
// term's "is not bound": a name nothing binds has no denotation, and a claim
// about a set that is not one says nothing.
//
// A program's variants are sets too (sums), since a definition's parameter may be one (ADR 0165); at an entry point one is refused at load
// (sums.md §6).
//
// Before ADR 0073 an unbound name was an opaque type: `fn f(x ∈ Array(Nonesuch))`
// printed Go's `[]/*Nonesuch?*/`, which does not build, and `fn g(x ∈ Nonesuch)`
// was refused at its first use as though Nonesuch were a set.

// PlantTextsAreTheTargets has String a set only where the target represents it, as it was (TestANotationIsReadWhereNoTextIs).
var PlantTextsAreTheTargets bool

// PlantPayloadUnbound takes a variant for a set whatever its constructors carry (TestSetsInACircleAreRefused).
var PlantPayloadUnbound bool

// UnboundSet is unboundSet for a claim in a body.
func (tg *Target) UnboundSet(ty string, sums map[string]*core.Sum) string {
	return tg.unboundSet(ty, sums)
}

// unboundSet returns the first atom of the canonical set ty that Γ_T does not
// bind, or "" when ⊢ ty set.
func (tg *Target) unboundSet(ty string, sums map[string]*core.Sum) string {
	switch {
	case ty == "" || ty == "?" || ty == "?int":
		return "" // no claim, or an element the first store solves (types.md §3.1)
	}
	if _, ok := tg.Types[ty]; ok {
		return ""
	}
	// A MANIFEST SET denotes what its definition denotes (windows' `error`, the
	// DWORDs, ADR 0112).
	if def, ok := tg.Aliases[ty]; ok {
		// its definition read in its own module, where `basetsd.UINT_PTR`
		// is named (WPARAM's, in a program's header)
		return tg.unboundSet(tg.SetIn(moduleOf(ty), def), sums)
	}
	// ∅ IS THE LANGUAGE'S ON EVERY TARGET (ADR 0090): it has no element, so
	// it needs no representation.
	if ty == core.EmptyType {
		return ""
	}
	// A TEXT IS THE LANGUAGE'S TOO: what a target lacks is its representation, asked of the values that are left (ir/notext.go)
	if ty == "string" && !PlantTextsAreTheTargets {
		return ""
	}
	if _, _, ok := core.IntRangeBig(ty); ok || core.UnboundedRange(ty) {
		return ""
	}
	// F64 ∩ [lo, hi] is a subset of F64, so it denotes a set where F64 does.
	if _, _, ok := core.F64Range(ty); ok {
		return tg.unboundSet(core.F64Name, sums)
	}
	for _, elem := range []string{core.ArrayElem(ty), core.BufferElem(ty), core.CellElem(ty)} {
		if elem != "" {
			return tg.unboundSet(elem, sums)
		}
	}
	if k, v, ok := core.MapTypes(ty); ok {
		if u := tg.unboundSet(k, sums); u != "" {
			return u
		}
		return tg.unboundSet(v, sums)
	}
	if core.IsProd(ty) {
		for _, f := range core.ProdTypes(ty) {
			if u := tg.unboundSet(f, sums); u != "" {
				return u
			}
		}
		return ""
	}
	// A RECORD SET denotes a set where each component's does (ADR 0128).
	if core.IsRecord(ty) {
		_, fs := core.RecordFields(ty)
		for _, f := range fs {
			if u := tg.unboundSet(f, sums); u != "" {
				return u
			}
		}
		return ""
	}
	// THE LANGUAGE'S OPTION is a set where its argument is one, 1 + X (ADR 0164)
	if x := core.OptionElem(ty); x != "" {
		return tg.unboundSet(x, sums)
	}
	// A PROGRAM'S VARIANT is a set (ADR 0165: a definition's parameter may be one)
	if s := sums[ty]; s != nil && len(s.Params) == 0 && !PlantVariantNoSet {
		// and what each of its constructors carries is one: `set A = 'a(B) ∪ 'z` before B is defined carried a name of nothing (core/wellfounded.go says
		// no path comes back)
		for _, v := range s.Variants {
			if u := tg.unboundSet(v.Payload, sums); u != "" && !PlantPayloadUnbound {
				return u
			}
		}
		return ""
	}
	if head, args, ok := core.Applied(ty); ok {
		if head == core.AddressType && len(args) == 1 { // of who may be sent an element of a set (spec/processes.md §2)
			if sums[args[0]] != nil || sums[args[0]+core.SetsSuffix] != nil { // by its name, which may be the set this is in
				return ""
			}
			return tg.unboundSet(args[0], sums)
		}
		if _, former := tg.Formers[head]; former { // the target's own function of sets (ADR 0220), a set where its arguments are
			for _, a := range args {
				if u := tg.unboundSet(a, sums); u != "" {
					return u
				}
			}
			return ""
		}
		if s := sums[head]; s != nil && len(s.Params) == len(args) && !PlantVariantNoSet {
			for _, a := range args {
				if u := tg.unboundSet(a, sums); u != "" {
					return u
				}
			}
			return ""
		}
		return head // a type constructor applied: no program declares one (above)
	}
	// A former the checks above do not take apart (`fn`, `record`: not built)
	// is not this judgement's to refuse.
	if f := strings.Fields(ty); len(f) > 1 && core.IsTypeFormer(f[0]) {
		return ""
	}
	return ty
}

func isSetOperator(s string) bool { return s == "∪" || s == "∩" || s == "∖" }

// setOperatorIn is the set in ty that is written with the operator, which no normal form was found of (core/setform.go), and the two sets it is of; "" where there is none.
func setOperatorIn(ty, op string) (string, string, string) {
	if !isSetOperator(op) {
		return "", "", ""
	}
	at := strings.Index(ty, op+"(")
	if at < 0 {
		return "", "", ""
	}
	depth := 0
	for i := at; i < len(ty); i++ {
		switch ty[i] {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				if _, args, ok := core.Applied(ty[at : i+1]); ok && len(args) == 2 {
					return op, args[0], args[1]
				}
				return "", "", ""
			}
		}
	}
	return "", "", ""
}

// HeaderSets refuses a header that names a set Γ_T does not bind, the compiler that ships's entry to headerSets, as the old
// checker asked it: the target's manifest sets unfolded first (ADR 0112), a derived header (a variant's, a lifted λ's) not asked,
// and a callback's named claim a set, the arrow it names (the evaluator reads it so; finding 162's refusal was the old compiler's).
func (tg *Target) HeaderSets(name string, sig *core.Sig, sums map[string]*core.Sum) error {
	if sig == nil || sig.Derived {
		return nil
	}
	s := *sig
	s.Params = append([]core.SigParam(nil), sig.Params...)
	s.Results = append([]string(nil), sig.Results...)
	tg.unfoldSig(name, &s)
	for i, p := range s.Params {
		if strings.HasPrefix(p.Type, core.CallbackPrefix) {
			s.Params[i].Type = ""
		}
	}
	return tg.headerSets(name, &s, sums)
}

// headerSets refuses a header that names a set Γ_T does not bind, saying which
// position names it.
func (tg *Target) headerSets(name string, sig *core.Sig, sums map[string]*core.Sum) error {
	refuse := func(where, ty, atom string) error {
		// A CALLBACK'S NAMED CLAIM is an arrow a host's declaration names (ADR 0133, 0143); a
		// definition's parameter takes the arrow (ADR 0178)
		if d, _, ok := tg.CallbackDecl(strings.TrimPrefix(ty, core.CallbackPrefix)); ok && strings.HasPrefix(ty, core.CallbackPrefix) {
			ps := make([]string, len(d.Params))
			for i, p := range d.Params {
				n := fmt.Sprintf("x%d", i+1)
				if i < len(d.Names) && d.Names[i] != "" {
					n = d.Names[i]
				}
				ps[i] = core.ShowName(n) + " ∈ " + core.ShowSet(p)
			}
			r := core.ShowSet(d.Result)
			if r != "()" {
				r = "(" + r + ")"
			}
			return fmt.Errorf("%s: its header's %s names the callback claim %s, which a host's declaration names: a "+
				"definition's parameter takes the arrow it is, fn(%s) %s (ADR 0178)", core.ShowName(name), where,
				core.ShowName(strings.TrimPrefix(ty, core.CallbackPrefix)), strings.Join(ps, ", "), r)
		}
		if op, a, b := setOperatorIn(ty, atom); op != "" {
			for _, s := range []string{a, b} { // a name of nothing is what to say first
				if u := tg.unboundSet(s, sums); u != "" && !isSetOperator(u) {
					atom, op = u, ""
					break
				}
			}
			a, b = core.ShowSet(a), core.ShowSet(b)
			switch op {
			case "∪":
				return fmt.Errorf("%s: its header's %s is a value of %s or of %s, and those are sets of different kinds: which of them it is of has to be said when the program runs, "+
					"by a constructor each, `set Either = 'one(%s) ∪ 'other(%s)` (ADR 0308)", core.ShowName(name), where, a, b, a, b)
			case "∩":
				return fmt.Errorf("%s: its header's %s is in both %s and %s, and nothing is: they are sets of different kinds, so the set is empty (ADR 0308)", core.ShowName(name), where, a, b)
			case "∖":
				return fmt.Errorf("%s: its header's %s is in %s and not in %s, which takes nothing away or leaves nothing: name the set that is meant (ADR 0308)", core.ShowName(name), where, a, b)
			}
		}
		if r, ok := core.MapKeyRange(ty); ok {
			return fmt.Errorf("%s: its header's %s has its map's keys in %s, and a map's keys are claimed of Int or of String alone: that each "+
				"is in a range is not built (maps.md). Write Map(Int, …)", core.ShowName(name), where, core.ShowSet(r))
		}
		return fmt.Errorf("%s: its header's %s names %s, which is no set: not one of the language's "+
			"and not declared by target %s (spec/typevalues.md §1a, "+
			"ADR 0073). Declare it, import the module that does, or correct the name",
			core.ShowName(name), where, core.ShowName(atom), tg.Name)
	}
	if sig.Takes != "" {
		if u := tg.unboundSet(sig.Takes, sums); u != "" {
			return refuse("`receive`", sig.Takes, u)
		}
	}
	for i, p := range sig.Params {
		// AN ARROW'S SETS ARE NAMES TOO: `c ∈ fn(u ∈ Digitz) (Int)` was a function of anything, its domain owed nowhere
		// (preorderlaw-2026-12-12). elems(t) is of a parameter. PlantArrowSetUnasked.
		if p.Arrow != nil && core.IsArrowSet(p.Arrow) && !PlantArrowSetUnasked {
			doms, res, _ := core.ArrowParts(p.Arrow)
			for _, d := range append(append([]*core.Term(nil), doms...), res) {
				if t, ok := core.ElemsOf(d); ok {
					known := false
					for _, q := range sig.Params[:i] {
						known = known || q.Name == t
					}
					if !known {
						return refuse("parameter "+core.ShowName(p.Name), "elems("+t+")", "elems("+t+")")
					}
					continue
				}
				if ty := core.TypeTerm(d); ty != "" {
					if u := tg.unboundSet(tg.UnfoldType(moduleOf(name), ty), sums); u != "" {
						return refuse("parameter "+core.ShowName(p.Name), ty, u)
					}
				}
			}
		}
		if u := tg.unboundSet(p.Type, sums); u != "" {
			what := "parameter " + core.ShowName(p.Name)
			if p.Name == "" {
				what = fmt.Sprintf("parameter %d", i+1)
			}
			return refuse(what, p.Type, u)
		}
	}
	if u := tg.unboundSet(sig.Result, sums); u != "" {
		return refuse("result", sig.Result, u)
	}
	for j, r := range sig.Results {
		if u := tg.unboundSet(r, sums); u != "" {
			return refuse(fmt.Sprintf("result's component %d", j+1), r, u)
		}
	}
	return nil
}

// PlantVariantNoSet takes no program's variant for a set, as before: a definition over one that declares its result's set is refused
// (TestAClaimOverASumIsItsCases).
var PlantVariantNoSet bool

// PlantArrowSetUnasked asks nothing of a function parameter's sets, as before (TestAnArrowsSetsAreSets).
var PlantArrowSetUnasked bool

// declaredSets refuses a declaration of the target that names a set nothing gives (ADR 0073), when the target is loaded and whatever program
// is built: a program's headers were asked and a target's not, so `fn twice(n ∈ Nosuch)` reached the IR's verifier at its first call
// (target-files.md §10, 2026-12-12). A callback's claim is an arrow the target's own table holds, and a declaration over sets is asked at
// each instance. PlantDeclaredSetUnasked asks nothing.
func (tg *Target) declaredSets() error {
	if PlantDeclaredSetUnasked {
		return nil
	}
	// A FRAGMENT IS NOT A MODEL: a package's declarations loaded alone, as the host surveys load each, name sets that another fragment
	// gives, so their names are decided where the target is whole, which is where it has a backend to emit with.
	if _, err := tg.ResolveBackend(); err != nil {
		return nil
	}
	var bad []string
	for q, p := range tg.Prims.All() {
		if len(p.Static) > 0 || strings.HasPrefix(q, "#") { // a declaration over sets; the compiler's own
			continue
		}
		for _, tys := range [][]string{p.Args, p.Results, {p.Result}} {
			for _, ty := range tys {
				if u := tg.unboundSet(ty, nil); u != "" && core.LangSetName(u) == "" && !strings.HasPrefix(u, core.CallbackPrefix) {
					bad = append(bad, fmt.Sprintf("%s names %s", core.ShowName(q), core.ShowName(u)))
				}
			}
		}
	}
	if len(bad) == 0 {
		return nil
	}
	sort.Strings(bad)
	return fmt.Errorf("target %s: %s, which is no set: not one of the language's and not declared by the target (spec/typevalues.md §1a, ADR 0073)",
		tg.Name, bad[0])
}

// PlantDeclaredSetUnasked loads a target whose declarations name no set, as before (TestATargetsDeclarationNamesASet).
var PlantDeclaredSetUnasked bool
