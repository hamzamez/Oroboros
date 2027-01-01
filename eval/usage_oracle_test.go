package eval

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// usageAgreement compares, for every parameter of every definition of every program that loads on Go, the spec's usage 𝒰 on
// the trees (core.UsageEnv, abstract.md §8.1: is the parameter used on every path that ends) with the evaluator's own walk
// (everyPath, with no arm staging proves dead). It answers the pairs that disagree, and how many it compared.
// With first it ends at the first program with a disagreement that is no handing on: a planted fault is seen by one.
func usageAgreement(t *testing.T, first bool) (disagree []string, params, programs int) {
	t.Helper()
	tg, err := emit.LoadTargetLayers("go", []string{filepath.Join("..", "targets")}, []string{filepath.Join("..", "lib")})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"../examples", "../lib", "../gauntlet/stdlib/acceptance"} {
		filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(p, ".oro") {
				return nil
			}
			src, _ := os.ReadFile(p)
			if core.IsFragment(string(src)) {
				return nil
			}
			forms, err := core.ReadModule(string(src), p, core.ModulePath(p, nil))
			if err != nil {
				return nil
			}
			tg.PrintAnew()
			r, err := core.LoadResolved(forms, core.SearchPath([]string{filepath.Dir(p), filepath.Join("..", "lib")}), tg)
			if err != nil {
				return nil // not a Go program, or one meant to be refused
			}
			decls, err := core.ReadProgram(string(src), "", filepath.Dir(p), "..")
			if err != nil {
				return nil
			}
			if _, err := tg.EnvResolved(r); err != nil { // which marks what is the logic's
				return nil
			}
			ev := New(tg, r)
			// a file may hold several modules: each definition its module's
			type mod struct {
				path  string
				defs  map[string]*core.Lam
				names []string
			}
			cur := &mod{defs: map[string]*core.Lam{}}
			mods := []*mod{cur}
			for _, d := range decls {
				switch d := d.(type) {
				case *core.ModuleDecl:
					cur = &mod{path: d.Path, defs: map[string]*core.Lam{}}
					mods = append(mods, cur)
				case *core.DefDecl:
					if l, ok := d.Value.(*core.Lam); ok && r.Logic[strings.TrimPrefix(cur.path+"."+d.Name, ".")] == "" { // the logic's is never run, so a parameter of one is no value to use (ADR 0230)
						cur.defs[d.Name] = l
						cur.names = append(cur.names, d.Name)
					}
				}
			}
			for _, m := range mods {
				u := &core.UsageEnv{Defs: m.defs}
				full := func(n string) string { return strings.TrimPrefix(m.path+"."+n, ".") }
				for _, n := range m.names { // a process that begins another of itself: what it hands that one is another's, and 𝒰, of what is inlined, is no recursion's
					if reaches(r.Defs, full(n), full(n), map[string]bool{}) {
						delete(m.defs, n)
					}
				}
				for _, n := range m.names {
					if m.defs[n] == nil {
						continue
					}
					q := full(n)
					if _, own := r.Defs[q+core.OwnSuffix]; own {
						q += core.OwnSuffix
					}
					d := r.Defs[q]
					if d == nil || d.Kind != core.KFn {
						continue
					}
					lam, ok := ev.rd.read(d).(Lam)
					if !ok || len(lam.Params) != len(m.defs[n].Params) {
						continue
					}
					for j, x := range m.defs[n].Params {
						if sig := r.Sigs[full(n)]; sig != nil && slices.Contains(core.FamilyAt(sig, emit.TypeNames), j) {
							continue // a set, said so or named as one by the header (num.numbers' S), which has no value to drop
						}
						if slices.Contains(m.defs[n].Borrows, x) || lentCell(m.defs[n].Claim, j) {
							continue // a cell lent: what it held is the caller's, asked where the cell is (cellOwes), and a body may write it unread
						}
						spec := u.ParamUsage(n, j).Relevant()
						walk := everyPath(lam.Body, j, nil, nil, nil)
						params++
						if spec != walk {
							note := ""
							if !spec && walk && handedOn(r.Defs, d.Closed(), 0, j) {
								note = ", handed on"
							}
							disagree = append(disagree, fmt.Sprintf("%s: %s parameter %d (%s): 𝒰 %v, the evaluator %v%s",
								p, q, j, m.defs[n].Params[j], spec, walk, note))
						}
					}
				}
			}
			programs++
			if first && slices.ContainsFunc(disagree, func(x string) bool { return !strings.HasSuffix(x, "handed on") }) {
				return filepath.SkipAll
			}
			return nil
		})
	}
	return disagree, params, programs
}

// lentCell is whether a header's parameter j is a cell lent, `x ∈ S inout`, whose set is `cell S`.
func lentCell(c *core.Claim, j int) bool {
	if c == nil || j >= len(c.Params) {
		return false
	}
	a, ok := c.Params[j].Set.(*core.Apply)
	if !ok {
		return false
	}
	f, ok := a.Fn.(*core.Var)
	return ok && f.Name == "cell"
}

// reaches is whether the definition from names to, itself or through others.
func reaches(defs map[string]*core.Term, from, to string, seen map[string]bool) bool {
	found := false
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil || found {
			return
		}
		if t.Kind == core.KName {
			n := t.Name
			if defs[n] == nil { // the module's own, by its interface or by its body
				n = strings.TrimSuffix(n, core.OwnSuffix)
			}
			if found = n == to; !found && !seen[n] {
				seen[n] = true
				found = reaches(defs, n, to, seen)
			}
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(defs[from])
	walk(defs[from+core.OwnSuffix])
	return found
}

// handedOn is whether a definition's parameter j is passed bare to a definition of the program somewhere in its body: there 𝒰
// reads the callee's use of it (abstract.md §8.1's handing on), and the evaluator counts the argument and checks the callee's
// own binder when the value arrives (bound, at β).
func handedOn(defs map[string]*core.Term, body *core.Term, depth, j int) bool {
	found := false
	var walk func(t *core.Term, d int)
	walk = func(t *core.Term, d int) {
		if t == nil || found {
			return
		}
		if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
			if c := defs[t.Kids[0].Name]; c != nil && c.Kind == core.KFn {
				for _, a := range t.Kids[1:] {
					if a.Kind == core.KBound && a.Depth == d && a.Index == j {
						found = true
						return
					}
				}
			}
		}
		for _, k := range t.Kids {
			if k.Kind == core.KFn {
				walk(k.Closed(), d+1)
			} else {
				walk(k, d)
			}
		}
	}
	walk(body, depth)
	return found
}

// THE EVALUATOR'S RELEVANCE IS 𝒰'S (ADR 0043, abstract.md §8.1; hamza, 2026-12-06, assessment-2026-12-06b §6): 𝒰 on the trees
// (core/usage.go) is the specification of "used on every path that ends", and the evaluator's walk (everyPath) is what the
// compiler that ships runs, refined by staging's dead arms (not asked here). On every parameter of every program of the corpus:
// where 𝒰 says used on every path, the walk must say so (else a correct program is refused), and where the parameter is not
// handed bare to a definition, the walk must say no more than 𝒰 (else a relevant value is dropped unseen). Where it is handed
// on, 𝒰 reads the callee's use and the evaluator checks the callee's binder when the value arrives, so the walk counting the
// argument is right. Until step 4c the reducer's inference was held to 𝒰 by TestRelevantUsageAgreesOnTheCorpus; this holds the
// evaluator to it. THE PLANTED FAULT counts one arm's use as every path's, and the walk says more than 𝒰 where nothing is
// handed on.
func TestTheEvaluatorsRelevanceIsUsages(t *testing.T) {
	check := func(first bool) (bad []string, n, programs int) {
		d, n, programs := usageAgreement(t, first)
		for _, x := range d {
			if !strings.HasSuffix(x, "handed on") {
				bad = append(bad, x)
			}
		}
		return bad, n, programs
	}
	bad, n, programs := check(false)
	t.Logf("%d parameters of %d programs compared", n, programs)
	for _, x := range bad {
		t.Error(x)
	}
	if programs < 40 || n < 400 {
		t.Fatalf("only %d programs and %d parameters: the walk found too little to test", programs, n)
	}
	if !planted.Due(t) {
		return
	}
	PlantFillIsALoop = true
	bad, _, _ = check(true)
	PlantFillIsALoop = false
	if len(bad) == 0 {
		t.Error("the filling loop read as a loop agrees too: no program's `var` is filled by its parameter")
	}
	PlantEveryPathOneArm = true
	defer func() { PlantEveryPathOneArm = false }()
	if bad, _, _ := check(true); len(bad) == 0 {
		t.Error("with one arm's use counted as every path's, nothing disagreed, so the test cannot see the walk")
	}
}
