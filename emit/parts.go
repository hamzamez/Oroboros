package emit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// WHAT A C STRUCT OWNS (ADR 0305, ownership-research). A product owns what its parts own, own(S × T) = own(S) ∗ own(T), and a number owns nothing, so what is said of a struct is said of the parts that are of a kind:
//
//	fn LoadTexture(…) (t ∈ Texture) ensure t.id ↦ _        {emp}        t = f(…)   {t.id ↦ _}
//	fn UnloadTexture(t ∈ Texture) () where t.id ↦ _        {t.id ↦ _}   f(t)       {emp}
//
// The struct crosses the call in a cell, and its parts are values of their own on this side, each with one name. So each claim is a step beside the call, an identity that nothing is printed of but its name: what is
// read out of the cell is given by one, and what was written into it is taken by the other, after the call has had it.
//
//	f(&c);  k = given(read c.id)          store c.id, k;  f(c);  taken(k)
//
// Who asks what is given up, and what the compiler ends itself, sees a call more, as of a cell's own answer (givenout.go).

// StructPart is one such claim: the struct's name, the part's path, and whether the call takes it.
type StructPart struct {
	Of    string
	Path  []string
	Takes bool
	After bool // of a parameter's struct as the call leaves it, `t'.id ↦ _`
	When  When // the answers it is given under (givenwhen.go)
}

// PartStep is the name of the step of q's claim on a part.
func PartStep(q string, p StructPart) string {
	if _, raw := DeclaredName(q); !raw {
		q = RawName(q)
	}
	way := "given"
	if p.Takes {
		way = "taken"
	}
	return fmt.Sprintf("%s#%s:%s.%s", q, way, p.Of, strings.Join(p.Path, "."))
}

// GivenAnew says that name is the step that takes a part of a struct, and that the call it is of gives another in its place, `where t.id ↦ _ ensure t'.id ↦ _`.
func (tg *Target) GivenAnew(name string) bool {
	q, part, ok := strings.Cut(name, "#taken:")
	if ok {
		_, ok = tg.Prims.Get(q + "#given:" + part)
	}
	return ok
}

// CallOf is the call a step beside it is of, by the name it was declared under, and any other call by its own.
func CallOf(name string) string {
	if d, ok := DeclaredName(name); ok {
		name = d
	}
	name, _, _ = strings.Cut(name, "#given")
	name, _, _ = strings.Cut(name, "#taken")
	return name
}

// StructParts are the claims q makes of the struct at its argument i, each path with its step. What q gives is asked for by its name, or by its raw call's where the target took it apart (retract.go), as GivenOut is.
func (tg *Target) StructParts(q string, i int, takes bool) map[string]Prim {
	p, ok := tg.Prims.Get(q)
	if !ok && !takes && !PlantPartsOfTheRawAlone {
		p, ok = tg.Prims.Get(RawName(q))
	}
	if !ok || len(p.Parts) == 0 {
		return nil
	}
	out := map[string]Prim{}
	for _, c := range p.Parts {
		if c.Takes == takes && p.partArg(c) == i {
			out[strings.Join(c.Path, ".")] = tg.Prims.At(PartStep(q, c))
		}
	}
	return out
}

// KeepsPart says that p may keep leaf j of the C struct it is given at argument i: the struct is a copy, and what its parts name is not. It says it keeps none, `ensure t' ↦ _`, or takes the part.
func (tg *Target) KeepsPart(p Prim, i, j int) bool {
	if p.Pure || !containsInt(p.InStructs, i) || i >= len(p.Names) || p.Back[p.Names[i]] || PlantStructKeepsNothing {
		return false
	}
	_, rec, ok := tg.CStruct(core.CellElem(p.Args[i]))
	leaves := core.LeavesOf(rec)
	return ok && j < len(leaves) && !slices.ContainsFunc(p.Parts, func(c StructPart) bool {
		return c.Takes && c.Of == p.Names[i] && strings.Join(c.Path, ".") == leaves[j].PathOf()
	})
}

// PlantStructKeepsNothing takes a call for one that keeps nothing of what a struct it is given names (TestWhatACStructOwns).
var PlantStructKeepsNothing bool

// PlantPartsOfTheRawAlone hears what a call gives in a struct where the target did not take the call apart alone (TestWhatCreateProcessGivesIsClosed).
var PlantPartsOfTheRawAlone bool

// partArg is the argument the struct of a claim crosses in, or −1: the answer's is the caller's cell too, named as the answer is or as the cell given for it, and a struct the call writes in place is its parameter's, after the call.
func (p Prim) partArg(c StructPart) int {
	i := slices.Index(p.Names, c.Of)
	if i < 0 || slices.Contains(p.Outs, i) == (c.Takes || c.After) || c.After && !core.IsCell(p.Args[i]) {
		return -1
	}
	return i
}

// partSteps makes the steps, and refuses a claim that says nothing: of a part that is a number, or that is not there.
func (tg *Target) partSteps() error {
	var names []string
	for n, p := range tg.Prims.All() {
		if len(p.Parts) > 0 {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		for _, c := range p.Parts {
			x := core.Spell(c.Of)
			if c.Of == core.ResultName {
				x = "its answer"
			}
			said, i := strings.Join(c.Path, "."), p.partArg(c)
			if i < 0 {
				return fmt.Errorf("%s says %s.%s ↦ _, and %s is no C struct that it %s (ADR 0305)", core.ShowName(n), x, said, x, map[bool]string{true: "is given", false: "answers"}[c.Takes])
			}
			_, rec, ok := tg.CStruct(core.CellElem(p.Args[i]))
			kind := ""
			for _, l := range core.LeavesOf(rec) {
				if ok && l.PathOf() == said {
					if kind = l.Type; core.OptionElem(kind) != "" {
						kind = core.OptionElem(kind)
					}
				}
			}
			switch {
			case kind == "":
				return fmt.Errorf("%s says %s.%s ↦ _, and %s has no part of that name: a part is said by its path, `t.id`, and one that is itself a struct by each of its own", core.ShowName(n), x, said, x)
			case !tg.HandleKind(kind) && !PlantPartOfANumber:
				return fmt.Errorf("%s says %s.%s ↦ _, and it is %s, a value anyone may have and no name of a thing that is given back: say its set is a kind, `set K = host \"K_*\"` (ADR 0305)", core.ShowName(n), x, said, core.ShowSet(kind))
			}
			g := Prim{Name: PartStep(n, c), Args: []string{kind}, Names: []string{x + "." + said}, CellList: -1, Unwritten: map[string]bool{}}
			if c.Takes {
				g.Result, g.Kind, g.Form, g.Takes = core.UnitType, "stmt", "; given back", map[int]bool{0: true}
			} else {
				g.Result, g.Kind, g.Form, g.New = kind, "expr", "select i1 true, %1, %1", []int{-1}
				if err := p.under(&g, c.When); err != nil {
					return err
				}
			}
			tg.SetPrim(g.Name, g)
			tg.Names = append(tg.Names, g.Name)
		}
	}
	slices.Sort(tg.Names)
	return nil
}

// PlantPartOfANumber takes the claim of any part (TestWhatACStructOwns).
var PlantPartOfANumber bool
