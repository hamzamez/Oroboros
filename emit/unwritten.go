package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A TABLE A HOST CALL IS GIVEN MAY BE WRITTEN (ADR 0191 item 2, window-research.md
// §2). A host call is a triple {P} r = f(x̄) {Q} over memory, and a declaration
// that says nothing of a parameter's table says the weakest one: the call may
// write it. What may stand there is a buffer, or a table made for the call; a
// frozen table another name shares may not, since that name would see the write.
// So a claim forgotten is a refusal, where it was a wrong answer: `io.ReadFull`
// declared without `linear` left a[0] 97 in a table the program never writes.
//
// The claim that it does not is `ensure x' == x`, x after the call as before it,
// the diagonal (ADR 0186) under ADR 0140's prime; believed as every host `ensure`
// is, and stated once where a law is:
//
//   - a method's claim is its interface's: `axiom X ⊆ io.Writer` makes X's Write
//     io.Writer's, so io.Writer's claim is X's (inheritUnwritten);
//   - a variadic's list, gathered at the call, is a table made for it (madeHere).

// takeUnwritten reads the claims x' == x off p's `ensure`, which the refinement
// layer has no reading of: each is Unwritten, and the rest stays.
func takeUnwritten(p *Prim, path string) error {
	if p.Ensures == nil {
		return nil
	}
	var rest []*core.Term
	claimed := false
	type underWhen struct {
		c    *core.Term
		when When
	}
	var said []underWhen
	for _, c := range conjuncts(p.Ensures) {
		when, claims, err := p.whenGiven(c)
		if err != nil {
			return fmt.Errorf("%s: %s: %w", path, core.ShowName(p.Name), err)
		}
		for _, c := range claims {
			said = append(said, underWhen{c, when})
		}
	}
	for _, u := range said {
		c := u.c
		if x, at, holds, ok := core.GivenPart(c); ok {
			x, after := strings.CutSuffix(x, "'")
			if holds != "" {
				return fmt.Errorf("%s: %s: of a part of a struct is said that it is new, `%s.%s ↦ _`, and nothing else (ADR 0305)", path, core.ShowName(p.Name), core.Spell(x), strings.Join(at, "."))
			}
			p.Parts, claimed = append(p.Parts, StructPart{Of: x, Path: at, After: after, When: u.when}), true
			continue
		}
		if _, holds, ok := core.Given(c); ok {
			if i := p.outNamed(c.Kids[1]); i >= 0 {
				claimed = true
				if p.OutNew == nil {
					p.OutNew = map[int][]string{}
				}
				if u.when != nil {
					if p.OutWhen == nil {
						p.OutWhen = map[int]When{}
					}
					p.OutWhen[i] = u.when
				}
				if p.OutNew[i] = append([]string{}, p.OutNew[i]...); holds != "" {
					p.OutNew[i] = append(p.OutNew[i], holds)
				}
				continue
			}
			at, err := p.givenResult(c.Kids[1])
			if err == errBack && holds != "" {
				err = fmt.Errorf("claims %s ↦ %s, and %s is a parameter: what holds something is new, a result (ADR 0292)", core.ShowTerm(c.Kids[1]), core.Spell(holds), core.ShowTerm(c.Kids[1]))
			}
			if err == errBack {
				claimed = true
				continue
			}
			if err != nil {
				return fmt.Errorf("%s: %s: %w", path, core.ShowName(p.Name), err)
			}
			p.New = append(append([]int(nil), p.New...), at)
			if holds != "" {
				if err := p.holding(holds, at); err != nil {
					return fmt.Errorf("%s: %s: %w", path, core.ShowName(p.Name), err)
				}
			}
			continue
		}
		x, ok := unwrittenClaim(c)
		if !ok {
			rest = append(rest, c)
			continue
		}
		at := -1
		for i, n := range p.Names {
			if n == x {
				at = i
			}
		}
		switch {
		case at < 0:
			return fmt.Errorf("%s: %s claims %s' == %s, and %s is no parameter of its", path, core.ShowName(p.Name),
				core.Spell(x), core.Spell(x), core.Spell(x))
		case p.Pure:
			return fmt.Errorf("%s: %s is pure and claims %s' == %s, which a pure call's meaning already says",
				path, core.ShowName(p.Name), core.Spell(x), core.Spell(x))
		}
		if p.Unwritten == nil {
			p.Unwritten = map[string]bool{}
		}
		p.Unwritten[x] = true
	}
	if p.Unwritten == nil && p.New == nil && !claimed {
		return nil
	}
	p.Ensures = nil
	for i := len(rest) - 1; i >= 0; i-- {
		if p.Ensures == nil {
			p.Ensures = rest[i]
		} else {
			p.Ensures = core.App(core.Name("if"), rest[i], p.Ensures, core.Bool(false))
		}
	}
	return nil
}

// unwrittenClaim is the x of a claim x' == x.
func unwrittenClaim(t *core.Term) (string, bool) {
	if t.Kind != core.KApp || len(t.Kids) != 3 || t.Kids[0].Kind != core.KName || t.Kids[0].Name != "=" ||
		t.Kids[1].Kind != core.KName || t.Kids[2].Kind != core.KName {
		return "", false
	}
	a, b := t.Kids[1].Name, t.Kids[2].Name
	switch {
	case a == b+"'":
		return b, true
	case b == a+"'":
		return a, true
	}
	return "", false
}

// tableArg reports a parameter's set a host may write into: a table or a map. A
// list of cells (a variadic of places) is no table: each is lent to be written.
func tableArg(ty string) bool {
	return strings.HasPrefix(ty, "array ") && !strings.HasPrefix(ty, "array cell ") && !strings.HasPrefix(ty, "array (cell") ||
		strings.HasPrefix(ty, "map ")
}

// checkUnwritten refuses `x' == x` of what is no table and may hold none, once the target's sets are known.
func (tg *Target) checkUnwritten() error {
	first, claim := "", ""
	for n, p := range tg.Prims.All() {
		for i, x := range p.Names {
			if i < len(p.Args) && p.Unwritten[x] && !tableArg(p.Args[i]) && !tg.HoldsATable(p.Args[i]) && (first == "" || n < first) {
				first, claim = n, core.Spell(x)
			}
		}
	}
	if first == "" {
		return nil
	}
	return fmt.Errorf("%s claims %s' == %s, and %s is no table: what a call may write is a table or a map (ADR 0191)", core.ShowName(first), claim, claim, claim)
}

// inheritUnwritten carries an interface's claims to its subjects: for each edge
// X ⊆ I and each method m of both, the parameters I's m leaves as they were X's m
// does, by position, since the edge says X's method is one of I's. An edge is a
// host fact, checked (checkViews), so nothing new is claimed.
func (tg *Target) inheritUnwritten() {
	if PlantUnwrittenNotInherited {
		return
	}
	method := func(comp, local string) (string, Prim, bool) {
		for _, n := range []string{comp + "." + local, RawName(comp + "." + local)} {
			if p, ok := tg.Prims.Get(n); ok {
				return n, p, true
			}
		}
		return "", Prim{}, false
	}
	var subs []string
	for s := range tg.Implements {
		subs = append(subs, s)
	}
	sort.Strings(subs)
	under := namesByModule(tg)
	for _, sub := range subs {
		subComp, ok := companionOf(sub)
		if !ok {
			continue
		}
		for _, iface := range tg.Implements[sub] {
			ifComp, ok := companionOf(iface)
			if !ok || iface == sub {
				continue
			}
			for _, m := range under[ifComp] {
				local := m[len(ifComp)+1:]
				_, ip, ok1 := method(ifComp, local)
				n, p, ok2 := method(subComp, local)
				if !ok1 || !ok2 || len(ip.Unwritten)+len(ip.Back) == 0 || len(ip.Names) != len(p.Names) || p.Pure {
					continue
				}
				got, back := map[string]bool{}, map[string]bool{}
				for x := range p.Unwritten {
					got[x] = true
				}
				for x := range p.Back {
					back[x] = true
				}
				for i, x := range ip.Names {
					if ip.Back[x] {
						back[p.Names[i]] = true
					}
				}
				p.Back = back
				for i, x := range ip.Names {
					if ip.Unwritten[x] && i < len(p.Args) && tableArg(p.Args[i]) {
						got[p.Names[i]] = true
					}
				}
				p.Unwritten = got
				tg.SetPrim(n, p)
			}
		}
	}
}

// PlantUnwrittenNotInherited leaves an interface's claim at the interface:
// bytes.Buffer's Write then takes no frozen table (TestATableACallMayWrite).
var PlantUnwrittenNotInherited bool

// mayWrite reports that a call of p may write the table it is given at i.
func (tg *Target) mayWrite(p Prim, i int) bool {
	return !p.Pure && p.HostCall() && i < len(p.Args) && tableArg(p.Args[i]) && p.Lent(i).Writes && !PlantTablesUnwritten
}

// MayWrite reports that a call of p may write the table it is given at i.
func (tg *Target) MayWrite(p Prim, i int) bool { return tg.mayWrite(p, i) }

// MayWriteGiven is MayWrite of a table that IS given there: at a set of the host's that holds every value, `Any`, the call has the table as it has one at a
// set of tables. `Array.pop(ns)` of a finished table was a call that writes no table, and `len(ns)` after it was believed (wrong-answers.md). PlantAnyWritesNothing.
func (tg *Target) MayWriteGiven(p Prim, i int) bool {
	return tg.mayWrite(p, i) || !PlantAnyWritesNothing && !PlantTablesUnwritten && !p.Pure && p.HostCall() && i < len(p.Args) && tg.HoldsATable(p.Args[i]) && p.Lent(i).Writes
}

// HoldsATable reports a host's set a table may be given at: its empty interface, or `Any`, every value there is.
func (tg *Target) HoldsATable(ty string) bool {
	return ty == "any" || tg.IsEmptyInterface(tg.UnfoldType("", ty))
}

// PlantAnyWritesNothing reads a table given at the host's empty interface as left as it was, whatever is unsaid (TestATableGivenAtAnyMayBeWritten).
var PlantAnyWritesNothing bool

// PlantTablesUnwritten reads every table a host call is given as left as it was,
// as before ADR 0191 (TestATableACallMayWrite).
var PlantTablesUnwritten bool
