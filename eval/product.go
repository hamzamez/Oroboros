package eval

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A HOST'S PRODUCT IS WRITTEN AS A RECORD (ADR 0285). `repr D record` says of a host's set D that it is a product of members, some of which may be absent: the dictionaries of the web's standards,
// `RequestInit`. Its elements are made by D's own `new`, of the members it must have, and by a `set_l` for each other, so a record { l : e, … } where a D is wanted names one of them and is
// that: `x = D.new(…); D.set_l(x, e); …; x`. Nothing is new in the call it is given to, and nothing of the host is said twice.

// PlantRecordNoProduct puts no object for a record where a host's product is wanted, as before (TestARecordIsAHostsProduct).
var PlantRecordNoProduct bool

// asProduct is an argument at a set, a record made the host's product where that is one, or 'some of it; any other as it is.
func (e *ev) asProduct(v Val, ty string) (Val, bool) {
	if len(e.tg.Products) == 0 || e.logic != nil || PlantRecordNoProduct {
		return v, false
	}
	d := ty
	if !e.tg.Products[d] {
		if d = core.OptionElem(ty); d == "" || !e.tg.Products[d] {
			if d = core.ArrayElem(ty); d == "" || !e.tg.Products[d] {
				return v, false
			}
			g, ok := e.read(v).(graph) // a table of them, each written
			if !ok {
				return v, false
			}
			vs := make([]Val, len(g.vs))
			for i, x := range g.vs {
				vs[i], _ = e.asProduct(x, d)
			}
			return graph{vs: vs}, true
		}
	}
	switch r := e.read(v).(type) {
	case rec:
		return e.product(r, d), true
	case tup:
		if len(r.vs) == 0 && r.variantOf(e) == "" { // record { }: none of them
			return e.product(rec{}, d), true
		}
	}
	return v, false
}

func (e *ev) product(r rec, d string) Val {
	comp := e.tg.CompanionOf(d)
	fn := func(n string) Val {
		if e.p.Defs[n] != nil {
			return e.global(n)
		}
		return glob{n}
	}
	declared := func(n string) (emit.Prim, bool) {
		if p, ok := e.tg.Prims.Get(emit.RawName(n)); ok {
			return p, true
		}
		return e.tg.Prims.Get(n)
	}
	var p emit.Prim
	makes, ok := "", false
	for _, n := range []string{"new", "zero", "ref"} { // Go's structs of options are made with nothing in them, and each field set
		if makes = comp + "." + n; !ok {
			if p, ok = declared(makes); ok {
				break
			}
		}
	}
	if !ok {
		e.refuse("a record is given as %s, which has no `new`", core.ShowSet(d))
	}
	taken := map[string]bool{}
	args := make([]Val, len(p.Args))
	for i := range p.Args {
		l := ""
		if i < len(p.Names) {
			l = p.Names[i]
		}
		k := slices.Index(r.labels, l)
		if k < 0 {
			e.refuse("a record with no %s is given as %s, which must have one", core.Spell(l), core.ShowSet(d))
		}
		args[i], taken[l] = r.vs[k], true
	}
	said := map[string]string{}
	for i, l := range p.Names {
		said[inArgument(i, makes)] = "in " + core.Spell(l) + " of " + core.ShowSet(d)
	}
	var x Val
	e.asMember(func() { x = e.apply(fn(makes), args) }, said)
	for k, l := range r.labels {
		if taken[l] {
			continue
		}
		ways := e.setters(comp, l)
		if len(ways) == 0 {
			e.refuse("a record with %s is given as %s, which has no such member%s", core.Spell(l), core.ShowSet(d), e.membersSaid(comp, p.Names))
		}
		done := false
		for _, w := range ways { // a member of several sets has a way in for each, all of one text: the first whose set the value is in
			if len(ways) == 1 || e.accepts(func() { e.apply(fn(w), []Val{x, r.vs[k]}) }) {
				done = true
				e.asMember(func() {
					y := e.apply(fn(w), []Val{x, r.vs[k]})
					if p, ok := declared(w); ok && p.Result == d { // it answers what it was given, the member set
						x = y
					}
				}, map[string]string{inArgument(1, w): "in " + core.Spell(l) + " of " + core.ShowSet(d)})
				break
			}
		}
		if !done {
			var sets []string
			for _, w := range ways {
				if p, ok := declared(w); ok && len(p.Args) == 2 {
					sets = append(sets, core.ShowSet(p.Args[1]))
				}
			}
			e.refuse("%s of %s is %s, and what may be there is one of %s", core.Spell(l), core.ShowSet(d), e.setOfVal(r.vs[k]), strings.Join(sets, ", "))
		}
	}
	return x
}

const setPrefix = "set_"

func inArgument(i int, f string) string {
	return fmt.Sprintf("in argument %d of %s", i+1, core.ShowName(f))
}

// setters are the declarations that write the member l, `set_l` before any `set_l_T`, or a field's `setL`.
func (e *ev) setters(comp, l string) []string {
	var out []string
	for _, n := range e.tg.Within(comp) {
		if written(comp, n) == "set"+l {
			return []string{n}
		}
		if s, ok := strings.CutPrefix(written(comp, n), setPrefix); ok && (s == written("", l) || strings.HasPrefix(s, written("", l)+"_")) {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	if len(out) > 0 && written(comp, out[0]) != setPrefix+written("", l) {
		return nil // set_key_ops writes key_ops, and there is no member key
	}
	return out
}

// membersSaid is what members a record given as comp may have, those its maker takes and those it writes after: all of them, or a dozen and how many more.
func (e *ev) membersSaid(comp string, made []string) string {
	seen := map[string]bool{}
	for _, l := range made {
		seen[core.Spell(l)] = true
	}
	for _, l := range e.tg.MembersOf(comp) {
		seen[l] = true
	}
	if len(seen) == 0 {
		return ""
	}
	all := make([]string, 0, len(seen))
	for l := range seen {
		all = append(all, l)
	}
	sort.Strings(all)
	if len(all) > 12 {
		return fmt.Sprintf(": it has %s and %d more, in %s", strings.Join(all[:12], ", "), len(all)-12, core.ShowName(comp))
	}
	return ": it has " + strings.Join(all, ", ")
}

// written is a name of the module comp as a program writes it.
func written(comp, n string) string {
	return strings.ReplaceAll(strings.TrimPrefix(n, comp+"."), "-", "_")
}

// asMember runs what gives a member its value, and a refusal of the value names the member, not the function that writes it, which the program does not.
func (e *ev) asMember(f func(), said map[string]string) {
	defer func() {
		x := recover()
		if r, ok := x.(refusal); ok {
			for from, to := range said {
				r.msg = strings.Replace(r.msg, from, to, 1)
			}
			panic(r)
		}
		if x != nil {
			panic(x)
		}
	}()
	f()
}

// accepts runs a part of a program and takes it back, and says whether it was refused.
func (e *ev) accepts(f func()) (ok bool) {
	was, store, stmts, closed, led := *e, copyStore(e.store), len(e.cur.Stmts), e.cur.closed, e.prog.led.at()
	e.all = nil
	defer func() {
		x := recover()
		switch x.(type) {
		case nil, refusal, ir.Refused:
		default:
			panic(x)
		}
		nloc := e.nloc
		e.prog.led.back(led)
		*e = was
		e.nloc, e.store = nloc, store
		e.cur.Stmts, e.cur.closed = e.cur.Stmts[:stmts], closed
		ok = x == nil
	}()
	f()
	return true
}
