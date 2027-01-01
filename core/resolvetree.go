package core

import (
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"reflect"
	"sort"
	"strings"
)

// RESOLUTION ON THE TREES (frontend-research step 3): the rule resolve applies to a term, applied to a declaration's tree,
// with one clause per binder of the trees where the term has one, the λ. The name rule itself is resolveName, shared, so
// it is stated once. Today it is compared with resolve's on every definition (CompareTreeResolution); it replaces it at the
// front end's switch.

// CompareTreeResolution has loadResolved resolve each definition's tree beside its term and record where the global names
// differ (TreeResolutionDiffs): what frontend-research's step 3 is held to before anything reads the trees.
var CompareTreeResolution bool

// PlantTreeParamsUnbound leaves a λ's parameters unbound on the tree, so one shadowing a definition resolves to it
// (TestResolutionOnTheTreesIsResolutionOnTheTerms).
var PlantTreeParamsUnbound bool

// PlantSetsAreCompared compares the value of a set as a definition is, and PlantMadeOfLiftedCounted counts what is made of a lifted λ beside it, both as before (TestResolutionOnTheTreesOfSetsAndLiftedFunctions).
var PlantSetsAreCompared, PlantMadeOfLiftedCounted bool

// TreeResolutionCompared counts the definitions compared, so a comparison of nothing shows itself.
var TreeResolutionCompared tally.N

// TreeResolutionDiffs are the definitions whose tree and term resolve to different global names, each with both.
var TreeResolutionDiffs []string

// treeGlobals is the multiset of global names e references, resolved in m: each name resolveName rewrites to a qualified
// one; bound names, projections and primitives are no global.
func (m *Module) treeGlobals(e any, mods []*Module) ([]string, error) {
	out, _, err := m.treeResolve(e, mods)
	return out, err
}

// treeResolve is treeGlobals with the line of the name its first refusal is at.
func (m *Module) treeResolve(e any, mods []*Module) ([]string, int, error) {
	var out []string
	var firstErr error
	errLine := 0
	var walk func(n any, bound map[string]bool)
	with := func(bound map[string]bool, names ...string) map[string]bool {
		inner := make(map[string]bool, len(bound)+len(names))
		for k := range bound {
			inner[k] = true
		}
		for _, n := range names {
			if n != "" && n != "_" {
				inner[n] = true
			}
		}
		return inner
	}
	patNames := func(p any) []string {
		var ns []string
		var pw func(x any)
		pw = func(x any) {
			switch x := x.(type) {
			case *PVar:
				ns = append(ns, x.Name)
			case *PTuple:
				ns = append(ns, x.Names...)
			case *Var:
				if !x.Tag {
					ns = append(ns, x.Name)
				}
			case *Apply:
				for _, a := range x.Args {
					pw(a)
				}
			case nil:
			default:
				reflectEach(x, pw)
			}
		}
		pw(p)
		return ns
	}
	walk = func(n any, bound map[string]bool) {
		if n == nil || firstErr != nil {
			return
		}
		if v := reflect.ValueOf(n); v.Kind() == reflect.Pointer && v.IsNil() {
			return
		}
		switch x := n.(type) {
		case *Var:
			name := x.Name
			if x.Tag {
				name = TagSym(name)
			}
			if bound[name] {
				return
			}
			r, err := m.resolveName(Name(name), bound, mods)
			if err != nil {
				firstErr, errLine = err, LineOf(x)
				return
			}
			if r.Kind == KName && r.Name != name {
				out = append(out, r.Name)
			}
		case *Apply:
			// e ∈ elems(t): D writes the membership (member.go), so ∈ is no name here
			if v, ok := x.Fn.(*Var); ok && (v.Name == "∈" || v.Name == "∉") && len(x.Args) == 2 {
				if s, ok := x.Args[1].(*Apply); ok && len(s.Args) == 1 {
					if f, ok := s.Fn.(*Var); ok && f.Name == "elems" {
						walk(x.Args[0], bound)
						walk(s, bound)
						return
					}
				}
			}
			if v, ok := x.Fn.(*Var); ok && v.Name == "⊆" { // of two sets, by their texts (D's condition)
				return
			}
			if v, ok := x.Fn.(*Var); ok && v.Name == WrittenName && len(x.Args) >= writtenNames { // of the names a text writes, those in scope (written.go)
				walk(x.Args[3], bound)
				walk(x.Args[4], bound)
				for i := writtenNames; i+1 < len(x.Args); i += 2 {
					if n, ok := x.Args[i+1].(*Var); ok && !bound[n.Name] {
						if _, err := m.resolveName(Name(n.Name), bound, mods); err != nil {
							continue
						}
					}
					walk(x.Args[i+1], bound)
				}
				return
			}
			reflectEach(n, func(k any) { walk(k, bound) })
		case *Lit, *Claim:
		case *The:
			walk(x.E, bound)
		case *Lam:
			if PlantTreeParamsUnbound {
				walk(x.Body, bound)
				return
			}
			walk(x.Body, with(bound, x.Params...))
		case *Let:
			b := bound
			for _, lb := range x.Binds {
				walk(lb.Value, b)
				b = with(b, patNames(lb.Pat)...)
			}
			walk(x.Body, b)
		case *TLet:
			b := bound
			for _, lb := range x.Binds {
				walk(lb.Value, b)
				b = with(b, patNames(lb.Pat)...)
			}
			walk(x.Body, b)
		case *Local:
			b := bound
			for _, lb := range x.Binds {
				walk(lb.Init, b)
				b = with(b, lb.Name)
			}
			walk(x.Body, b)
		case *TLocal:
			b := bound
			for _, lb := range x.Binds {
				walk(lb.Init, b)
				b = with(b, lb.Name)
			}
			walk(x.Body, b)
		case *Loop:
			for _, i := range x.Inits {
				walk(i, bound)
			}
			b := with(bound, x.Vars...)
			walk(x.Invariant, b)
			for _, a := range x.Arms {
				ab := b
				for _, p := range a.Pats {
					ab = with(ab, patNames(p)...)
				}
				walk(a.Guard, ab)
				walk(a.When, ab)
				walk(a.Body, ab)
			}
		case *Case:
			walk(x.Scrut, bound)
			for _, a := range x.Arms {
				walk(a.Body, with(bound, patNames(a.Pat)...))
			}
		case *TCase:
			walk(x.Scrut, bound)
			for _, a := range x.Arms {
				walk(a.Body, with(bound, patNames(a.Pat)...))
			}
		case *Monad:
			b := bound
			for i := 0; i+1 < len(x.Items); i += 2 {
				walk(x.Items[i+1], b)
				b = with(b, patNames(x.Items[i])...)
			}
			walk(x.Body, b)
		case *TMonad:
			b := bound
			for i := 0; i+1 < len(x.Items); i += 2 {
				walk(x.Items[i+1], b)
				b = with(b, patNames(x.Items[i])...)
			}
			walk(x.Body, b)
		default:
			reflectEach(n, func(k any) { walk(k, bound) })
		}
	}
	walk(e, map[string]bool{})
	sort.Strings(out)
	return out, errLine, firstErr
}

// refusalLine is the line definition n's refusal err is at, read off its tree: resolved by the same rule, the tree refuses
// at a node that has its line, and the line is given only where its refusal is err's own. 0 where n has no tree, its tree
// resolves, or refuses otherwise (PlantRefusalUnlined: always 0).
func (m *Module) refusalLine(n string, err error, mods []*Module) int {
	tree, ok := m.trees[n]
	if !ok || PlantRefusalUnlined {
		return 0
	}
	_, line, terr := m.treeResolve(tree, mods)
	if terr == nil || terr.Error() != err.Error() {
		return 0
	}
	return line
}

// PlantRefusalUnlined gives no refusal of resolution its line (refusalLine).
var PlantRefusalUnlined bool

// reflectEach calls f on each node directly under n: its fields holding nodes, and their slices.
func reflectEach(n any, f func(any)) {
	v := reflect.ValueOf(n)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	var each func(x reflect.Value)
	each = func(x reflect.Value) {
		switch x.Kind() {
		case reflect.Interface, reflect.Pointer:
			if !x.IsNil() {
				if x.Kind() == reflect.Pointer && x.Type().Elem().Kind() == reflect.Struct && x.Type().Elem() != reflect.TypeOf(Term{}) {
					f(x.Interface())
				} else if x.Kind() == reflect.Interface {
					f(x.Interface())
				}
			}
		case reflect.Slice:
			for i := 0; i < x.Len(); i++ {
				each(x.Index(i))
			}
		case reflect.Struct:
			if x.Type() == reflect.TypeOf(Pos{}) || x.Type() == reflect.TypeOf(Term{}) {
				return
			}
			f(x.Addr().Interface())
		}
	}
	for i := 0; i < v.NumField(); i++ {
		if fl := v.Type().Field(i); fl.IsExported() {
			each(v.Field(i))
		}
	}
}

// compareTree resolves definition n's tree beside its term and records where their global names differ: the term's are
// n's and its lifted λs' (n#λ…), a reference to a lifted λ being D's and no global of the tree's.
func (m *Module) compareTree(n string, mods []*Module) {
	// the value of a set is made of its parts' texts, whose names are looked up among sets and not among definitions: a tree's would be (judgeread-2027-01-01)
	if strings.Contains(n, "#") || m.ofSet[n] && !PlantSetsAreCompared {
		return
	}
	tree, ok := m.trees[n]
	if !ok {
		return
	}
	var fromTerm []string
	m.record = &fromTerm
	for _, k := range m.Order {
		// a lifted λ, and not what is made of one: `by#λ34#where` is its body again
		if k == n || strings.HasPrefix(k, n+"#λ") && (strings.Count(k[len(n):], "#") == 1 || PlantMadeOfLiftedCounted) {
			if _, err := m.resolve(m.Defs[k], map[string]bool{}, mods); err != nil {
				m.record = nil
				return
			}
		}
	}
	m.record = nil
	TreeResolutionCompared.Inc()
	fromTree, err := m.treeGlobals(tree, mods)
	// a pattern's constructor is the case's expansion's (step 4), a tag test D writes as c#tag, not resolution's: neither side
	// counts it, the tree's walk passing patterns by and the term's derived names (#) left out
	keep := func(xs []string) []string {
		var out []string
		for _, x := range xs {
			if !strings.Contains(x, "#") {
				out = append(out, x)
			}
		}
		sort.Strings(out)
		return out
	}
	a, b := keep(fromTerm), keep(fromTree)
	if err != nil || strings.Join(a, " ") != strings.Join(b, " ") {
		TreeResolutionDiffs = append(TreeResolutionDiffs, fmt.Sprintf("%s: term %v, tree %v, %v", qualify(m.Path, n), a, b, err))
	}
}
