package emit

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A MANIFEST TYPE IS A TYPE WITH A DEFINIENS — theories.md §2's four cells at the
// TYPE level, and the other half of step 4 of the build order.
//
//	(type rune (int -2147483648 2147483647))
//
// §2 classifies a declaration by whether it has a definiens `t` and whether it
// has a realization `ρ`. At the term level the four cells are a `sig`, a `def`, a
// `prim` and a constant. At the TYPE level they are the same four, and only two
// were built: `(type NAME (host "spelling"))` is the ABSTRACT type — a name this
// language can hold and cannot look inside — and `(type NAME τ)` is the MANIFEST
// one, a name that MEANS something already writable.
//
// UNFOLDING IS δ, exactly as it is for a definition, and it erases the name: a
// declaration written `((r rune))` is the declaration written
// `((r (int -2147483648 2147483647)))`, so no backend, no analysis and no
// generator learns that aliases exist. That is why an alias may not also carry a
// realization — after δ the name is gone, so a host spelling attached to it could
// never be reached, and a claim nothing can use is a claim nothing checks.
//
// IT IS UNFOLDED AFTER THE GLUE, for constend.go's reason: the alias may be
// declared in another file or another layer. Here it costs no deferral, because
// a canonical type is a string with a small grammar and the rewrite is a walk
// over it — which is also what makes the invariant checkable: after the pass no
// alias name occurs in any declaration, and the pass says so by refusing a cycle.

// aliasOf reads `set NAME = τ`, the definiens form, returning the canonical spelling of τ.
func aliasOf(name string, set *core.Term, path string) (string, error) {
	ty := core.TypeTerm(set)
	switch {
	case set.Kind == core.KStr:
		// A HOST SPELLING GOES INSIDE (host …), theories.md §5.2 — the one clause
		// that carries host text. Without that rule "no host clause" would stop
		// meaning "no claim about any host".
		return "", fmt.Errorf("%s: `set %s = \"…\"`: a host spelling goes after `host` — write "+
			"`set NAME = host \"spelling\"`; a bare set is a manifest type", path, core.ShowSet(name))
	case ty == "":
		return "", fmt.Errorf("%s: `set %s = S` — S must be a set, got %s", path, core.ShowSet(name), core.ShowTerm(set))
	case core.IsProd(ty):
		// SEVERAL RESULTS ARE DECIDED AT THE DECLARATION, not after it: primOf
		// splits a `tuple` result into Prim.Results while reading the sig, and an
		// alias is unfolded later, so a name standing for a tuple would be one
		// result where the tuple it means is two. Writing the tuple says it.
		return "", fmt.Errorf("%s: `set %s = %s`: a manifest type may not stand for a product, because "+
			"several results are read from the declaration itself; write the product", path, core.ShowSet(name), core.ShowSet(ty))
	}
	return ty, nil
}

// mapTypeNames rewrites every NAME occurring in a canonical type, leaving the
// structure alone. The grammar is the one TypeName produces.
func mapTypeNames(ty string, f func(string) string) string {
	switch {
	case strings.HasPrefix(ty, "array "):
		return "array " + mapTypeNames(ty[len("array "):], f)
	case strings.HasPrefix(ty, "buffer "):
		return "buffer " + mapTypeNames(ty[len("buffer "):], f)
	case core.IsCell(ty):
		return "cell " + mapTypeNames(core.CellElem(ty), f)
	case strings.HasPrefix(ty, "map "):
		if k, v, ok := core.MapTypes(ty); ok {
			return "map " + mapTypeNames(k, f) + " " + mapTypeNames(v, f)
		}
	case strings.HasPrefix(ty, "int "):
		return ty // a range: two endpoints, no names
	case strings.HasPrefix(ty, CallbackPrefix):
		return ty // a claim by its qualified name, resolved by tg.Callbacks
	case core.IsProd(ty):
		parts := core.ProdTypes(ty)
		for i, p := range parts {
			parts[i] = mapTypeNames(p, f)
		}
		return "prod(" + strings.Join(parts, ", ") + ")"
	}
	// A RECORD'S AND A STRUCT'S FIELDS are types, in the order written (ADR 0128).
	if core.IsRecord(ty) {
		i := strings.Index(ty, "{")
		head, body := ty[:i], ty[i+1:len(ty)-1]
		var parts []string
		depth, start := 0, 0
		for j := 0; j <= len(body); j++ {
			if j < len(body) {
				switch body[j] {
				case '(', '{':
					depth++
				case ')', '}':
					depth--
				}
				if !(body[j] == ';' && depth == 0) {
					continue
				}
			}
			part := body[start:j]
			if k := strings.Index(part, ": "); k >= 0 {
				part = part[:k+2] + mapTypeNames(part[k+2:], f)
			}
			parts = append(parts, part)
			start = j + 2
		}
		return head + "{" + strings.Join(parts, "; ") + "}"
	}
	if ctor, args, ok := core.Applied(ty); ok {
		for i, a := range args {
			args[i] = mapTypeNames(a, f)
		}
		// the constructor is a name too, a target's former resolved as any set's name (ADR 0220 item 4, ADR 0073); a variant's
		// resolves to no host set and stays as written. PlantFormerUnresolved leaves it, so `constructor(Hash)` names nothing
		if !PlantFormerUnresolved {
			ctor = f(ctor)
		}
		return ctor + "(" + strings.Join(args, ", ") + ")"
	}
	return f(ty)
}

// PlantAliasWritesShared writes a type name unfolded into the loaded target's own list, which every compile's copy reads (TestCompilesBesideEachOther).
var PlantAliasWritesShared bool

// unfoldAliases replaces every manifest type by what it means, everywhere a
// declaration states a type. It runs on the glued target, before the core is
// injected and before companions are expanded, so every later pass sees a target
// in which no alias name occurs.
func (tg *Target) unfoldAliases() error {
	if len(tg.Aliases) == 0 {
		return nil
	}
	for n := range tg.Aliases {
		if _, host := tg.Types[n]; host {
			return fmt.Errorf("%s is declared both as a manifest type and as a host type; "+
				"a type has one definition", n)
		}
	}
	if err := tg.aliasesEnd(); err != nil {
		return err
	}
	for n, p := range tg.Prims.All() { // each name a set's key: a declaration a companion was given is read in no module
		inStruct := false
		sub := func(ty string) string {
			// a cell of a C type with a layout keeps its name (UnfoldType); and a parameter whose set is one is `const T*`, the reference to a
			// fresh copy of its encoding, a cell the host only reads (ADR 0084 P2: `_In_` is a value passed); the call passes the copy's bytes or,
			// under ref(x), its address (ADR 0130; cPrototypes decides which)
			if tg.Layouts[ty].Fields != nil {
				inStruct = true
				return "cell " + ty
			}
			return tg.UnfoldType("", ty)
		}
		// WRITTEN IN LISTS OF ITS OWN: a copy of a loaded target has the loaded one's, which another compile may be reading (sideby-2026-12-23)
		put := func(l *[]string, i int, v string) {
			if (*l)[i] == v && !PlantAliasWritesShared {
				return
			}
			if !PlantAliasWritesShared {
				*l = slices.Clone(*l)
			}
			(*l)[i] = v
		}
		for i, a := range p.Args {
			inStruct = false
			if k := core.ArrayElem(a); tg.Layouts[k].Fields != nil && !core.IsCell(a) {
				p.Rows = maps.Clone(p.Rows)
				if p.Rows == nil {
					p.Rows = map[int]Rows{}
				}
				p.Rows[i] = Rows{Set: k}
			}
			put(&p.Args, i, sub(a))
			if inStruct && !containsInt(p.InStructs, i) {
				p.InStructs = append(slices.Clip(p.InStructs), i)
			}
		}
		for i, r := range p.Results {
			put(&p.Results, i, sub(r))
		}
		if p.Result != "" {
			p.Result = sub(p.Result)
		}
		p.Ensures = tg.roundedSets(moduleOf(n), p.Ensures)
		// A STRUCT C ANSWERS (ADR 0291) is one the call writes, S → T being S → (T's cell → ()) with the cell the caller's: C's own calling convention does it so for a struct of most sizes, and the printer stores the register where it does not.
		if p.CSym != "" && core.IsCell(p.Result) && !PlantStructAnsweredUnwritten {
			p.Outs = append(slices.Clip(p.Outs), len(p.Args))
			p.Args = append(slices.Clip(p.Args), p.Result)
			p.Names = append(slices.Clip(p.Names), core.ResultName)
			p.Result, p.Kind, p.StructRet = core.UnitType, "stmt", true
		}
		tg.SetPrim(n, p)
	}
	return nil
}

// roundedSets is t with the set of each rounding in it the one its name in module mod denotes: `ensure r == round(F32, a + b)` states a rounding onto float(2, 24, -126, 127) where F32 is that module's name of it, and is a target's
// realization of it by the format and not by its name (ir/doubles.go).
func (tg *Target) roundedSets(mod string, t *core.Term) *core.Term {
	if t == nil || len(t.Kids) == 0 || PlantRoundedNameUnread {
		return t
	}
	out := t
	set := func(i int, k *core.Term) {
		if k == t.Kids[i] {
			return
		}
		if out == t {
			c := *t
			c.Kids = slices.Clone(t.Kids)
			out = &c
		}
		out.Kids[i] = k
	}
	for i, k := range t.Kids {
		set(i, tg.roundedSets(mod, k))
	}
	if t.Kind == core.KApp && len(t.Kids) >= 3 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == core.RoundName {
		ty := t.Kids[1].Str
		if t.Kids[1].Kind != core.KStr {
			ty = core.TypeTerm(t.Kids[1])
		}
		if u := tg.UnfoldType(mod, ty); ty != "" && (core.IsF64Set(u) || t.Kids[1].Kind == core.KStr && u != ty) {
			set(1, core.Str(u))
		}
	}
	return out
}

// PlantRoundedNameUnread reads a rounding's set as it is written, so one a target's module names is a set the numbers' pass had not heard of (TestARoundingOntoATargetsSet).
var PlantRoundedNameUnread bool

// PlantStructAnsweredUnwritten leaves a struct C answers a result of the call, which no instruction holds (TestACFunctionAnswersAStruct).
var PlantStructAnsweredUnwritten bool

// aliasesEnd refuses manifest types in a circle, naming the chain: δ to a fixpoint ends unless the definitions are circular, the well-founded
// order theories.md §2 keeps for definitions, one level up.
func (tg *Target) aliasesEnd() error {
	done := map[string]bool{}
	var walk func(k string, path []string) error
	walk = func(k string, path []string) error {
		if done[k] || tg.Aliases[k] == "" {
			return nil
		}
		if slices.Contains(path, k) {
			return fmt.Errorf("manifest type %s is defined in terms of itself: %s", k, strings.Join(append(path, k), " -> "))
		}
		for _, n := range TypeNames(tg.Aliases[k]) {
			if err := walk(n, append(path, k)); err != nil {
				return err
			}
		}
		done[k] = true
		return nil
	}
	for _, n := range slices.Sorted(maps.Keys(tg.Aliases)) { // deterministic diagnostics
		if err := walk(n, nil); err != nil {
			return err
		}
	}
	return nil
}

func moduleOf(n string) string {
	if i := strings.LastIndex(n, "."); i > 0 {
		return n[:i]
	}
	return ""
}

func baseOf(n string) string {
	if i := strings.LastIndex(n, "."); i > 0 {
		return n[i+1:]
	}
	return n
}

// langTypes are the type words the LANGUAGE owns. A target may not give one a
// definiens, for booleans.md's reason one level up: a host does not get to say
// what `int` means.
var langTypes = map[string]bool{"int": true, "f64": true, "bool": true, "string": true}

// unfoldSig reads a program's header through the target's manifest sets, as
// unfoldAliases reads the target's own declarations: a definition a target
// fragment provides names them bare (windows' `error`, the DWORDs, ADR 0112),
// and a claim compares the sets they denote. δ to a fixpoint, bounded: the
// definitions are acyclic, which unfoldAliases already checked.
func (tg *Target) unfoldSig(name string, sig *core.Sig) {
	if len(tg.Aliases) == 0 || sig == nil {
		return
	}
	mod := moduleOf(name)
	sub := func(ty string) string { return tg.UnfoldType(mod, ty) }
	sig.Result = sub(sig.Result)
	for i := range sig.Results {
		sig.Results[i] = sub(sig.Results[i])
	}
	for i := range sig.Params {
		sig.Params[i].Type = sub(sig.Params[i].Type)
	}
}

// UnfoldType is a set as module mod's declarations write it, read through the target's manifest sets: δ to a fixpoint, each definition in its own
// module, where it is written (minwindef's WPARAM is `basetsd.UINT_PTR` there, whatever module named WPARAM). A set no alias names is its key.
//
// A CELL OF A C TYPE WITH A LAYOUT keeps the type's name (llvm.md §6b): the name denotes the record set and selects the layout, and unfolded to its
// record the layout would be lost. Anywhere else the name unfolds to its set (SetIn).
func (tg *Target) UnfoldType(mod, ty string) string {
	if core.IsCell(ty) {
		if k := tg.setNamed(mod, core.CellElem(ty)); tg.Layouts[k].Fields != nil {
			return "cell " + k
		}
	}
	return tg.SetIn(mod, ty)
}

// SetIn is UnfoldType with every name unfolded, a layout's too.
func (tg *Target) SetIn(mod, ty string) string {
	return mapTypeNames(ty, func(n string) string {
		k := tg.setNamed(mod, n)
		if def, ok := tg.Aliases[k]; ok {
			return tg.SetIn("", def) // whose names are keys since resolveTypeNames
		}
		return k
	})
}

// PlantFormerUnresolved leaves an applied set's constructor unresolved, so a former named bare in its module names nothing
// (TestATargetsFormerIsAStaticFunction).
var PlantFormerUnresolved bool
