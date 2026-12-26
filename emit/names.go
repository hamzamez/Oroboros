package emit

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// WHAT A NAME WRITTEN IN A TARGET FILE DENOTES, theories.md §3.4: one function, denotes, asked by every position of the loader and by core of
// what a target's definition says (names-2026-12-25).
//
// THE SCOPES ARE THE PATH'S PREFIXES. A bare N in module p is p.N, the same in each module enclosing p, or the target's own at its root.
// Enclosing is read off the path and never off the nesting, so `module m { module T { … } }` and `module m/T { … }`, one target by
// concatenation (target-files.md §1a), resolve alike. A name with a module is its path written out, or the alias of a `use`.
//
// WHAT IS ASKED FOR IS A SORT, a set or a value, and has says which symbols are of it: go/time/Time has the operation Month, and its result
// is go/time's set of that name.
//
// A `use` IS READ BY THE SAME RULE, an alias being a bare name (hamza, 2026-12-25): `use p as a` says that a is p, in its module and in those inside it, and
// an alias two scopes of a chain give, as two paths, is refused where it is written.

// scopes is a module path followed by each of its enclosing paths, ending at the root, "".
func scopes(mod string) []string {
	out := []string{mod}
	for mod != "" {
		mod = mod[:max(strings.LastIndexByte(mod, '/'), 0)]
		out = append(out, mod)
	}
	return out
}

// denotes is the symbol n is where the scopes in are asked in order, "" where none gives it, and the second symbol a bare one is, "" where there
// is none: a bare name two scopes give, as two symbols, is refused where it is written (ADR 0218), the weakest rule under which adding a
// declaration never moves a use. A name of the root is the symbol its realization names (Denotes), and a word of the language is no second one.
func (tg *Target) denotes(in []string, n string, has func(q string) bool) (q, second string) {
	if strings.Contains(n, ".") {
		if has(n) {
			return n, ""
		}
		return tg.through(in[0], n, has), ""
	}
	for _, s := range in {
		c := qualify(s, n)
		switch {
		case !has(c):
		case q == "":
			q = c
		case core.PlantNearestWins, s == "" && (core.LanguageSignature[n] || tg.Denotes(n) == q):
		default:
			return q, c
		}
	}
	return q, ""
}

// through is the symbol `a.x` is by a `use` of mod or of a module it is inside of, or "" where none has it. One found through an enclosing module's is
// written into mod's own, which is what core reads and what loads a library's module.
func (tg *Target) through(mod, n string, has func(q string) bool) string {
	a, x, _ := strings.Cut(n, ".")
	paths := tg.imported(mod, a)
	for _, p := range paths {
		if q := p + "." + x; has(q) {
			tg.imports(mod, a, paths)
			return q
		}
	}
	return ""
}

// PlantUseIsItsModulesOwn reads an alias in the module that writes it alone, so a set of the outer module's import was found and a function's was not
// (TestAUseIsReadInside); and PlantNearestUseWins takes the nearest of two in silence (there).
var PlantUseIsItsModulesOwn, PlantNearestUseWins bool

// imported are the paths the scopes of mod give an alias, the nearest first.
func (tg *Target) imported(mod, a string) (paths []string) {
	for _, m := range scopes(mod) {
		for _, f := range tg.Defs[m] {
			if f.Kind == "use" && f.Alias == a && !slices.Contains(paths, f.Name) {
				paths = append(paths, f.Name)
				if !PlantTwiceInOneScopeRefusesAll {
					break // two of one scope are that module's own fault, told where a program uses it (core's gluing), and not of every program beside it
				}
			}
		}
		if PlantUseIsItsModulesOwn {
			break
		}
	}
	return paths
}

// PlantTwiceInOneScopeRefusesAll refuses every program of a folder for one module's alias of two paths, as before (TestAnAliasOfTwoModulesIsItsModulesFault).
var PlantTwiceInOneScopeRefusesAll bool

// imports has mod import what its scopes give the alias a, kept as refused where that is two paths.
func (tg *Target) imports(mod, a string, paths []string) {
	if len(paths) > 1 && !PlantNearestUseWins {
		tg.refuse(mod+" "+a, fmt.Errorf("%s, written in %s, is given by two `use`s on its chain, of %s and of %s, so it would mean one silently: "+
			"give one of them another name, `use … as …` (theories.md §3.4)", core.ShowName(a), mod, paths[0], paths[1]))
	}
	if u := (core.Form{Kind: "use", Name: paths[0], Alias: a}); !hasUse(tg.Defs[mod], u) {
		tg.Defs[mod] = append(slices.Clip(tg.Defs[mod]), u)
	}
}

// closeUses gives each module the imports of the modules it is inside of that its definitions speak through. A declaration's are found as it is resolved.
func (tg *Target) closeUses() {
	for _, mod := range slices.Sorted(maps.Keys(tg.Defs)) {
		if mod == "" {
			continue
		}
		seen := map[string]bool{}
		word := func(n string) {
			a, _, dotted := strings.Cut(n, ".")
			if !dotted || seen[a] {
				return
			}
			seen[a] = true
			if paths := tg.imported(mod, a); len(paths) > 0 {
				tg.imports(mod, a, paths)
			}
		}
		var in func(t *core.Term, bound []string)
		in = func(t *core.Term, bound []string) {
			if t == nil {
				return
			}
			if a, _, _ := strings.Cut(t.Name, "."); t.Kind == core.KName && !slices.Contains(bound, a) {
				word(t.Name)
			}
			if t.Kind == core.KFn {
				bound = append(slices.Clip(bound), t.Params...)
			}
			for _, k := range t.Kids {
				in(k, bound)
			}
		}
		for _, f := range tg.Defs[mod] {
			in(f.Term, nil)
			if f.Sig == nil {
				continue
			}
			bound, sets := []string{core.ResultName}, append([]string{f.Sig.Result}, f.Sig.Results...)
			for _, p := range f.Sig.Params {
				bound, sets = append(bound, p.Name), append(sets, p.Type)
			}
			for _, s := range sets {
				for _, w := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(" (),", r) }) {
					word(w)
				}
			}
			in(f.Sig.Where, bound)
			in(f.Sig.Ensures, bound)
			for _, p := range f.Sig.Params {
				in(p.Arrow, bound)
			}
		}
	}
}

// refuse keeps why what is written at a place has two meanings, which refuses the load (ambiguity).
func (tg *Target) refuse(at string, why error) {
	if tg.ambiguous == nil {
		tg.ambiguous = map[string]error{}
	}
	tg.ambiguous[at] = why
}

// twoSymbols refuses a bare n in mod that is two symbols, naming both.
func twoSymbols(mod, n, q, second string) error {
	of := ""
	if moduleOf(second) == "" {
		of = "the target's own "
	}
	return fmt.Errorf("a bare %s in %s is given by two scopes on its chain, %s and %s%s, so it would mean one silently: write the one "+
		"meant by its path (theories.md §3.4, ADR 0218)", core.ShowName(n), mod, core.ShowName(q), of, core.ShowName(second))
}

// named is denotes for a declaration's name, where the target is loaded: a second symbol is kept, and the load refused of it (ambiguity).
func (tg *Target) named(mod, n string, has func(q string) bool) string {
	q, second := tg.denotes(scopes(mod), n, has)
	if second != "" && !strings.Contains(n, "~") { // the claim a declaration writes in place (`Shuffle~swap`), which no one spells: its declaration's own
		tg.refuse(mod+" "+n, twoSymbols(mod, n, q, second))
	}
	return q
}

// ambiguity is the first bare name kept as two symbols, in order, or nil.
func (tg *Target) ambiguity() error {
	if len(tg.ambiguous) == 0 {
		return nil
	}
	return tg.ambiguous[slices.Min(slices.Collect(maps.Keys(tg.ambiguous)))]
}

// setNamed is the set a name denotes in module mod, the name itself where none has it: a binder's, or no set, which its reader refuses.
func (tg *Target) setNamed(mod, n string) string {
	if q := tg.named(mod, n, tg.hasType); q != "" {
		return q
	}
	return n
}

// Named is what a bare n is in a definition of module mod, for core: a member of mod, where own says mod defines it, or, in a module of the target's,
// open to every fragment, of one enclosing it; "" where none has it and it is the language's or the root's. An enclosing module takes no word of the language.
func (tg *Target) Named(mod, n string, own, open bool) (string, error) {
	in := []string{mod}
	if open {
		in = scopes(mod)
	}
	q, second := tg.denotes(in, n, func(q string) bool {
		switch m := moduleOf(q); m {
		case "":
			return tg.Realizes(n)
		case mod:
			return own || tg.Members[m][n]
		default:
			return tg.Members[m][n] && !core.LanguageSignature[n]
		}
	})
	if second != "" {
		return "", twoSymbols(mod, n, q, second)
	}
	if q == n {
		return "", nil
	}
	return q, nil
}

func (tg *Target) hasType(n string) bool {
	_, host := tg.Types[n]
	_, former := tg.Formers[n] // a static function from sets (ADR 0220 item 4)
	_, alias := tg.Aliases[n]
	return host || former || alias
}

func (tg *Target) declares(n string) bool { return tg.Prims.Has(n) }

// resolveTypeNames resolves every type name a declaration writes, on the GLUED
// target: a type declared in one file or layer is named bare from another, and
// splitting a file changes nothing. It runs after the constants and before the
// aliases unfold, so that pass meets only qualified names.
//
// A LANGUAGE TYPE WORD IS NO MODULE'S: a host does not say what `int` means, as no binder binds a
// symbol of Σ_L (ADR 0159). Two modules' types of one name are two symbols (ADR 0218): what is
// refused is a bare use two scopes on its chain give, by denotes, where it is written.
func (tg *Target) resolveTypeNames() error {
	var owned []string
	for n := range tg.Types {
		owned = append(owned, n)
	}
	for n := range tg.Aliases {
		owned = append(owned, n)
	}
	sort.Strings(owned) // deterministic diagnostics
	for _, n := range owned {
		if mod, base := moduleOf(n), baseOf(n); mod != "" && langTypes[base] {
			return fmt.Errorf("type %s takes the language's own %s; a module type may not take a "+
				"name of the language (theories.md §3.4, ADR 0159)", n, base)
		}
	}
	resolve := func(mod string) func(string) string {
		return func(n string) string { return tg.setNamed(mod, n) }
	}
	for n, p := range tg.Prims.All() {
		r := bindStatic(p.Static, resolve(moduleOf(n)))
		for i, a := range p.Args {
			p.Args[i] = mapTypeNames(a, r)
		}
		for i, x := range p.Results {
			p.Results[i] = mapTypeNames(x, r)
		}
		if p.Result != "" {
			p.Result = mapTypeNames(p.Result, r)
		}
		// A bound names a type of the declaring module's scope, like a parameter.
		if len(p.Static) > 0 {
			st := append([]StaticParam(nil), p.Static...)
			for i := range st {
				if st[i].SubsetOf != "" {
					st[i].SubsetOf = resolve(moduleOf(n))(st[i].SubsetOf)
				}
			}
			p.Static = st
		}
		tg.SetPrim(n, p)
	}
	for n, ty := range tg.Aliases {
		tg.Aliases[n] = mapTypeNames(ty, resolve(moduleOf(n)))
	}
	return nil
}

// bindStatic is resolution under a declaration's static parameters: each binds
// its name in the declaration, so it is resolved before any module's type, as
// a λ's body sees its parameters first (spec/typevalues.md §4).
func bindStatic(static []StaticParam, r func(string) string) func(string) string {
	if len(static) == 0 {
		return r
	}
	return func(n string) string {
		for _, sp := range static {
			if sp.Name == n {
				return n
			}
		}
		return r(n)
	}
}
