package emit

import (
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// HOW THE VALUES OF A KIND END, AND HOW ONE IS HAD TWICE (ADR 0292). A target may say of a kind K of the host's objects
//
//	drop   {p ↦ v}  End(p)        {emp}             fn End(p ∈ K) () implicit where p ↦ _
//	dup    {p ↦ v}  q = Share(p)  {p ↦ v ∗ q ↦ v}   fn Share(p ∈ K) (q ∈ K) implicit ensure q == p && q ↦ _
//
// the maps K → I and K → K ⊗ K of linear logic. A kind with the first is affine and one with both a commutative comonoid, whose values a program uses as any other (Benton 1994): the compiler writes the maps where they are needed (ir/implicit.go).
// A kind with neither is linear, and its program writes its endings.
//
// `implicit` is the permission to write the call. It says nothing of what can be watched, which is `pure`'s to say.

// Ends is how a kind's values end and how one is had twice: the calls, "" where the kind has none.
type Ends struct{ Drop, Dup string }

type endsKey struct{}

// EndsOf is a kind's.
func (tg *Target) EndsOf(kind string) Ends { return tg.Implicit()[kind] }

// Implicit is every kind's, nil where the target says none.
func (tg *Target) Implicit() map[string]Ends {
	if v, ok := tg.Cache().Load(endsKey{}); ok {
		return v.(map[string]Ends)
	}
	var out map[string]Ends
	for n, p := range tg.Prims.All() {
		if !p.Implicit {
			continue
		}
		if out == nil {
			out = map[string]Ends{}
		}
		e := out[p.Args[0]]
		if p.Takes[0] {
			e.Drop = n
		} else {
			e.Dup = n
		}
		out[p.Args[0]] = e
	}
	tg.Cache().Store(endsKey{}, out)
	return out
}

// checkImplicit holds each declaration that says `implicit` to be one of the two maps, said by the module whose kind it is, and each kind to have one of each at most.
func (tg *Target) checkImplicit() error {
	var names []string
	for n, p := range tg.Prims.All() {
		if p.Implicit {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	drop, dup := map[string]string{}, map[string]string{}
	for _, n := range names {
		p, name := tg.Prims.At(n), core.ShowName(n)
		if len(p.Args) != 1 || !hostKind(p.Args[0]) {
			return fmt.Errorf("%s is `implicit`, and it is not of one host object alone: the compiler writes such a call with nothing but the value it ends, or has twice (ADR 0292)", name)
		}
		k, x := p.Args[0], core.Spell(p.Names[0])
		if rep := tg.KindRep(k); rep != "" && rep != "ptr" {
			return fmt.Errorf("%s is `implicit`, and a %s is a number of C's, of which no one number says there is none: its program writes its endings (ADR 0305)", name, core.ShowSet(k))
		}
		of := drop
		switch {
		case p.Takes[0] && len(p.Results) == 0 && p.Result == core.UnitType:
		case p.Takes[0]:
			return fmt.Errorf("%s is `implicit` and answers something: the compiler writes the call, and nobody would see it. Answer `()` (ADR 0292)", name)
		case len(p.Results) == 0 && p.Result == k && p.Gives(0) && isIt(p.Ensures):
			of = dup
			// the second owner is the answer, and the first is as it was: nothing of what was given is kept by the call
			back := map[string]bool{p.Names[0]: true}
			maps.Copy(back, p.Back)
			p.Back = back
			tg.SetPrim(n, p)
		default:
			return fmt.Errorf("%s is `implicit`, and it is neither how a %s ends, `(%s) () implicit where %s ↦ _`, nor how one is had twice, `(%s) (q) implicit ensure q == %s && q ↦ _` (ADR 0292)", name, core.ShowSet(k), x, x, x, x)
		}
		if m, _, _ := cutLast(k, "."); !strings.HasPrefix(n, m+".") && !PlantImplicitAnywhere {
			return fmt.Errorf("%s says how a %s ends or is had twice, and only the module that declares the set may: another's would change every program that uses it (ADR 0292)", name, core.ShowSet(k))
		}
		if was := of[k]; was != "" {
			return fmt.Errorf("%s and %s are both `implicit` for %s, and do the same: the compiler writes one, and which is not said (ADR 0292)", core.ShowName(was), name, core.ShowSet(k))
		}
		of[k] = n
	}
	for k, n := range dup {
		if drop[k] == "" {
			return fmt.Errorf("%s has a %s twice, and no `implicit` call ends one (ADR 0292)", core.ShowName(n), core.ShowSet(k))
		}
	}
	for _, n := range names { // whether one is none, which the compiler asks before it ends what may be
		if k := tg.Prims.At(n).Args[0]; drop[k] == n {
			tmpl, ok := tg.nicheForm(k)
			if null, is := tg.Prims.Get("llvm.is-null"); is {
				tmpl, ok = null.Form, true
			}
			if ok {
				if t := core.IsNullName(k); tg.Prims.At(t).Name == "" {
					tg.SetPrim(t, Prim{Name: t, Args: []string{k}, Result: "bool", Kind: "expr", Form: tmpl, Pure: true})
					tg.Names = append(tg.Names, t)
				}
			}
		}
	}
	return nil
}

// isIt is the claim q == p, `result == p`, of a call of one parameter.
func isIt(t *core.Term) bool {
	if t == nil || t.Kind != core.KApp || len(t.Kids) != 3 || t.Kids[0].Kind != core.KName || t.Kids[0].Name != "=" {
		return false
	}
	a, b := t.Kids[1], t.Kids[2]
	if a.Kind != core.KName || b.Kind != core.KName {
		return false
	}
	return a.Name == core.ResultName && b.Name != core.ResultName || b.Name == core.ResultName && a.Name != core.ResultName
}

func cutLast(s, sep string) (before, after string, ok bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}

// PlantImplicitAnywhere lets any module say how another's values end (TestHowAKindEndsIsItsModules).
var PlantImplicitAnywhere bool

// checkGivenHasMemory refuses `ensure r ↦ _` of an answer that is no one object: a C struct answered by value is copied into its leaves where the call returns, a number is itself, and nothing in either is owed back. The claim was
// taken and nobody kept it: an image never given back was a program accepted (PlantGivenOfAStruct).
func (tg *Target) checkGivenHasMemory() error {
	var said []string
	for n, p := range tg.Prims.All() {
		for _, j := range p.New {
			ty := p.Result
			if j >= 0 && j < len(p.Results) {
				ty = p.Results[j]
			}
			struck := false
			if j < 0 && p.StructRet { // the struct is in the caller's cell, the last of the call's outs
				ty = p.Args[len(p.Args)-1]
			}
			if core.IsCell(ty) {
				ty = core.CellElem(ty)
				struck = tg.Layouts[ty].Fields != nil
			}
			if (struck || strings.HasPrefix(ty, "int ") || ty == "bool") && !PlantGivenOfAStruct {
				what := "a value and no memory (a number that names a thing is of a kind, `set K = host \"i32\"`, ADR 0305)"
				if struck {
					what = "a C struct answered by value, whose parts are copied where the call returns (say it of the part that names the thing, `ensure r.id ↦ _`, ADR 0305)"
				}
				said = append(said, fmt.Sprintf("%s claims that what it answers is given, `ensure r ↦ _`, and %s is %s: nothing would hold the program to giving it back, so the claim is refused and not ignored (ADR 0191)", core.ShowName(n), core.ShowSet(ty), what))
			}
		}
	}
	if said == nil {
		return nil
	}
	sort.Strings(said)
	return fmt.Errorf("%s", said[0])
}

// PlantGivenOfAStruct takes the claim, as it was (TestAStructIsNotGiven).
var PlantGivenOfAStruct bool
