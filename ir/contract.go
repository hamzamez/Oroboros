package ir

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A VALUE GIVEN AND KEPT IS COPIED (contraction; law-2026-12-14). A numeral of any size is a table here, and its storage has one owner at a time (release.go): a loop's variable or a choice's result takes it, and what is
// taken is the taker's. A value taken and used after, or given to two variables by one jump, has two owners, so the release pass gave it none, and neither it nor any value that ever flowed into the same variable was
// freed: 782 MB in a million rounds of `y = loop z = b { … }; b + y`. A value is immutable, so a copy of it is it, and no program can tell: linear logic's contraction, A → A ⊗ A, is the copy, made where a value is given and
// something still has it. A table of numerals' rule is the same (ownnum.go). A text's is this one: its copy is c ++ "", the monoid's identity, and a constant joined with texts made here is copied as anything given is that is not the function's to give.
//
// Given to a join which something else already leaves with no owner, a parameter's value beside, the copies would buy nothing; a parameter's own is therefore copied too, as what is not the function's to give.

// PlantTextsUncopied copies numerals alone, as before: a text used after a loop took it has two owners, and nothing that came to the variable is freed (TestATextUsedAfterALoopTookIt).
var PlantTextsUncopied bool

// PlantGivenUncopied gives a value as it is, whatever else has it: its variable's values are then never freed (TestAValueGivenAndKeptIsCopied).
var PlantGivenUncopied bool

// THE ONE RULE OF COPYING (ownership-research §2 item 2, its step 3; ownrule-2026-12-15). A value is moved to a taker: a join (a loop's variable, a choice's result), a table of numerals that
// owns what it holds, or the caller, who owns what a call answers (ADR 0101). Where the value is not the function's to give (a parameter, a constant, a read out of a table, a host's), or
// something still has it (a use after, a loop between, a second place of the same move), the taker is given a copy. A table and the caller free what they hold, so there a copy is owed for
// soundness; a join that would not be owned all the same, a copy would buy nothing, so a join's copy is made only where the taker is owned in the greatest fixed point with every such copy
// made (worthIt). Written once here for every kind that is copied, where three passes wrote it with their own notions of who owns (contract.go's classes, ownnum.go's, textown.go's).
// A read used after its table is written is the other law, a borrow ended by its lender's write, and stays ownnum.go's.

// PlantCopyUnweighed makes every owed copy, a join's whether or not it lets anything made be freed (TestAValueGivenAndKeptIsCopied's constant of two).
var PlantCopyUnweighed bool

// PlantCopyWeighedByItsJoin weighs a join's copy by the join's class alone, as before: a loop's variable a choice took beside the
// loop's next round is then owned by no one, and its every value lost (TestACopyBuysItsSource).
var PlantCopyWeighedByItsJoin bool

// PlantPutOwnedByShape gives a table a join of borrowed values as it is, reading who owns it by its shape, born or joined, and not by ownership (TestRandomTablesOwnTheirNumerals; W11 refuses it).
var PlantPutOwnedByShape bool

// owed is a copy owed at a place: of v, n of its operands there, given to a join (optional) or to a table or the caller (owed).
type owed struct {
	at   loc
	v    V
	n    int
	join bool
	to   []V // a join's takers
}

// Contract makes the copies the rule owes, and says how many.
func Contract(tg *emit.Target, f *Func) (int, error) {
	if PlantGivenUncopied || !termRealized(tg, "release") {
		return 0, nil
	}
	// INSIDE K(ℕ*)'S INSTANCES THE COPIES ARE THE LIBRARY'S OWN TEXT (targets/llvm/nat.oro: render1's copy of its operand, the division's read before its give), which the run with storage
	// checks: an instance is built while the registry of instances is held, and a copy the compiler made there would be another instance built inside it
	if strings.HasPrefix(f.Name, natPrefix) {
		return 0, nil
	}
	total := 0
	for round := 0; round < 8; round++ {
		c := newRelCtx(tg, f)
		cs := c.owedCopies()
		if !PlantCopyUnweighed {
			cs = c.worthIt(cs)
		}
		if len(cs) == 0 {
			return total, nil
		}
		n, err := insertCopies(tg, f, c, cs)
		if err != nil {
			return total, err
		}
		total += n
		f.facts = nil
		// a text's copy, c ++ "", made a term with its storage before the next round reads it, as every text's making is (stringbirths-2026-12-13): unmade, it was the next round's value of no one
		if Textual(tg) && !PlantTextsAfterRelease {
			for k := 1; k > 0; {
				if k, err = realizeOnly(tg, f, textMakers); err != nil {
					return total, err
				}
			}
		}
		Storage(tg, f) // and a table's copy its own
		if !PlantWidthBeforeCopies {
			askAtTheirWidths(tg, f)
		}
	}
	return total, fmt.Errorf("%s: its copies do not settle (ir/contract.go)", f.Name)
}

// PlantWidthBeforeCopies leaves each table asked at the width it had before the copies (TestAStoreIntoAValueIsIntoItsCopy: W11 refuses it).
var PlantWidthBeforeCopies bool

// askAtTheirWidths asks each table's storage at the width of its type now. A copy parts one class of tables in two, so Storage, run again for it, types
// every table anew, and a table of 3..6 that shared a class with one of 0..50 was asked at 8 bytes an element, before, and is given back at 1, after.
// It is run before any release is placed, while every request is still the allocator's call and its width a constant of its own.
func askAtTheirWidths(tg *emit.Target, f *Func) {
	def := map[V]*Stmt{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Store) != 1 || len(s.Res) == 0 {
				continue
			}
			a := def[s.Store[0]]
			if a == nil || a.Op != OCall || a.Name != "alloc" && a.Name != "alloc-raw" || len(a.Args) != 2 {
				continue
			}
			k := def[a.Args[1]]
			if k == nil || k.Op != OConst || !k.FromTerm {
				continue
			}
			w := int64(ElemBytes(tg, f.Types[s.Res[0]]))
			k.Lit = core.Int(w)
			if s.RawW != 0 {
				s.RawW = w
			}
		}
	})
}

// owedCopies are the copies the rule owes, before the fixed point decides a join's.
func (c *relCtx) owedCopies() []owed {
	f, tg := c.f, c.tg
	ty := NumeralType(tg)
	texts := Textual(tg) && !PlantTextsUncopied
	text := map[V]bool{} // a text is another name of its table of bytes once its operations are terms (release.go's renaming), so the class is the table's
	if texts {
		for v := range c.def {
			if int(v) < len(f.Types) && f.Types[v] == "string" {
				text[c.rootOf(v)] = true
			}
		}
	}
	numeral := func(v V) bool { return int(v) < len(f.Types) && f.Types[v] == ty }
	owned := c.ownership() // a table and the caller free what they hold: what is given them must be owned, a join of borrowed values included
	c.owned = owned
	answers := map[*Region]bool{}
	for _, y := range yieldsOf(f.Body) {
		answers[y] = true
	}
	var out []owed
	shared := c.shared()
	for v, ms := range c.moves {
		if !numeral(v) && !text[c.rootOf(v)] && !c.wordTable(v) || c.holdsNumerals(v) {
			continue
		}
		d := c.def[v].r
		_, lent := c.borrowOf[v]
		given, join, to, owes := map[loc]int{}, map[loc]bool{}, map[loc][]V{}, map[loc]bool{} // HOW MANY TIMES A PLACE GIVES IT, to whichever takers: one jump giving it to two variables gives it twice
		for _, m := range ms {
			switch {
			case c.isJoinMove(m) && c.literalInto(m.to, v): // a text's join owns a literal as it is (literal.go)
			case c.isJoinMove(m):
				given[m.at]++
				join[m.at] = true
				to[m.at] = append(to[m.at], m.to)
			case !numeral(v):
				// a text is the caller's or a table's by other rules: a call answers no text it owns, and a table of texts keeps its own (containStrings)
			case m.to == -1 && answers[m.at.r]:
				// what is read out of a table is the table's: answered, the caller would free it with the table. A parameter answered is W13's (a call's result is made at the call), and a host's
				// result its host's
				if lent {
					given[m.at]++
					owes[m.at] = true
				}
			case c.putAt(m.at, v) && !PlantNumeralPutUncopied:
				if !c.zeroNumeral(v) { // the zero in read-only data is every table's, and no death releases it
					given[m.at]++
					owes[m.at] = true
				}
			}
		}
		for at, n := range given {
			kept := !c.births[v] && len(c.edges[v]) == 0 || c.loopBetween(d, at) || owes[at] && !owned[v] && !PlantPutOwnedByShape
			// WHAT ANOTHER PROCESS MAY HAVE IS NOT PUT AS IT IS: a table's numeral is that table's alone, and is freed with it, and no count is asked
			kept = kept || numeral(v) && c.putAt(at, v) && shared(v) && !PlantSharedNumeralPut
			for _, u := range c.uses[v] {
				kept = kept || u.at != at && c.mayFollow(d, at, u.at)
			}
			if !kept {
				n-- // the last is the move itself
			}
			if n > 0 {
				out = append(out, owed{at: at, v: v, n: n, join: join[at], to: to[at]})
			}
		}
	}
	return out
}

// PlantSharedNumeralPut puts a number another process has in a table as it is: the two free it (TestWhatAMessageHoldsIsGivenBack).
var PlantSharedNumeralPut bool

// wordTable says v is a frozen table whose elements have no storage: integers, doubles, Booleans. The one rule is its too: a table in
// read-only data, a constant or what a closed loop left while compiling (ADR 0209, 0250), is no function's to give, so a loop's variable
// begun with one was owned by no one, and every table a round made for it was lost: 199 of factorial's 199 (examples/big/limbs.oro, tablecopy-2026-12-19).
// Its copy is the rule array { v[k] : k }. PlantTablesUncopied.
func (c *relCtx) wordTable(v V) bool {
	if PlantTablesUncopied || v < 0 || int(v) >= len(c.f.Types) || isString(c.f.Types[v]) || !strings.HasPrefix(c.f.Types[v], "array ") {
		return false
	}
	e := ElemOf(c.tg, c.f.Types[v])
	return e != "" && e != "string" && ElemOf(c.tg, e) == "" && c.f.Types[v] != NumeralType(c.tg)
}

// PlantTablesUncopied copies numerals and texts alone, as before (TestALoopBegunWithAnothersTableFreesItsOwn).
var PlantTablesUncopied bool

// putAt says v is put at at in a table of numerals: a store's value, a literal's entry, a rule's element.
func (c *relCtx) putAt(at loc, v V) bool {
	if at.i < len(at.r.Stmts) {
		s := &at.r.Stmts[at.i]
		switch {
		case s.Op == OSet && len(s.Args) == 3 && c.holdsNumerals(s.Args[0]):
			return c.rootOf(s.Args[2]) == v
		case s.Op == OArray && c.holdsNumerals(s.Res[0]):
			return true
		}
		return false
	}
	if at.r.T != TYield {
		return false
	}
	p, ok := c.parent[at.r]
	for ok && p.i >= len(p.r.Stmts) { // through a branch's arms to the statement they are a region of
		p, ok = c.parent[p.r]
	}
	if !ok {
		return false
	}
	s := &p.r.Stmts[p.i]
	return s.Op == OTabulate && c.holdsNumerals(s.Res[0])
}

// worthIt keeps the copies owed to a table or the caller, and a join's only where the join is owned with every owed copy made: the greatest fixed point of ownership on the function as the copies
// would leave it.
func (c *relCtx) worthIt(cs []owed) []owed {
	any := false
	for _, x := range cs {
		any = any || x.join
	}
	if !any {
		return cs
	}
	g := c.f.Clone()
	of := map[*Region]*Region{}
	var fr, gr []*Region
	c.f.Walk(func(r *Region) { fr = append(fr, r) })
	g.Walk(func(r *Region) { gr = append(gr, r) })
	for i := range fr {
		of[fr[i]] = gr[i]
	}
	moved := make([]owed, len(cs))
	for i, x := range cs {
		x.at.r = of[x.at.r]
		moved[i] = x
	}
	if _, err := insertCopiesNamed(c.tg, g, c, moved, ""); err != nil { // each copy as its modes are (modes.go), its instance not asked for
		return nil
	}

	c2 := newRelCtx(c.tg, g)
	owned := c2.ownership()
	// AND WHERE OWNING IT FREES SOMETHING THE FUNCTION MADE: a join of two constants used once, owned by copies, frees only the copies, two allocations bought to give themselves back
	find := c2.classes()
	made := map[V]bool{}
	for v := range c.births {
		made[find(c2.rootOf(v))] = true
	}
	// AND WHAT A COPY BUYS ITS SOURCE (leakjoin-2026-12-16): given a copy, the join no longer takes the value itself, so a value it
	// took beside another taker (a loop's next round) is given once a path and is owned, with all its class. `x = if c { b } else
	// { b + 16 }` with b a loop's variable took b twice; weighed by the join's class alone, a class of copies, the copies bought
	// nothing, and b's every value was lost (TestTheStorageOfALoopsIntegers' seed 696650123371). PlantCopyWeighedByItsJoin.
	before := c.owned
	if before == nil {
		before = c.ownership()
	}
	var out []owed
	for _, x := range cs {
		keep := !x.join
		for _, t := range x.to {
			keep = keep || owned[c2.rootOf(t)] && made[find(c2.rootOf(t))]
		}
		if r := c2.rootOf(x.v); !keep && !PlantCopyWeighedByItsJoin {
			keep = owned[r] && !before[c.rootOf(x.v)] && made[find(r)]
		}
		if keep {
			out = append(out, x)
		}
	}
	return out
}

// insertCopies makes each copy before its place, n of v's operands there each given a copy of its own: a numeral by the library's, a text by c ++ "", the monoid's identity.
func insertCopies(tg *emit.Target, f *Func, c *relCtx, cs []owed) (int, error) {
	ty := NumeralType(tg)
	name := ""
	for _, x := range cs {
		if f.Types[x.v] == ty {
			var err error
			if name, err = natCallee(tg, "copy"); err != nil {
				return 0, err
			}
			break
		}
	}
	if name == "" {
		name = natPrefix + "copy" // no numeral among them
	}
	return insertCopiesNamed(tg, f, c, cs, name)
}

// textCopyName names a text's copy as the fixed point reads it, before they are made: a numeral's and a text's, each a call that reads its operand and makes its result (modes.go).
const textCopyName = "#text-copy"

// insertCopiesNamed is insertCopies with the numeral's copy named; "" writes each copy as the fixed point reads it.
func insertCopiesNamed(tg *emit.Target, f *Func, c *relCtx, cs []owed, name string) (int, error) {
	ty := NumeralType(tg)
	analysis := name == ""
	if analysis {
		name = natPrefix + "copy"
	}
	nth := map[*Region]int{}
	f.Walk(func(r *Region) { nth[r] = len(nth) })
	sort.Slice(cs, func(i, j int) bool { // the program's order, so that a text is a function of its program
		a, b := cs[i], cs[j]
		if a.at.r != b.at.r {
			return nth[a.at.r] < nth[b.at.r]
		}
		if a.at.i != b.at.i {
			return a.at.i < b.at.i
		}
		return a.v < b.v
	})
	before := map[loc][]Stmt{}
	for _, x0 := range cs {
		args := x0.at.r.Args
		from := 0
		if x0.at.i < len(x0.at.r.Stmts) {
			s := &x0.at.r.Stmts[x0.at.i]
			args = s.Args
			if s.Op == OSet {
				from = 2 // the value stored, and not the table or the index
			}
		}
		n := x0.n
		for j := from; j < len(args); j++ {
			a := args[j]
			if n == 0 || c.rootOf(a) != x0.v {
				continue
			}
			w := V(len(f.Types))
			f.Types = append(f.Types, f.Types[a])
			if !analysis && c.wordTable(a) { // array { a[k] : k ∈ 0..len(a) - 1 }, given its storage with the function's own (Storage)
				n, k, x := V(len(f.Types)), V(len(f.Types)+1), V(len(f.Types)+2)
				f.Types = append(f.Types, "int", "int", ElemOf(tg, f.Types[a]))
				body := &Region{Params: []V{k}, Stmts: []Stmt{{Op: OIndex, Args: []V{a, k}, Res: []V{x}, FromTerm: true}}, T: TYield, Args: []V{x}}
				before[x0.at] = append(before[x0.at], Stmt{Op: OLen, Args: []V{a}, Res: []V{n}, FromTerm: true},
					Stmt{Op: OTabulate, Args: []V{n}, Res: []V{w}, Sub: []*Region{body}, FromTerm: true})
			} else if f.Types[a] != ty && analysis { // as the fixed point reads it: a call whose result is made (modes.go)
				before[x0.at] = append(before[x0.at], Stmt{Op: OCall, Name: textCopyName, Args: []V{a}, Res: []V{w}, FromTerm: true})
			} else if f.Types[a] != ty { // c ++ ""
				none := V(len(f.Types))
				f.Types = append(f.Types, "string")
				before[x0.at] = append(before[x0.at], Stmt{Op: OConst, Lit: core.Str(""), Res: []V{none}, FromTerm: true},
					Stmt{Op: OCall, Name: "concat", Args: []V{a, none}, Res: []V{w}, FromTerm: true})
			} else {
				before[x0.at] = append(before[x0.at], Stmt{Op: OCall, Name: name, Args: []V{a}, Res: []V{w}, FromTerm: true})
			}
			args[j] = w
			n--
		}
	}
	total := 0
	for _, ss := range before {
		total += len(ss)
	}
	insertAt(before)
	return total, nil
}

// isJoinMove says a move gives its value to a loop's variable, or to the result of a loop or a choice.
func (c *relCtx) isJoinMove(m use) bool {
	if m.at.i < len(m.at.r.Stmts) {
		return m.at.r.Stmts[m.at.i].Op == OLoop
	}
	return m.at.r.T == TContinue || m.at.r.T == TBreak || m.at.r.T == TYield && m.to >= 0 && len(c.edges[m.to]) > 0
}
