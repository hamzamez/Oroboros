package eval

import (
	"errors"
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"math/big"
	"os"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// LEGALITY PER INSTANCE, REPRESENTATION PER SHAPE (factor-research.md, ir/factor.go). On a target whose functions are printed by
// shape (LLVM's), an entry is staged twice. First with every call of a definition inlined, its block's first mark carrying the
// call's arguments, and its legality decided whole (ir.Legal): no verdict is decided after that. Then each definition whose calls
// are all of one kind and whose arguments' facts lie in one class (the word, ADR 0151's rows) is staged once as a function at the
// hull of its calls' facts and taken through the passes alone (ir.KeepDefinition), and the entry is staged again calling it. A
// kept definition whose passes refuse under the hull is inlined again (P4, ADR 0102), and an entry whose second staging fails in
// any way is compiled as before: factoring never changes a verdict.

// keptDef is a definition kept as a function: its program function's name, and the kinds of the calls it takes.
type keptDef struct {
	name, kinds string
	types       []string // its parameters' sets, the hull of its calls' facts
	// resKinds and resLo, resHi are its results' kinds and the hull of their facts at its calls, believed at each call; "" where
	// a call's value is not of integers and truth values
	resKinds     string
	resLo, resHi []*big.Int
	// nodes are the applications its calls are: every instance of each was a call its hull holds
	nodes map[int]bool
	// added is what its representations' terms add to the program's count, counted once, at the first entry that calls it, and
	// said what its passes noted, said there
	added ir.Legality
	said  []string
}

// Factor says an entry is factored where its target prints functions; ORO_NOFACTOR says no.
var Factor = os.Getenv("ORO_NOFACTOR") == ""

// Factored counts, for a test, the entries staged again calling kept definitions, those that fell back, and the definitions kept.
var Factored struct{ Entries, FellBack, Kept tally.N }

// PlantShapeOneInstance stages a kept definition at its first call's facts, not the hull of its calls': a call whose facts are
// wider then reads a function decided under narrower ones (factor-research §5).
var PlantShapeOneInstance bool

// PlantShapeAnyCall calls a kept definition wherever its arguments' shapes are its calls', whatever the hull held of that call:
// a call whose value the hull does not hold, one in U where the hull is S's, reads a function decided under facts that are false
// of it (factor-research §2).
var PlantShapeAnyCall bool

// PlantPredicateKept calls a kept definition whose truth value its caller then chooses by: the case of a case a call
// materializes, the windows JSON tree's scan testing `space?`'s answer again (TestTheTreesScanIsOneSwitch).
var PlantPredicateKept bool

// PlantShapeOfOneCall keeps a definition called once: the caret's (examples/native/caret-win.oro) grow windows' module, 62 to 64 kB
// (TestADefinitionCalledOnceIsInlined), as TinyRetroPad's four helpers made its executable 512 bytes larger.
var PlantShapeOfOneCall bool

// PlantShapeNetOff keeps a definition whose passes refuse under the hull: the program is then refused where inlining accepts it
// (factor-research §5, P4).
var PlantShapeNetOff bool

// markArgs is a block's call's arguments as its first mark carries them: each a value ('v', an integer or a truth value by the IR's
// types) or a frozen table ('t', of integers by its type), its atom; "" where one is none of these, so the call is not one a kept
// function takes.
func (e *ev) markArgs(def string, as []Val) ([]ir.V, string) {
	sig := e.p.Sigs[def]
	if sig != nil && (len(sig.Params) != len(as) || len(sig.Tags) > 0 && sig.Tags[0] != nil) {
		return nil, ""
	}
	if d := e.p.Defs[def]; d == nil || d.Kind != core.KFn || len(d.Params) != len(as) {
		return nil, ""
	}
	var vs []ir.V
	kinds := ""
	for i, a := range as {
		if sig != nil && sig.Params[i].Arrow != nil {
			return nil, ""
		}
		switch w := a.(type) {
		case dyn: // an integer or a truth value, by the IR's types (ir.BlockCalls)
			if s := e.sorts[w.v]; s != "" && s != "int" && s != "bool" {
				return nil, ""
			}
			kinds += "v"
			vs = append(vs, e.name(w.v))
		case tab: // its elements' sort is the IR's to say (ir.BlockCalls)
			if w.live || w.strided || len(w.cols) != 1 {
				return nil, ""
			}
			if _, scalar := w.shape.(dyn); !scalar {
				return nil, ""
			}
			c, ok := w.cols[0].(dyn)
			if !ok || c.v < 0 {
				return nil, ""
			}
			kinds += "t"
			vs = append(vs, e.name(c.v))
		default:
			return nil, ""
		}
	}
	return vs, kinds
}

// keptCall is a call of a kept definition, where its arguments are of the kinds it takes: the call of its program function.
func (e *ev) keptCall(def string, as []Val) (Val, bool) {
	k, ok := e.prog.kept[def]
	if !ok || e.logic != nil || e.cur.closed || e.given_ || len(e.locks) > 0 { // a step is where its lock is
		return nil, false
	}
	if _, kinds := e.markArgs(def, as); kinds != k.kinds || !k.nodes[e.node] && !PlantShapeAnyCall {
		trace("factor: %s at node %d (kinds %q, %q): inlined", def, e.node, kinds, k.kinds)
		return nil, false
	}
	// A HOST'S CALL WHOSE SETS ARE DECIDED ALREADY (factor-research §2): what it owes was proven at each call with the definition
	// inlined, so nothing is owed here (e.owes), and its `ensure`, its results' hull, is believed
	p := e.tg.Prims.At(k.name)
	res := e.host(k.name, p, as)
	defer e.handOn()
	if e.cur.closed {
		return absent{}, true
	}
	v := e.reflect(p, res)
	e.ensures(k.name, p, as, v)
	return v, true
}

// keptName is the program function a definition is kept as.
func keptName(def string) string { return def + "#kept" }

// hulls are, of each definition its calls name, the sets a function of it is staged at: the hull of the facts of its calls of its
// most frequent shapes and sorts, each call's values in the word (one class, factor-research §2); a call whose values are not, or
// whose shape or sorts are another's, is no call of the function, and every instance of its application is inlined.
func hulls(tg *emit.Target, calls []ir.BlockCall) map[string]keptDef {
	every := map[string][]ir.BlockCall{}
	for _, c := range calls {
		every[c.Def] = append(every[c.Def], c)
	}
	dead := func(c ir.BlockCall) bool {
		for _, a := range c.Args {
			if a.Bottom {
				return true
			}
		}
		return false
	}
	// inWord says a call's values are each the word's: an integer bounded inside it, a truth value, a table of such integers
	inWord := func(c ir.BlockCall) bool {
		if c.Kinds == "" || len(c.Args) != len(c.Kinds) || len(c.Sorts) != len(c.Kinds) {
			return false
		}
		for j, a := range c.Args {
			if c.Sorts[j] == 'b' {
				continue
			}
			if a.Lo == nil || a.Hi == nil || !a.Lo.IsInt64() || !a.Hi.IsInt64() || !tg.Word.Contains(a.Lo, a.Hi) {
				return false
			}
		}
		return true
	}
	out := map[string]keptDef{}
	for def, cs := range every {
		// its calls in the word, by shape and sorts; the most frequent
		group := map[string][]ir.BlockCall{}
		for _, c := range cs {
			if !dead(c) && inWord(c) {
				group[c.Kinds+"|"+c.Sorts] = append(group[c.Kinds+"|"+c.Sorts], c)
			}
		}
		best := ""
		for k, g := range group {
			if best == "" || len(g) > len(group[best]) || len(g) == len(group[best]) && k < best {
				best = k
			}
		}
		// ONE SHAPE OF SEVERAL CALLS: a definition called once shares nothing, and kept it is only a call and its specialization lost
		if best == "" || len(group[best]) < 2 && !PlantShapeOfOneCall {
			continue
		}
		g := group[best]
		kinds, sorts := g[0].Kinds, g[0].Sorts
		lo := make([]*big.Int, len(kinds))
		hi := make([]*big.Int, len(kinds))
		for n, c := range g {
			if PlantShapeOneInstance && n > 0 {
				break
			}
			for j, a := range c.Args {
				if sorts[j] == 'b' {
					continue
				}
				if lo[j] == nil || a.Lo.Cmp(lo[j]) < 0 {
					lo[j] = a.Lo
				}
				if hi[j] == nil || a.Hi.Cmp(hi[j]) > 0 {
					hi[j] = a.Hi
				}
			}
		}
		var ts []string
		for j, k := range sorts {
			if k == 'b' {
				ts = append(ts, "bool")
				continue
			}
			r := fmt.Sprintf("int %s %s", lo[j], hi[j])
			if k == 't' {
				r = "array " + r
			}
			ts = append(ts, r)
		}
		k := keptDef{name: keptName(def), kinds: kinds, types: ts, nodes: map[int]bool{}}
		k.resKinds, k.resLo, k.resHi = resultHull(g)
		// ITS CALLS ARE THE APPLICATIONS EVERY LIVE INSTANCE OF WHICH THE HULL HOLDS: one an instance of which it does not (a value
		// past the word, another shape, a set the IR's types do not read, a value no fact bounds) calls no function decided under
		// it, and is inlined
		bad := map[int]bool{}
		for _, c := range cs {
			if c.Node != 0 && !dead(c) && (!inWord(c) || c.Kinds+"|"+c.Sorts != best || c.ChosenBy && !PlantPredicateKept) {
				bad[c.Node] = true
			}
		}
		for _, c := range g {
			if c.Node != 0 && !bad[c.Node] {
				k.nodes[c.Node] = true
			}
		}
		if k.resKinds != "" && len(k.nodes) > 0 {
			out[def] = k
		}
	}
	return out
}

// calleesFirst orders the definitions calls name so that each comes after every definition its body calls.
func calleesFirst(calls []ir.BlockCall) []string {
	edges := map[string]map[string]bool{}
	nodes := map[string]bool{}
	for _, c := range calls {
		nodes[c.Def] = true
		if c.In != "" {
			nodes[c.In] = true
			if edges[c.In] == nil {
				edges[c.In] = map[string]bool{}
			}
			edges[c.In][c.Def] = true
		}
	}
	var names []string
	for n := range nodes {
		names = append(names, n)
	}
	sort.Strings(names)
	seen := map[string]bool{}
	var out []string
	var visit func(n string)
	visit = func(n string) {
		if seen[n] {
			return
		}
		seen[n] = true
		var cs []string
		for c := range edges[n] {
			cs = append(cs, c)
		}
		sort.Strings(cs)
		for _, c := range cs {
			visit(c)
		}
		out = append(out, n)
	}
	for _, n := range names {
		visit(n)
	}
	return out
}

// keepDefs stages each definition of ks as a function at its hull, callees first, and takes it through the passes: what refuses
// there is inlined (P4). It answers the definitions kept.
// PlantSendsKept keeps a definition that sends as a function, as before: called twice, it had no text on windows (TestADefinitionThatSendsIsCalledTwice).
var PlantSendsKept bool

func (p *Program) keepDefs(ks map[string]keptDef, order []string, sigs []*core.Sig, small int) error {
	p.kept = map[string]keptDef{}
	for _, def := range order {
		k, ok := ks[def]
		if !ok {
			continue
		}
		// A KEPT FUNCTION IS ITS DEFINITION AT ITS HULL: another entry's of the same definition at the same sets is the same function,
		// made once; at other sets it is another, named by this program's count of them alone, so the text is a function of the
		// program
		key := def + "|" + strings.Join(k.types, "|") + "|" + k.kinds + "|" + k.resKinds + fmt.Sprint(k.resLo, k.resHi)
		if made, ok := p.keptMade[key]; ok {
			made.nodes = k.nodes
			p.kept[def] = made
			continue
		}
		if p.keptNames == nil {
			p.keptNames = map[string]bool{}
		}
		for n := 2; p.keptNames[k.name]; n++ {
			k.name = fmt.Sprintf("%s~%d", keptName(def), n)
		}
		p.keptNames[k.name] = true
		p.typesOf = map[string][]string{def: k.types}
		p.factored = true
		f, sig, err := p.Entry(def, k.name)
		p.factored = false
		p.typesOf = nil
		if err == nil && ir.OfAProcess(p.Target, f) && !PlantSendsKept {
			// WHAT A PROCESS DOES IS ITS OWN: its address, its sends and its receives are the scheduler's, one function's (ir/schedule.go), so a definition that has one is written out where it is called
			err = fmt.Errorf("%s sends, or asks its process's address", core.ShowName(def))
		}
		if err == nil {
			ir.KeepWritten(p.Target, f)
			ir.HoldNodes(f, p.proven)
			ir.SayAgain(p.Target, f, p.said, p.folded)
		}
		if err == nil {
			name := f.Name
			_, k.added, err = ir.KeepDefinition(p.Target, f, sig, sigs, small, func(n ir.Note) {
				if s := n.Say(name); s != "" {
					k.said = append(k.said, s)
				}
			})
		}
		trace("factor: %s at %v: %v", def, k.types, err)
		if err != nil {
			if PlantShapeNetOff || errors.As(err, new(*ir.Judged)) && !PlantJudgeOpens {
				return fmt.Errorf("%s kept at %v: %w", core.ShowName(def), k.types, err)
			}
			ir.ForgetDefinition(p.Target, k.name)
			continue
		}
		// what it answers is what a call's value is: integers and truth values, which a host's call reflects
		if pr := p.Target.Prims.At(k.name); !scalarResults(pr) {
			ir.ForgetDefinition(p.Target, k.name)
			continue
		}
		// ITS CALLS OWE NOTHING AND BELIEVE ITS RESULTS' HULL: both were proven where the program was decided inlined
		pr := p.Target.Prims.At(k.name)
		pr.Factored = true
		pr.Names, pr.Ensures = nil, nil
		for i := range k.types {
			pr.Names = append(pr.Names, fmt.Sprintf("x#%d", i))
		}
		for j, c := range k.resKinds {
			if c != 'i' || len(k.resKinds) != len(rsOf(pr)) || !k.resLo[j].IsInt64() || !k.resHi[j].IsInt64() {
				continue
			}
			r := core.Name(core.ResultName)
			if len(k.resKinds) > 1 {
				r = core.Name(core.ResultComponent(j))
			}
			for _, t := range []*core.Term{core.App(core.Name("<="), core.Int(k.resLo[j].Int64()), r), core.App(core.Name("<="), r, core.Int(k.resHi[j].Int64()))} {
				if pr.Ensures == nil {
					pr.Ensures = t
				} else {
					pr.Ensures = core.App(core.Name("if"), pr.Ensures, t, core.Bool(false))
				}
			}
		}
		p.Target.SetPrim(k.name, pr)
		p.kept[def] = k
		if p.keptMade == nil {
			p.keptMade = map[string]keptDef{}
		}
		p.keptMade[key] = k
		Factored.Kept.Inc()
	}
	return nil
}

func rsOf(pr emit.Prim) []string {
	if len(pr.Results) > 0 {
		return pr.Results
	}
	if pr.Result != "" {
		return []string{pr.Result}
	}
	return nil
}

// resultHull is the hull of a definition's calls' results, where every live call's are of one kind of integers and truth values.
func resultHull(cs []ir.BlockCall) (string, []*big.Int, []*big.Int) {
	kinds := ""
	var lo, hi []*big.Int
	for _, c := range cs {
		dead := false
		for _, a := range c.Args {
			dead = dead || a.Bottom
		}
		if dead {
			continue
		}
		if c.ResKinds == "" || kinds != "" && c.ResKinds != kinds {
			return "", nil, nil
		}
		if kinds == "" {
			kinds = c.ResKinds
			lo, hi = make([]*big.Int, len(kinds)), make([]*big.Int, len(kinds))
		}
		for j, a := range c.Res {
			if a.Bottom || kinds[j] != 'i' {
				continue
			}
			if a.Lo == nil || a.Hi == nil {
				return "", nil, nil
			}
			if lo[j] == nil || a.Lo.Cmp(lo[j]) < 0 {
				lo[j] = a.Lo
			}
			if hi[j] == nil || a.Hi.Cmp(hi[j]) > 0 {
				hi[j] = a.Hi
			}
		}
	}
	for j := range lo {
		if kinds[j] == 'i' && (lo[j] == nil || hi[j] == nil) {
			return "", nil, nil
		}
	}
	return kinds, lo, hi
}

func scalarResults(pr emit.Prim) bool {
	rs := pr.Results
	if len(rs) == 0 && pr.Result != "" {
		rs = []string{pr.Result}
	}
	for _, r := range rs {
		if s := sortIn(r); s != "int" && s != "bool" {
			return false
		}
	}
	return true
}

// forgetKept removes every kept function, of a compile begun again.
func (p *Program) forgetKept() {
	for _, k := range p.kept {
		ir.ForgetDefinition(p.Target, k.name)
	}
	for _, m := range p.keptBy {
		for _, k := range m {
			ir.ForgetDefinition(p.Target, k.name)
		}
	}
	p.kept, p.keptBy, p.keptMade = nil, nil, nil
}

// trace says what the factoring did, where ORO_FACTOR_TRACE asks.
func trace(format string, args ...any) {
	if os.Getenv("ORO_FACTOR_TRACE") != "" {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}

// markResults is a block's value as its last mark carries it: each atom an integer or a truth value, or none.
func (e *ev) markResults(v Val) ([]ir.V, string) {
	vs := []Val{v}
	if t, ok := v.(tup); ok {
		vs = t.vs
	}
	var out []ir.V
	kinds := ""
	for _, x := range vs {
		d, ok := x.(dyn)
		if !ok {
			return nil, ""
		}
		if s := e.sorts[d.v]; s != "" && s != "int" && s != "bool" {
			return nil, ""
		}
		kinds += "v"
		out = append(out, e.name(d.v))
	}
	return out, kinds
}

// decided says a claim made here was proven where the program was decided inlined (factor-research §2): staged again, the program
// computes the same values, so the claim holds, and is believed. PlantFactoredClaimsOwed owes it again.
func (e *ev) decided() bool { return e.prog.factored && !PlantFactoredClaimsOwed }

// PlantFactoredClaimsOwed owes every claim of the program staged again, on its facts with its definitions kept, which are wider:
// a claim proven through a relation the hull forgets is then not proven, and the program falls back to inlining.
var PlantFactoredClaimsOwed bool
