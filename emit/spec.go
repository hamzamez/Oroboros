package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// THE TARGET'S SPECS (ADR 0200, core/spec.go): symbols of the logic that its declarations' claims are over.

// logicsSymbols takes each header with no body that no fragment defines, and that a claim of the target names, for a symbol of the logic.
func (tg *Target) logicsSymbols() error {
	var spoken map[string]bool // the names the target's claims are over, each by its last part
	speak := func(t *core.Term) {
		var walk func(t *core.Term)
		walk = func(t *core.Term) {
			if t == nil {
				return
			}
			if t.Kind == core.KName {
				spoken[t.Name[strings.LastIndex(t.Name, ".")+1:]] = true
			}
			for _, k := range t.Kids {
				walk(k)
			}
		}
		walk(t)
	}
	mods := make([]string, 0, len(tg.Defs))
	for path := range tg.Defs {
		mods = append(mods, path)
	}
	sort.Strings(mods)
	for _, path := range mods {
		defined := map[string]bool{}
		for _, f := range tg.Defs[path] {
			defined[f.Name] = defined[f.Name] || f.Kind == "def"
		}
		var left []core.Form
		took := map[string]bool{}
		for _, f := range tg.Defs[path] {
			if f.Kind != "sig" || defined[f.Name] || f.Sig == nil || f.Sig.Unstated || f.Sig.Ensures != nil || f.Sig.Written != nil {
				left = append(left, f)
				continue
			}
			if spoken == nil {
				spoken = map[string]bool{}
				for _, p := range tg.Prims.All() {
					speak(p.Where)
					speak(p.Ensures)
				}
				for _, c := range tg.Callbacks {
					speak(c.Where)
				}
				for _, fs := range tg.Defs {
					for _, g := range fs {
						if g.Kind == "sig" && g.Sig != nil {
							speak(g.Sig.Written)
							speak(g.Sig.Ensures)
						}
					}
				}
			}
			if !spoken[f.Name] && !tg.part { // what speaks of it may be left out of a part, and a refusal on one is asked of the whole
				left = append(left, f)
				continue
			}
			if took[f.Name] {
				continue
			}
			took[f.Name] = true
			p := Prim{Name: path + "." + f.Name, Kind: "expr", Pure: true, Spec: true, Result: f.Sig.Result}
			for _, q := range f.Sig.Params {
				p.Names, p.Args = append(p.Names, q.Name), append(p.Args, q.Type)
			}
			if p.Result == "bool" {
				p.SpecBool, p.Result = true, "int 0 1"
			}
			tg.SetPrim(p.Name, p)
			tg.Names = append(tg.Names, p.Name)
		}
		if len(took) > 0 {
			tg.Defs[path] = left
		}
	}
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
	defer func() { tg.definitions = nil }()
	for _, p := range tg.Prims.All() {
		any = any || p.Spec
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
			t = tg.claimNames(mod, t, bound)
		}
		if !any {
			return t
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
	if !PlantPromiseLoadsItsLibrary {
		tg.importsOfPromises()
	}
	return nil
}

// PlantPromiseTakesItsResultsLibrary drops an import a declaration's result is said by, once a promise speaks through it too (TestAClaimOnAResultThatMayFail).
var PlantPromiseTakesItsResultsLibrary bool

// importsOfPromises takes out of each module the imports that its promises alone speak through: the names are the library's own now (claimNames), and an import left would load the library, and prove it, in every program that uses the module, for a promise it says nothing of.
func (tg *Target) importsOfPromises() {
	speaks := map[string]bool{} // module and path, by an `ensure`
	owes := map[string]bool{}   // and by what is owed, which is asked in every program
	of := func(m map[string]bool, mod string, t *core.Term) {
		var walk func(t *core.Term)
		walk = func(t *core.Term) {
			if t == nil {
				return
			}
			if t.Kind == core.KName {
				if i := strings.LastIndex(t.Name, "."); i > 0 {
					m[mod+"\x00"+t.Name[:i]] = true
				}
			}
			for _, k := range t.Kids {
				walk(k)
			}
		}
		walk(t)
	}
	for n, p := range tg.Prims.All() {
		of(speaks, moduleOf(n), p.Ensures)
		of(owes, moduleOf(n), p.Where)
	}
	for _, c := range tg.Callbacks {
		of(owes, c.Mod, c.Where)
	}
	sets := map[string]string{} // each module's declared sets, where an import may be a set's
	for n, p := range tg.Prims.All() {
		sets[moduleOf(n)] += " " + strings.Join(append(append([]string{p.Result}, p.Results...), p.Args...), " ")
		if p.Retract != nil && !PlantPromiseTakesItsResultsLibrary { // `result.Result((), error)`, which a promise of `result.'ok` speaks of too
			in := p.RetractIn
			if in == "" {
				in = moduleOf(n)
			}
			aliases := map[string]bool{}
			of(aliases, "", p.Retract)
			for a := range aliases { // as it is written, by the import's alias
				sets[in] += " " + a[1:] + "."
			}
		}
	}
	for mod, fs := range tg.Defs {
		var kept []core.Form
		for _, f := range fs {
			if f.Kind == "use" && speaks[mod+"\x00"+f.Name] && !owes[mod+"\x00"+f.Name] && tg.Defs[f.Name] == nil {
				in := map[string]bool{}
				for _, g := range fs {
					of(in, "", g.Term)
					if g.Sig != nil {
						of(in, "", g.Sig.Written)
						for _, q := range g.Sig.Params {
							sets[mod] += " " + q.Type
						}
						sets[mod] += " " + g.Sig.Result
					}
				}
				if !in["\x00"+f.Alias] && !strings.Contains(sets[mod], " "+f.Alias+".") && !strings.Contains(sets[mod], " "+f.Name+".") {
					continue
				}
			}
			kept = append(kept, f)
		}
		if len(kept) == 0 {
			delete(tg.Defs, mod)
		} else if len(kept) < len(fs) {
			tg.Defs[mod] = kept
		}
	}
}

// PlantPromiseLoadsItsLibrary keeps the import a promise alone speaks through (TestAHostsPromiseIsOfALibrarysFunction).
var PlantPromiseLoadsItsLibrary bool

// defined are the definitions of the target's modules, `m.f`, while its claims are read.
func (tg *Target) defined() map[string]bool {
	if tg.definitions == nil {
		tg.definitions = map[string]bool{}
		for m, fs := range tg.Defs {
			for _, f := range fs {
				if f.Kind == "def" && m != "" {
					tg.definitions[m+"."+f.Name] = true
				}
			}
		}
	}
	return tg.definitions
}

// PlantClaimNamesNoDefinition leaves a target's own function in a host declaration's claim as it is written, a name nothing binds (TestAUseIsReadInside).
var PlantClaimNamesNoDefinition bool

// claimNames is a claim written in mod with each name of a spec its symbol, and each `a.f` through mod's import a of a library its path's, which is what the program calls it by.
//
// A PROMISE IS OF THE PROGRAM'S OWN SYMBOLS (nearbits-2026-12-22). What `r == digits.weight(64, x)` says is of use to a claim that says weight, and a program with such a claim has loaded the library that defines it; in any other the conjunct says
// nothing the program can ask, and is not believed or missed (eval's holds takes a conjunction apart). So a declaration may promise a library's function of what its host answers, and a program that does not speak of it pays nothing. Left as it was written, the
// name was one nothing else says, in every program, and the promise was lost without a word (PlantLibraryNameAsWritten).
func (tg *Target) claimNames(mod string, t *core.Term, bound map[string]bool) *core.Term {
	if t.Kind == core.KName {
		if a, _, _ := strings.Cut(t.Name, "."); bound[t.Name] || bound[a] { // a field of what is bound
			return t
		}
		q := tg.named(mod, t.Name, func(q string) bool { is, _ := tg.Spec(q); return is || tg.defined()[q] && !PlantClaimNamesNoDefinition })
		if q == "" && strings.Contains(t.Name, ".") && !PlantLibraryNameAsWritten {
			q = tg.through(mod, t.Name, func(q string) bool {
				return !tg.declares(q) && (tg.Defs[moduleOf(q)] == nil || !PlantClaimNamesNoDefinition)
			})
		}
		if q == "" {
			return t
		}
		return core.Name(q)
	}
	if len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = tg.claimNames(mod, k, bound)
	}
	return &out
}

// PlantLibraryNameAsWritten leaves a library's name in a declaration's claim as its module's import spells it (TestAHostsPromiseIsOfALibrarysFunction).
var PlantLibraryNameAsWritten bool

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
