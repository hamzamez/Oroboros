package emit

import (
	"fmt"
	"sort"
	"strings"

	"oroboros/core"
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
	for _, c := range conjuncts(p.Ensures) {
		if c.Kind == core.KApp && len(c.Kids) == 2 && c.Kids[0].Kind == core.KName && c.Kids[0].Name == core.GivenName {
			at, err := p.givenResult(c.Kids[1])
			if err == errBack {
				claimed = true
				continue
			}
			if err != nil {
				return fmt.Errorf("%s: %s: %w", path, core.ShowName(p.Name), err)
			}
			p.New = append(append([]int(nil), p.New...), at)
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
		case !tableArg(p.Args[at]):
			return fmt.Errorf("%s: %s claims %s' == %s, and %s is no table: what a call may write is a table or a map "+
				"(ADR 0191)", path, core.ShowName(p.Name), core.Spell(x), core.Spell(x), core.Spell(x))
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
			if p, ok := tg.Prims[n]; ok {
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
			for _, m := range namesUnder(tg, ifComp) {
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
	if p.Pure || p.Program || p.Form == "" && p.CSym == "" || p.Kind != "expr" && p.Kind != "stmt" || i >= len(p.Args) ||
		!tableArg(p.Args[i]) || PlantTablesUnwritten {
		return false
	}
	if i < len(p.Names) && p.Unwritten[p.Names[i]] {
		return false
	}
	return true
}

// MayWrite reports that a call of p may write the table it is given at i.
func (tg *Target) MayWrite(p Prim, i int) bool { return tg.mayWrite(p, i) }

// PlantTablesUnwritten reads every table a host call is given as left as it was,
// as before ADR 0191 (TestATableACallMayWrite).
var PlantTablesUnwritten bool

// madeHere reports a table term that is made where it stands and that no other
// name shares: a literal, a rule's extension, a buffer's scope.
func (c *linChecker) madeHere(t *core.Term) bool {
	if t == nil {
		return false
	}
	if core.IsRequireWhere(t) {
		return c.madeHere(t.Kids[3])
	}
	if t.Kind != core.KApp || len(t.Kids) == 0 || t.Kids[0].Kind != core.KName {
		return false
	}
	p, ok := c.tgt.Prims[t.Kids[0].Name]
	if !ok {
		return false
	}
	switch p.Kind {
	case "array", "table", "table-alloc", "table-build", "map", "map-build":
		return true
	}
	return false
}

// givenTables refuses a frozen table at a parameter the call may write.
func (c *linChecker) givenTables(p Prim, args []*core.Term, env, taken map[string]bool) error {
	for i, a := range args {
		if !c.tgt.mayWrite(p, i) || c.madeHere(a) || c.isBuf(a, env, taken) {
			continue
		}
		x := fmt.Sprintf("parameter %d", i+1)
		claim := "x' == x"
		if i < len(p.Names) && p.Names[i] != "" {
			x = core.Spell(p.Names[i])
			claim = x + "' == " + x
		}
		return fmt.Errorf("argument %d of %s, %s, is a table %s may write: it is not pure, and its declaration does not "+
			"say %s is left as it was (ADR 0191). A table is immutable, and every other name of it would see the write. "+
			"Declare it `ensure %s` where the host says so, or `linear`; or give it a buffer, or a copy",
			i+1, core.ShowName(spelled(p.Name)), core.ShowTerm(a), core.ShowName(spelled(p.Name)), x, claim)
	}
	return nil
}
