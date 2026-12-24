package emit

// INSTANTIATION IS APPLICATION — spec/typevalues.md §5, ADR 0063.
//
// A declaration with static parameters is a function from sets,
//
//	(sig (AsType (E (subsets error))) ((err error)) (option E) …)
//	AsType ∈ Π(E ∈ 𝒫(⟦error⟧)). (⟦error⟧ → 1 + ⟦E⟧)
//
// and `(errors.AsType strconv.NumError)` is its application to a set, which the
// reducer reduces at compile time (δ) to the INSTANCE: the declaration with the
// substitution σ = [T̄/Ē] applied to its types and to its template's `%tᵢ`
// holes. An instance is identified applicatively — the declaration and its
// arguments — so its name, f#[T₁,…,Tₙ], determines it, and any reader of the
// name re-derives it (Instances): the IR's text names instances, and the
// printers rebuild them from the target's declarations alone (ADR 0038).
//
// The bound is membership: Tᵢ ∈ subsets(B) is ⟦Tᵢ⟧ ⊆ ⟦B⟧, the target's
// subsumption. Nothing after reduction learns that a declaration was
// polymorphic: an instance is an ordinary primitive (monomorphization).

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// InstanceName is f#[T₁,…,Tₙ]. The `#` keeps a program from writing it, as it
// does the raw call's name (retract.go), and makes the IR's text quote it.
func InstanceName(f string, args []string) string {
	return f + "#[" + strings.Join(args, ",") + "]"
}

// splitInstance inverts InstanceName.
func splitInstance(n string) (string, []string, bool) { return core.SplitInstance(n) }

// IsSet reports whether n denotes a set that step 1 makes a static value: a
// type the target declares (spec/typevalues.md §1).
func (tg *Target) IsSet(n string) bool {
	_, ok := tg.Types[n]
	return ok
}

// oneNamespace refuses a name a module declares both as a type and as a value
// (spec/typevalues.md §2): with types as static values a name denotes one thing.
// A companion module is no value; its path is written with `/`.
func (tg *Target) oneNamespace() error {
	var both []string
	for q := range tg.Types {
		_, prim := tg.Prims.Get(q)
		def := false
		for _, f := range tg.Defs[moduleOf(q)] {
			def = def || (f.Kind == "def" && f.Name == baseOf(q))
		}
		if prim || def {
			both = append(both, q)
		}
	}
	if len(both) == 0 {
		return nil
	}
	sort.Strings(both)
	return fmt.Errorf("%s is declared as a type and as a value in one module; a type is a value of the static "+
		"level, so a name denotes one thing. A struct literal is its type's introduction rule and is "+
		"declared in the type's companion module as `new` (spec/typevalues.md §2)", strings.Join(core.ShowNames(both), ", "))
}

// PlantBoundUnsubstituted reads a static parameter's bound as written, an earlier parameter's name a set of its own
// (TestABoundNamingAnEarlierParameterIsItsArgument).
var PlantBoundUnsubstituted bool

// PlantClaimUninstanced leaves a function's own sets as the declaration writes them, as before (TestAFunctionsSetsAreInstanced).
var PlantClaimUninstanced bool

// processTables is the module the compiler keeps a program's processes in: the scheduler alone names it, at any representation a value has, a table's among them,
// where a program's set at a static parameter is one the target declares.
const processTables = "proc/vec."

// Instantiate makes f's instance at args, registers it, and returns its name.
func (tg *Target) Instantiate(f string, args []string) (string, error) {
	p, ok := tg.Prims.Get(f)
	if !ok || len(p.Static) == 0 {
		return "", fmt.Errorf("%s takes no static parameters, so it is not applied to a set", core.ShowName(spelled(f)))
	}
	if len(args) != len(p.Static) {
		return "", fmt.Errorf("%s takes %d static argument%s, a set for each of %s; it is applied to %d",
			core.ShowName(spelled(f)), len(p.Static), plural(len(p.Static)), staticNames(p.Static), len(args))
	}
	name := InstanceName(f, args)
	if _, have := tg.Prims.Get(name); have {
		return name, nil
	}
	sigma := map[string]string{}
	ours := strings.HasPrefix(f, processTables) || strings.HasPrefix(f, "#raw:proc/vec:")
	for i, sp := range p.Static {
		a := args[i]
		if core.OptionElem(a) != "" && !ours {
			return "", fmt.Errorf("%s's static parameter %s is given %s, whose value is a tag and what is under it, no one value of the host's: give it a set the host has a type of",
				core.ShowName(spelled(f)), sp.Name, core.ShowSet(a))
		}
		if u := tg.unboundSet(a, nil); u != "" && !ours {
			return "", fmt.Errorf("%s's static parameter %s is given %s, which is not a set this target "+
				"declares (spec/typevalues.md §1)", core.ShowName(spelled(f)), sp.Name, core.ShowSet(a))
		}
		// THE BOUND IS MEMBERSHIP: ⟦a⟧ ∈ 𝒫(⟦B⟧) iff ⟦a⟧ ⊆ ⟦B⟧. The parameters are a TELESCOPE, Π(I). Π(T ∈ 𝒫(I)). …, so a
		// bound naming an earlier parameter is read under the arguments already given: `as(I, T ⊆ I)` at (Color, Gray) asks
		// Gray ⊆ Color. PlantBoundUnsubstituted reads the bound as written, a set named I.
		bound := sp.SubsetOf
		if !PlantBoundUnsubstituted {
			bound = mapTypeNames(bound, func(n string) string {
				if b, ok := sigma[n]; ok {
					return b
				}
				return n
			})
		}
		if bound == SharedSet {
			if !tg.IsShared(a) {
				return "", fmt.Errorf("%s applied to %s: its static parameter %s ⊆ Shared, what more than one goroutine may hold at once (ADR 0267), and nothing says it of %s",
					core.ShowName(spelled(f)), core.ShowSet(a), sp.Name, core.ShowSet(a))
			}
			bound = ""
		}
		in := a
		if _, _, ok := core.IntRangeBig(a); ok { // lo..hi ⊆ Int, or the set of what holds it, ⊆ B
			in = tg.ValueType(a)
		}
		if bound != "" && !ours && !tg.Subsumes(in, bound) {
			return "", fmt.Errorf("%s applied to %s: its static parameter %s ⊆ %s, and "+
				"%s is not a subset of %s — the target declares no `axiom %s ⊆ %s` (spec/typevalues.md §5)",
				core.ShowName(spelled(f)), core.ShowSet(a), sp.Name, core.ShowSet(bound), core.ShowSet(a),
				core.ShowSet(bound), core.ShowSet(a), core.ShowSet(bound))
		}
		sigma[sp.Name] = a
	}
	sub := func(ty string) string {
		return mapTypeNames(ty, func(n string) string {
			if a, ok := sigma[n]; ok {
				return a
			}
			return n
		})
	}
	q := p
	q.Name, q.Static = name, nil
	q.TypeArgs = append([]string(nil), args...)
	q.Args = mapEach(p.Args, sub)
	for i, a := range p.Args { // a function's own sets are instanced with it: `fn() (T)` was written in Go as a function of no result
		if c, ok := tg.Callbacks[strings.TrimPrefix(a, CallbackPrefix)]; ok && strings.HasPrefix(a, CallbackPrefix) && !PlantClaimUninstanced {
			ts, res := mapEach(c.Types, sub), sub(c.Result)
			if res == c.Result && slices.Equal(ts, c.Types) {
				continue
			}
			c.Types, c.Result = ts, res
			at := InstanceName(strings.TrimPrefix(a, CallbackPrefix), args)
			tg.Callbacks[at] = c
			q.Args[i] = CallbackPrefix + at
		}
	}
	q.Results = mapEach(p.Results, sub)
	if p.Result != "" {
		q.Result = sub(p.Result)
	}
	q.TypeImports = nil
	for i, a := range args {
		hole := fmt.Sprintf("%%t%d", i+1)
		spelled := strings.Contains(q.Form, hole)
		is := tg.held(a)
		if is == "" && ours { // LLVM's, the one layer whose template asks and that spells no table or map: each is an address
			is = "ptr"
		}
		q.Form = strings.ReplaceAll(q.Form, hole, is)
		// A TYPE'S IMPORT IS WHERE ITS SPELLING IS: the template that writes the set needs its package (`errors.AsType[${E}]`);
		// one Go infers it in does not, and an unused import is Go's refusal (`hkdf.Key(${h}, …)` at H = hash.Hash)
		if imp := hostPackage(a); spelled && imp != "" && imp != p.Import && !contains(q.TypeImports, imp) {
			q.TypeImports = append(q.TypeImports, imp)
		}
	}
	if strings.Contains(q.Form, "%t") {
		return "", fmt.Errorf("%s's template %q has a type hole beyond its %d static parameter%s",
			core.ShowName(spelled(f)), p.Form, len(p.Static), plural(len(p.Static)))
	}
	tg.SetPrim(name, q)
	tg.Names = append(tg.Names, name)
	sort.Strings(tg.Names)
	return name, nil
}

// Instances re-derives every instance the names name (ADR 0038: a printer reads
// the IR's text and the target's declarations, and an instance's name is all of
// its declaration that the text needs).
func (tg *Target) Instances(names []string) error {
	for _, n := range names {
		if _, have := tg.Prims.Get(n); have {
			continue
		}
		if ty, ok := strings.CutPrefix(n, HandedBack+":"); ok {
			tg.HandBack(ty)
			continue
		}
		if set, ok := strings.CutSuffix(n, itself); ok && tg.Objects[set] != nil {
			tg.Itself(set)
			continue
		}
		if f, _, ok := strings.Cut(n, objectMark); ok { // at each of its objects, F#object0#object1 (object.go)
			if err := tg.Instances([]string{f}); err != nil {
				return err
			}
			rest, _, _ := strings.Cut(n[len(f):], LendSuffix)
			for _, at := range strings.Split(rest, objectMark)[1:] {
				i, err := strconv.Atoi(at)
				p, have := tg.Prims.Get(f)
				if err != nil || !have || i >= len(p.Args) {
					return fmt.Errorf("%s is no operation at an object", n)
				}
				if f, err = tg.OverObject(f, p, i); err != nil {
					return err
				}
			}
			continue
		}
		if f, args, ok := splitInstance(n); ok {
			if _, err := tg.Instantiate(f, args); err != nil {
				return err
			}
		}
	}
	return nil
}

// HostPackage is hostPackage, for a printer spelling a type.
func HostPackage(q string) string { return hostPackage(q) }

// TypeNames are the names a canonical type has.
func TypeNames(ty string) []string {
	var out []string
	mapTypeNames(ty, func(n string) string {
		out = append(out, n)
		return n
	})
	return out
}

// hostPackage is the host package a type's module is: ι(p) = HOST ++ p
// (ADR 0025), so `go/strconv.NumError` is in `strconv`, and a root type or one
// of module `go` itself is in none.
func hostPackage(q string) string {
	mod := moduleOf(q)
	if i := strings.Index(mod, "/"); i >= 0 {
		return mod[i+1:]
	}
	return ""
}

func mapEach(xs []string, f func(string) string) []string {
	if xs == nil {
		return nil
	}
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

func staticNames(ps []StaticParam) string {
	var ns []string
	for _, p := range ps {
		ns = append(ns, p.Name)
	}
	return strings.Join(ns, ", ")
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
