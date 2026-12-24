package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A JOIN OF HOST TYPES (types.md §3.2, ADR 0266). Where two arms of a choice, the rounds of a loop or the entries of a table are of two of the host's
// types, the value that stands for either is of a type above both: the constraints are S ≤ T ≤ D, S the types that reach it and D those its uses
// take. The declared order is a poset and no lattice (a *os.File and a *bytes.Buffer are both a Reader, a Writer and a ReadWriter), so there is no
// least T to take; any T between is right, since a coercion there is the identity on the value the program holds, and the largest is taken, the least said.
//
// A value reached by one type alone is of that type. A value flows; a TABLE does not, its element being read and written, so a table's flows make
// its element one slot (Array is invariant), as a claimed table's element is the claim's.

// slot is what holds a host's value: an IR value, or the element of a table.
type slot struct {
	parent *slot
	elem   *slot // a table's element, or a map's value
	to     []*slot
	from   map[string]bool // S
	uses   map[string]bool // D
	taker  map[string]string
	comp   *slot // the joins it is one type with
}

func (s *slot) find() *slot {
	for s.parent != nil {
		s = s.parent
	}
	return s
}

func newSlot() *slot {
	return &slot{from: map[string]bool{}, uses: map[string]bool{}, taker: map[string]string{}}
}

func (s *slot) element() *slot {
	s = s.find()
	if s.elem == nil {
		s.elem = newSlot()
	}
	return s.elem.find()
}

// one makes two slots one: a table and its version, or the elements of two tables one flows into the other of.
func (s *slot) one(t *slot) {
	s, t = s.find(), t.find()
	if s == t {
		return
	}
	t.parent = s
	s.to = append(s.to, t.to...)
	for k := range t.from {
		s.from[k] = true
	}
	for k := range t.uses {
		s.uses[k], s.taker[k] = true, t.taker[k]
	}
	switch {
	case s.elem == nil:
		s.elem = t.elem
	case t.elem != nil:
		s.elem.one(t.elem)
	}
}

// taking is a place that takes a value at a type.
type taking struct {
	v  V
	ty string
	by string
}

// hostSet reports a set of the host's own, whose values only the host makes.
func hostSet(tg *emit.Target, ty string) bool {
	if ty == "" || ty == "any" || strings.Contains(ty, " ") {
		return false
	}
	switch vt := tg.ValueType(ty); vt {
	case "int", "string", "bool", "f64", core.U64Type, core.BigType, core.NumType, core.UnitType, "ptr":
		return false
	default:
		_, ok := tg.Types[vt]
		return ok
	}
}

// base is the type at the bottom of a table's, and how deep it lies.
func base(ty string) (string, int) {
	n := 0
	for {
		if _, v, ok := core.MapTypes(ty); ok { // a map's values, one type as a table's entries are
			ty, n = v, n+1
			continue
		}
		t := strings.TrimPrefix(strings.TrimPrefix(ty, "buffer "), "array ")
		if t == ty {
			return ty, n
		}
		if strings.HasPrefix(ty, "buffer array ") { // a buffer of tables, or a table's buffer: one level each
			t = strings.TrimPrefix(ty, "buffer ")
		}
		ty, n = t, n+1
	}
}

// joinHosts gives each value two of the host's types reach a type above both that its uses take, and each table its element so.
func joinHosts(tg *emit.Target, f *Func, decl map[V]string, uses []taking) {
	f.Unjoined = ""
	if PlantHostJoinFirst {
		return
	}
	some := false
	for _, ty := range f.Types {
		b, _ := base(ty)
		some = some || hostSet(tg, b)
	}
	if !some {
		return
	}
	at := make([]*slot, len(f.Types))
	of := func(v V) *slot {
		if at[v] == nil {
			at[v] = newSlot()
		}
		return at[v].find()
	}
	under := func(s *slot, ty string) (*slot, string) {
		b, n := base(ty)
		for ; n > 0; n-- {
			s = s.element()
		}
		return s, b
	}
	table := func(v V) bool { _, n := base(f.Types[v]); return n > 0 }
	// flow is a into b: a table's element is b's.
	flow := func(a, b V) {
		if a < 0 || b < 0 {
			return
		}
		if table(a) || table(b) {
			of(a).element().one(of(b).element())
			return
		}
		s := of(a)
		s.to = append(s.to, of(b))
	}
	into := func(a V, e *slot) {
		if table(a) {
			e.element().one(of(a).element())
			return
		}
		s := of(a)
		s.to = append(s.to, e)
	}
	out := func(e *slot, v V) {
		if table(v) {
			e.element().one(of(v).element())
			return
		}
		e.to = append(e.to, of(v))
	}
	res := make([]*slot, len(f.Results))
	for j := range res {
		res[j] = newSlot()
	}
	for v, ty := range decl {
		if s, b := under(of(v), ty); hostSet(tg, b) {
			s.from[b] = true
			if table(v) { // invariant: its element is this and no other
				s.uses[b], s.taker[b] = true, "a table of it"
			}
		}
	}
	for _, u := range uses {
		s, b := under(of(u.v), u.ty)
		if !hostSet(tg, b) && b != "any" {
			continue
		}
		if s != of(u.v) && !tg.IsEmptyInterface(b) && b != "any" {
			s.from[b] = true
		}
		s.uses[b], s.taker[b] = true, u.by
	}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			of(pi.V).one(of(pi.Of))
		}
		exits := func(sub *Region, k Term, to []V) {
			for _, y := range exitsOf(sub, k) {
				for j, a := range y {
					if j < len(to) {
						flow(a, to[j])
					}
				}
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case OIf:
				exits(s.Sub[0], TYield, s.Res)
				exits(s.Sub[1], TYield, s.Res)
			case OLoop:
				for j, p := range s.Sub[0].Params {
					if j < len(s.Args) {
						flow(s.Args[j], p)
					}
				}
				exits(s.Sub[0], TContinue, s.Sub[0].Params)
				exits(s.Sub[0], TBreak, s.Res)
			case OThe, ORestrict, OFreeze, OCopyMap:
				if len(s.Res) == 1 && len(s.Args) >= 1 {
					flow(s.Args[0], s.Res[0])
				}
			case OArray:
				for _, a := range s.Args {
					into(a, of(s.Res[0]).element())
				}
			case OTabulate:
				for _, y := range exitsOf(s.Sub[0], TYield) {
					if len(y) == 1 {
						into(y[0], of(s.Res[0]).element())
					}
				}
			case OSet:
				if len(s.Args) >= 3 {
					into(s.Args[2], of(s.Args[0]).element())
					flow(s.Args[0], s.Res[0])
				}
			case OMap:
				for j := 1; j < len(s.Args); j += 2 {
					into(s.Args[j], of(s.Res[0]).element())
				}
			case OInsert:
				if len(s.Args) == 3 {
					into(s.Args[2], of(s.Args[0]).element())
				}
				flow(s.Args[0], s.Res[0])
			case OIndex:
				out(of(s.Args[0]).element(), s.Res[0])
			case ORead:
				if len(s.Res) == 2 {
					out(of(s.Args[0]).element(), s.Res[1])
				}
			case OCall:
				p := tg.Prims.At(s.Name)
				for i := 0; i < p.Lends() && p.LendArg+i < len(s.Args) && i < len(s.Res); i++ {
					flow(s.Args[p.LendArg+i], s.Res[i])
				}
			}
		}
	})
	for _, y := range exitsOf(f.Body, TYield) {
		for j, a := range y {
			if j < len(res) {
				into(a, res[j])
			}
		}
	}
	// S goes along the flows and D against them, each to its least fixed point
	var all []*slot
	seen := map[*slot]bool{}
	var note func(s *slot)
	note = func(s *slot) {
		if s = s.find(); seen[s] {
			return
		}
		seen[s] = true
		all = append(all, s)
		if s.elem != nil {
			note(s.elem)
		}
		for _, t := range s.to {
			note(t)
		}
	}
	for _, s := range at {
		if s != nil {
			note(s)
		}
	}
	for _, s := range res {
		note(s)
	}
	made := map[*slot]bool{} // a host's own answer, whose type is its declaration's
	for v := range decl {
		if !table(v) {
			made[of(v)] = true
		}
	}
	for grew := true; grew; {
		grew = false
		for _, s := range all {
			for _, t := range s.to {
				t = t.find()
				for ty := range s.from {
					if !t.from[ty] && !made[t] {
						t.from[ty], grew = true, true
					}
				}
				for ty := range t.uses {
					if !s.uses[ty] {
						s.uses[ty], s.taker[ty], grew = true, t.taker[ty], true
					}
				}
			}
		}
	}
	// joins that flow into each other are of one type: T(v) ≤ T(w) along each, and one type is
	many := func(s *slot) bool { return !made[s] && len(s.from) > 1 }
	for _, s := range all {
		s.comp = s
	}
	var head func(s *slot) *slot
	head = func(s *slot) *slot {
		for s.comp != s {
			s = s.comp
		}
		return s
	}
	for _, s := range all {
		for _, t := range s.to {
			if t = t.find(); many(s) && many(t) && head(s) != head(t) {
				a, b := head(s), head(t)
				b.comp = a
				for k := range b.from {
					a.from[k] = true
				}
				for k := range b.uses {
					a.uses[k], a.taker[k] = true, b.taker[k]
				}
			}
		}
	}
	chosen := map[*slot]string{}
	pick := func(s *slot) string {
		if made[s] || len(s.from) == 0 {
			return ""
		}
		if len(s.from) == 1 {
			return keysOf(s.from)[0]
		}
		h := head(s)
		if t, ok := chosen[h]; ok {
			return t
		}
		t := tg.Between(keysOf(h.from), keysOf(h.uses))
		if t == "" && f.Unjoined == "" {
			f.Unjoined = unjoined(tg, h)
		}
		chosen[h] = t
		return t
	}
	retype := func(ty string, s *slot) string {
		s, b := under(s, ty)
		if !hostSet(tg, b) {
			return ty
		}
		if t := pick(s.find()); t != "" && !tg.SameHostType(t, b) {
			return strings.TrimSuffix(ty, b) + t
		}
		return ty
	}
	for v := range f.Types {
		if at[v] != nil {
			f.Types[v] = retype(f.Types[v], of(V(v)))
		}
	}
	for j := range res {
		f.Results[j] = retype(f.Results[j], res[j])
	}
}

func keysOf(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// unjoined says in the program's words that no type stands for a value.
func unjoined(tg *emit.Target, s *slot) string {
	from := keysOf(s.from)
	for i := range from {
		from[i] = core.ShowSet(from[i])
	}
	said := strings.Join(from[:len(from)-1], ", ") + " and " + from[len(from)-1]
	said = "one value is of " + said + ", by the arms of a choice, a loop's rounds or a table's entries, and "
	uses := keysOf(s.uses)
	for _, d := range uses {
		for _, t := range keysOf(s.from) {
			if !tg.SameHostType(t, d) && !tg.Subsumes(t, d) {
				return fmt.Sprintf("%s%s takes %s, which does not hold %s", said, s.taker[d], core.ShowSet(d), core.ShowSet(t))
			}
		}
	}
	for i := range uses {
		uses[i] = core.ShowSet(uses[i])
	}
	if len(uses) > 1 {
		return said + "no set declared holds them all and lies in each of " + strings.Join(uses, ", ") + ", which it is given to"
	}
	return said + "no set declared holds them all"
}

// PlantHostJoinFirst gives a join of two host types the first's, as before (TestAJoinOfTwoHostTypesIsAboveBoth).
var PlantHostJoinFirst bool

// readAsNumber says, in the program's words, that the language's operation reads a value the joins made the host's double (numbers.md §6.3): the evaluator refuses one that is the host's where it stands,
// and one an arm, a round or an entry makes so is known only here.
func readAsNumber(tg *emit.Target, f *Func) string {
	said := ""
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if said != "" || !(s.Op.IsArith() || s.Op.IsCmp() || s.Op == OQuo || s.Op == ORound) {
				continue
			}
			for _, a := range s.Args {
				if ty := f.Types[a]; tg.IsHostDouble(ty) {
					said = fmt.Sprintf("`%s`: a value here is the host's %s, by an arm of a choice, a loop's round or a table's entry. It may be NaN or an infinity, and is no number until it is read as one, `num.of_double`, before it is one of them",
						srcOf(*s), core.ShowSet(ty))
				}
			}
		}
	})
	return said
}
