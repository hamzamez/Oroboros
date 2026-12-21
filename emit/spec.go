package emit

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
)

// THE TARGET'S SPECS (ADR 0200, core/spec.go): symbols of the logic that its declarations' claims are over.

// declareSpec records `spec f(x ∈ S, …) (R)`: a pure operation with no form, whose value nothing computes.
func (tg *Target) declareSpec(f *core.Term, mod, file string) error {
	if mod == "" || len(f.Kids) != 4 || f.Kids[1].Kind != core.KName {
		return fmt.Errorf("%s: a target's spec is a module's, `spec f(x ∈ S, …) (R)`, got %s", file, f)
	}
	p := Prim{Name: mod + "." + f.Kids[1].Name, Kind: "expr", Pure: true, Spec: true}
	for _, b := range f.Kids[2].Kids {
		ty := core.TypeTerm(b.Kids[1])
		if ty == "" {
			return fmt.Errorf("%s: in %s, %s is no set a spec can state", file, core.ShowName(p.Name), core.ShowTerm(b.Kids[1]))
		}
		p.Names = append(p.Names, b.Kids[0].Name)
		p.Args = append(p.Args, ty)
	}
	p.Result = core.TypeTerm(f.Kids[3])
	switch p.Result {
	case "":
		return fmt.Errorf("%s: %s is no set a spec can state", file, core.ShowTerm(f.Kids[3]))
	case "bool":
		p.SpecBool, p.Result = true, "int 0 1"
	}
	if _, dup := tg.Prims.Get(p.Name); dup {
		return fmt.Errorf("%s: %s is declared twice", file, p.Name)
	}
	tg.SetPrim(p.Name, p)
	tg.Names = append(tg.Names, p.Name)
	return nil
}

// Spec says whether q is a spec with no body, and whether it is in Bool.
func (tg *Target) Spec(q string) (bool, bool) {
	p, ok := tg.Prims.Get(q)
	return ok && p.Spec, ok && p.SpecBool
}

// PlantClaimWhereUnread assumes nothing of what a host gives a λ (TestAWindowProcedureReadsWhatItIsLent).
var PlantClaimWhereUnread bool

// Given is the claim's `where` of the λ's own parameters, or nil.
func (c CallbackSig) Given(params []string) *core.Term {
	if c.Where == nil || PlantClaimWhereUnread {
		return nil
	}
	sub := map[string]*core.Term{}
	for i, n := range c.Params {
		if i < len(params) {
			sub[n] = core.Name(params[i])
		}
	}
	return core.Rename2(c.Where, sub)
}

// PlantSpecNameBare leaves a spec's name in a declaration's claim as written, as a host `ensure` was read before: the
// claim is then over a name nothing else says (TestASpecIsTheLogics).
var PlantSpecNameBare bool

// readSpecs reads every declaration's claims over specs: each name its module's or its import's, each spec in Bool its
// equation. On the glued target, where another file's specs are there.
func (tg *Target) readSpecs() error {
	any := false
	for _, p := range tg.Prims.All() {
		any = any || p.Spec
	}
	if !any {
		return nil
	}
	uses := func(mod string) map[string]string {
		u := map[string]string{}
		for _, f := range tg.Defs[mod] {
			if f.Kind == "use" {
				a := f.Alias
				if a == "" {
					a = baseOfPath(f.Name)
				}
				u[a] = f.Name
			}
		}
		return u
	}
	read := func(t *core.Term, mod string, names []string) *core.Term {
		if t == nil {
			return nil
		}
		bound := map[string]bool{core.ResultName: true}
		for _, n := range names {
			bound[n] = true
		}
		if !PlantSpecNameBare {
			t = core.QualifySpecs(t, mod, uses(mod), bound, tg.Spec)
		}
		return core.SpecClaim(t, tg.Spec)
	}
	for n, p := range tg.Prims.All() {
		if p.Where == nil && p.Ensures == nil || p.Spec {
			continue
		}
		p.Where, p.Ensures = read(p.Where, moduleOf(n), p.Names), read(p.Ensures, moduleOf(n), p.Names)
		tg.SetPrim(n, p)
	}
	for q, c := range tg.Callbacks {
		if c.Where == nil {
			continue
		}
		c.Where = read(c.Where, c.Mod, c.Params)
		tg.Callbacks[q] = c
	}
	return nil
}

func baseOfPath(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' {
			return p[i+1:]
		}
	}
	return p
}

// PlantSizeWrong writes a struct's size one byte long (TestAWindowProcedureReadsWhatItIsLent).
var PlantSizeWrong bool

// sizeArgs is each size(r) its constant, the layout's size of the struct at r, a parameter or a result (ADR 0200).
func (tg *Target) sizeArgs(q Prim, args []CArg) error {
	for i, c := range args {
		if c.Kind != CSize {
			continue
		}
		set := core.CellElem(q.Args[c.I])
		if set == "" {
			set = q.Args[c.I]
		}
		k, _, ok := tg.CStruct(set)
		if !ok {
			return fmt.Errorf("size(%s) is a struct's size, and %s's set %s has no C layout", core.ShowName(nameAt(q.Names, c.I)), core.ShowName(nameAt(q.Names, c.I)), core.ShowSet(set))
		}
		f, err := tg.fold(k)
		if err != nil {
			return err
		}
		v := f.size
		if PlantSizeWrong {
			v++
		}
		args[i] = CArg{Kind: CConst, Val: v}
	}
	return nil
}

// ghosts are the parameters of q that a spec in its `where` is over: the claim's, which its C call need not pass (ADR
// 0200). Any other is passed, since a C call is a function of what it passes and of nothing else.
func ghosts(q Prim, spec func(string) (bool, bool)) map[int]bool {
	out := map[int]bool{}
	var walk func(t *core.Term, in bool)
	walk = func(t *core.Term, in bool) {
		if t == nil {
			return
		}
		if t.Kind == core.KName && in {
			for i, n := range q.Names {
				if n == t.Name && n != "" {
					out[i] = true
				}
			}
		}
		if t.Kind == core.KApp && t.Kids[0].Kind == core.KName {
			is, _ := spec(t.Kids[0].Name)
			in = in || is
		}
		for _, k := range t.Kids {
			walk(k, in)
		}
	}
	walk(q.Where, false)
	return out
}
