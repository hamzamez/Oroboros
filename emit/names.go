package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A NAME INSIDE A MODULE IS RESOLVED LEXICALLY — theories.md §3.4, decided by
// ADR 0021 (item 2: "names resolve lexically; type names are resolved like term
// names") and built for target files by names-2026-09-25. Until then a type in a
// signature was taken verbatim, so `NumError` inside `go/strconv` had to be
// written `go/strconv.NumError`, and a constant resolved one way and a type
// another.
//
// THE SCOPES ARE THE PATH'S PREFIXES. A name used in module `p` is `p.N`, then
// the same in each enclosing module, then bare. Enclosing is read off the path,
// never off the nesting, so `(module m (module T …))` and `(module m/T …)` —
// one target by concatenation (target-files.md §1a) — resolve alike.

// scopes is a module path followed by each of its enclosing paths, ending at the
// root, "".
func scopes(mod string) []string {
	out := []string{mod}
	for mod != "" {
		if i := strings.LastIndex(mod, "/"); i >= 0 {
			mod = mod[:i]
		} else {
			mod = ""
		}
		out = append(out, mod)
	}
	return out
}

// resolveIn is the one resolution rule: a qualified name as written, a bare one in the scope that declares
// it, and a bare one two scopes on its chain declare refused (ADR 0218, theories.md §3.4 item 4): it is
// recorded here and the load refuses it naming both (ambiguity). This is the weakest rule under which
// adding a declaration never silently rebinds a use: it may make a use ambiguous, never move it.
func (tg *Target) resolveIn(mod, n string, has func(string) bool) (string, bool) {
	q, ok := resolveIn(mod, n, has)
	if !ok || strings.Contains(n, ".") || core.PlantNearestWins {
		return q, ok
	}
	if strings.Contains(n, "~") { // the claim a declaration writes in place (`Shuffle~swap`), which no one spells: its declaration's own
		return q, ok
	}
	far := false
	for _, s := range scopes(mod) {
		q2 := qualify(s, n)
		if q2 == q {
			far = true
			continue
		}
		if far && has(q2) {
			if tg.ambiguous == nil {
				tg.ambiguous = map[string]string{}
			}
			tg.ambiguous[mod+" "+n] = fmt.Sprintf("a bare %s in %s is declared by two scopes on its chain, %s "+
				"and %s, so it would mean one silently: write the one meant by its path (theories.md §3.4, ADR 0218)",
				n, mod, q, q2)
			break
		}
	}
	return q, ok
}

// ambiguity is the first ambiguous use recorded, in order, or nil.
func (tg *Target) ambiguity() error {
	if len(tg.ambiguous) == 0 {
		return nil
	}
	keys := make([]string, 0, len(tg.ambiguous))
	for k := range tg.ambiguous {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return fmt.Errorf("%s", tg.ambiguous[keys[0]])
}

// resolveIn is nearest-wins on the path's scopes: a qualified name as written, a bare one in the
// innermost scope that declares it. It reports whether any scope did. The loader calls it through
// Target.resolveIn, which refuses a use two scopes declare.
func resolveIn(mod, n string, has func(string) bool) (string, bool) {
	if strings.Contains(n, ".") {
		return n, has(n)
	}
	for _, s := range scopes(mod) {
		if q := qualify(s, n); has(q) {
			return q, true
		}
	}
	return n, false
}

func (tg *Target) hasType(n string) bool {
	if _, ok := tg.Types[n]; ok {
		return true
	}
	if _, ok := tg.Formers[n]; ok { // a former, a static function from sets (ADR 0220 item 4)
		return true
	}
	_, ok := tg.Aliases[n]
	return ok
}

// resolveTypeNames resolves every type name a declaration writes, on the GLUED
// target: a type declared in one file or layer is named bare from another, and
// splitting a file changes nothing. It runs after the constants and before the
// aliases unfold, so that pass meets only qualified names.
//
// A LANGUAGE TYPE WORD IS NO MODULE'S: a host does not say what `int` means, as no binder binds a
// symbol of Σ_L (ADR 0159). Two modules' types of one name are two symbols (ADR 0218): what is
// refused is a bare use two scopes on its chain declare, by resolveIn, where it is written.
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
		return func(m string) string {
			q, ok := tg.resolveIn(mod, m, tg.hasType)
			if !ok {
				// a host type named through a `use`, as an alias is (alias.go)
				if k, ok := tg.throughUse(mod, m, func(k string) bool { _, h := tg.Types[k]; return h }); ok {
					return k
				}
			}
			return q
		}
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

// ResolveTypeIn is the set a name denotes in module mod, by the one rule every
// set's name follows (ADR 0073): in mod or an enclosing scope, else through a
// `use`, an alias's or a host type's alike. A callback claim's parameters are
// written in its module (ADR 0146: `windef.HWND` in windows/winuser).
func (tg *Target) ResolveTypeIn(mod, n string) string {
	if q, ok := tg.resolveIn(mod, n, tg.hasType); ok {
		return q
	}
	if k, ok := tg.throughUse(mod, n, func(k string) bool {
		_, a := tg.Aliases[k]
		_, h := tg.Types[k]
		return a || h
	}); ok {
		return k
	}
	return n
}
