package ir

import (
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// W19: WHAT ONE CALL GIVES AND ANOTHER TAKES IS TAKEN ONCE, ON EVERY PATH, AND NOT READ AFTER (ADR 0261 item 6, lock-research.md).
//
//	{emp}     p = GlobalLock(h)      {p ↦ v}     `ensure p ↦ _`
//	{p ↦ v}   GlobalUnlock(h, p)     {emp}       `where p ↦ _`
//
// p is the permission itself, so along a path it is held from the call that gives it to the call that takes it, and that is the whole of the rule:
//
//	held  — a read of p, or of what is made of it —>  held        taken  — a read, or a second taking —>  refused
//	held  — a call that takes it —>  taken                         held  — the path ends, or p's last name does —>  refused
//
// The language is structured, so a function is its region tree, and the paths are walked as they are: what is known at a place is which values are p there, which are made of it, whether it is held, and the
// truths the path was chosen by (`GlobalLock` answers NULL or p, and the arm where it is NULL has nothing to give up). Those are finitely many, each place is asked once of each, and a loop
// is settled where nothing new comes round: the greatest fixed point, as errors.md §7's walk of what is held is.
//
// WHICH VALUES. What a call gives, `ensure p ↦ _`, of a kind that some call of the target takes: GlobalAlloc's kind too, were it to be given up by a `where`, and NewScanner's not, whom nothing takes.
// What is taken must be such a value on every path to it: a parameter is its caller's, and a handle read out of a table has its other readers.

// PlantTakenIsRead reads what was taken (TestALockIsGivenUpOnce).
var PlantTakenIsRead bool

// PlantTakenIsKept lets a path end with what it was given (TestALockIsGivenUpOnce).
var PlantTakenIsKept bool

// PlantTakenIsAnyones takes what no call gave (TestALockIsGivenUpOnce).
var PlantTakenIsAnyones bool

// PlantTakenOfAnother takes what was given of another object (TestALockIsGivenUpOnce).
var PlantTakenOfAnother bool

// PlantTakenWhenKept lets a call that may keep what was given have it before it is taken (TestWhatACallTakes).
var PlantTakenWhenKept bool

// PlantTakenPartKept asks of what was given alone whether a call may keep it, and not of a part of it (TestWhatACallTakes).
var PlantTakenPartKept bool

// PlantTakenPart reads what is made of what was taken (TestWhatACallTakes).
var PlantTakenPart bool

// CheckTaken refuses a function that breaks W19.
func CheckTaken(tg *emit.Target, f *Func) error {
	var made, takes []loc
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall {
				continue
			}
			p, ok := tg.Prims.Get(s.Name)
			if !ok || !p.HostCall() {
				continue
			}
			if len(p.Takes) > 0 {
				takes = append(takes, loc{r, i})
			}
			for j, v := range s.Res {
				if p.Gives(j) && len(tg.TakenBy(f.Types[v])) > 0 {
					made = append(made, loc{r, i})
					break
				}
			}
		}
	})
	if len(made)+len(takes) == 0 {
		return nil
	}
	t := &takenCtx{tg: tg, f: f, w: whereItGoes(tg, f), owner: map[*Region]loc{}, within: map[*Stmt]map[V]bool{}, from: map[V][]V{}, said: map[V]bool{}}
	t.place(f.Body, loc{})
	for a, bs := range t.w.same {
		for _, b := range bs {
			if a != b {
				t.from[b] = append(t.from[b], a)
			}
		}
	}
	for _, at := range takes {
		if err := t.known(stmtAt(at)); err != nil {
			return err
		}
	}
	for _, at := range made {
		s := stmtAt(at)
		p, _ := tg.Prims.Get(s.Name)
		for j, v := range s.Res {
			if p.Gives(j) && len(tg.TakenBy(f.Types[v])) > 0 {
				if err := t.paths(at, v); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type takenCtx struct {
	tg     *emit.Target
	f      *Func
	w      *goesTo
	owner  map[*Region]loc      // the statement a region is of; the function's body has none
	within map[*Stmt]map[V]bool // what is defined inside a statement
	from   map[V][]V            // a value to those it is, by a π, a loop or a join
	said   map[V]bool           // what the function says it gives, `ensure r ↦ _`
	seen   map[string]bool      // the states asked
	todo   []lockState
	source V
	by     string // the call that gave it
}

// place finds each region's statement and what each statement defines inside.
func (t *takenCtx) place(r *Region, of loc) map[V]bool {
	t.owner[r] = of
	in := map[V]bool{}
	add := func(vs map[V]bool) {
		for v := range vs {
			in[v] = true
		}
	}
	for _, v := range r.Params {
		in[v] = true
	}
	for _, p := range r.Pis {
		in[p.V] = true
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			in[v] = true
		}
		for _, sub := range s.Sub {
			vs := t.place(sub, loc{r, i})
			if t.within[s] == nil {
				t.within[s] = map[V]bool{}
			}
			for v := range vs {
				t.within[s][v] = true
			}
			add(vs)
		}
		if s.Op == ORequire && s.Claim != nil && s.Claim.Memory == GivesNew {
			for _, v := range s.Args[:s.Claim.Subjects] {
				t.said[v] = true
			}
		}
	}
	if r.T == TBranch {
		add(t.place(r.Then, of))
		add(t.place(r.Else, of))
	}
	return in
}

// roots are the values v may be, back to where each was made.
func (t *takenCtx) roots(v V) []V {
	var out []V
	seen, todo := map[V]bool{v: true}, []V{v}
	for len(todo) > 0 {
		x := todo[0]
		todo = todo[1:]
		if len(t.from[x]) == 0 {
			out = append(out, x)
		}
		for _, y := range t.from[x] {
			if !seen[y] {
				seen[y] = true
				todo = append(todo, y)
			}
		}
	}
	return out
}

// known refuses a taking of what no call gave, or gave of another object.
func (t *takenCtx) known(s *Stmt) error {
	p, _ := t.tg.Prims.Get(s.Name)
	for i, a := range s.Args {
		if !p.Takes[i] {
			continue
		}
		x := core.Spell(paramName(p, i))
		rs := t.roots(a)
		for _, r := range rs {
			g := t.w.def[r]
			if g != nil && g.Op == OZero {
				continue // 'none's payload, which stands for nothing and is read on no path (sums.md): a program writes no zero of a host's kind
			}
			var gp emit.Prim
			gives := false
			if g != nil && g.Op == OCall {
				gp, _ = t.tg.Prims.Get(g.Name)
				for j, v := range g.Res {
					gives = gives || v == r && gp.HostCall() && gp.Gives(j)
				}
			}
			if !gives {
				if PlantTakenIsAnyones {
					continue
				}
				return fmt.Errorf("%s takes %s, `where %s ↦ _`, and it is %s: only what a call gave the function, `ensure r ↦ _`, is its to give up (ADR 0261)", callText(s), x, x, t.whose(r, g))
			}
			// THE PAIR: what is given of an object is taken with it, GlobalLock(h) and GlobalUnlock(h, p). An argument of both, of one kind, is one value.
			for k, b := range s.Args {
				for m, c := range g.Args {
					if k == i || PlantTakenOfAnother || !t.w.object(b) || t.f.Types[b] != t.f.Types[c] {
						continue
					}
					if rb, rc := t.roots(b), t.roots(c); len(rb) != 1 || len(rc) != 1 || !t.one(rb[0], rc[0]) {
						return fmt.Errorf("%s takes %s, which %s gave of its %s, and its own %s is not known to be the same one (ADR 0261)", callText(s), x, callText(g),
							core.Spell(paramName(gp, m)), core.Spell(paramName(p, k)))
					}
				}
			}
		}
	}
	return nil
}

// one is whether two values are one: the same, or each the answer of one pure call of nothing, NULL's (`'none` at a parameter that may be NULL), which is a constant.
func (t *takenCtx) one(a, b V) bool {
	if a == b {
		return true
	}
	x, y := t.w.def[a], t.w.def[b]
	if x == nil || y == nil || x.Op != OCall || y.Op != OCall || x.Name != y.Name || len(x.Args)+len(y.Args) > 0 || PlantNullsApart {
		return false
	}
	p, ok := t.tg.Prims.Get(x.Name)
	return ok && p.Pure
}

// PlantNullsApart takes each NULL for another object, as before (TestADeviceContextIsGivenBack).
var PlantNullsApart bool

// whose says where a value no call gave comes from.
func (t *takenCtx) whose(v V, made *Stmt) string {
	for _, p := range t.f.Params {
		if p == v {
			return "its caller's"
		}
	}
	switch {
	case made == nil:
		return "not known to be its own"
	case made.Op == OCall:
		return "what " + callText(made) + " answers, which does not say it gives it"
	case made.Op == OIndex || made.Op == ORead:
		return "read out of a table, whose other readers have it"
	}
	return "not known to be its own"
}

// lockState is what is known at a place of what was given.
type lockState struct {
	at    loc
	taken string      // the call that took it, "" while it is held
	is    map[V]bool  // the values that are it here
	part  map[V]bool  // those made of it
	truth map[V]int64 // what is known of a number or a truth, 0 or 1, on this path
}

func (h lockState) key() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%p %d %s", h.at.r, h.at.i, h.taken)
	set := func(m map[V]bool) map[V]int64 {
		out := map[V]int64{}
		for v := range m {
			out[v] = 1
		}
		return out
	}
	for _, m := range []map[V]int64{set(h.is), set(h.part), h.truth} {
		var vs []int
		for v := range m {
			vs = append(vs, int(v))
		}
		sort.Ints(vs)
		b.WriteByte('|')
		for _, v := range vs {
			fmt.Fprintf(&b, "%d:%d ", v, m[V(v)])
		}
	}
	return b.String()
}

func (h lockState) copy() lockState {
	h.is, h.part, h.truth = maps.Clone(h.is), maps.Clone(h.part), maps.Clone(h.truth)
	return h
}

func (t *takenCtx) ask(h lockState) {
	if k := h.key(); !t.seen[k] {
		t.seen[k] = true
		t.todo = append(t.todo, h)
	}
}

// paths walks every path from the call at `at`, which gives v.
func (t *takenCtx) paths(at loc, v V) error {
	t.seen, t.todo, t.source, t.by = map[string]bool{}, nil, v, callText(stmtAt(at))
	t.ask(lockState{at: loc{at.r, at.i + 1}, is: map[V]bool{v: true}, part: map[V]bool{}, truth: map[V]int64{}})
	for len(t.todo) > 0 {
		h := t.todo[len(t.todo)-1]
		t.todo = t.todo[:len(t.todo)-1]
		if err := t.step(h.copy()); err != nil {
			return err
		}
	}
	return nil
}

// touches is whether a value is what was given or is made of it.
func (h lockState) touches(vs []V) bool {
	for _, v := range vs {
		if h.is[v] || h.part[v] {
			return true
		}
	}
	return false
}

// mentions is whether a region reads it anywhere inside, and the call in it that takes it.
func (t *takenCtx) mentions(r *Region, h lockState) (reads bool, takes *Stmt) {
	names := h.copy() // a π inside is the value outside
	var in func(r *Region)
	in = func(r *Region) {
		for _, p := range r.Pis {
			if names.is[p.Of] {
				names.is[p.V] = true
			}
		}
		reads = reads || names.touches(r.Args)
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if names.touches(s.Args) {
				reads = true
				if p, ok := t.tg.Prims.Get(s.Name); ok && s.Op == OCall {
					for k, a := range s.Args {
						if p.Takes[k] && names.is[a] {
							takes = s
						}
					}
				}
			}
			for _, sub := range s.Sub {
				in(sub)
			}
		}
		if r.T == TBranch {
			in(r.Then)
			in(r.Else)
		}
	}
	in(r)
	return reads, takes
}

func (t *takenCtx) after(h lockState, how string) error {
	if h.taken == "" || PlantTakenIsRead {
		return nil
	}
	return fmt.Errorf("what %s gives is %s after %s, which takes it, `where p ↦ _`: it is read before that call, and given up once (ADR 0261)", t.by, how, h.taken)
}

func (t *takenCtx) kept(h lockState) error {
	if h.taken != "" || PlantTakenIsKept {
		return nil
	}
	return fmt.Errorf("what %s gives is not given up on every path: %s takes it, `where p ↦ _` (ADR 0261)", t.by, t.takers())
}

// takers are the calls that take the kind of what was given, for a message.
func (t *takenCtx) takers() string {
	var out []string
	for _, n := range t.tg.TakenBy(t.f.Types[t.source]) {
		out = append(out, core.ShowName(n))
	}
	return strings.Join(out, " or ")
}

func (t *takenCtx) step(h lockState) error {
	r := h.at.r
	if h.at.i == 0 {
		for _, p := range r.Pis {
			for _, m := range []map[V]bool{h.is, h.part} {
				if m[p.Of] {
					m[p.V] = true
				}
			}
			if b, ok := h.truth[p.Of]; ok {
				h.truth[p.V] = b
			}
		}
	}
	if h.at.i == len(r.Stmts) {
		return t.leave(h)
	}
	s := &r.Stmts[h.at.i]
	next := h
	next.at.i++
	if h.touches(s.Args) && !(s.Op == ORequire || s.Op == OAssume) {
		how := "read"
		if p, ok := t.tg.Prims.Get(s.Name); ok && s.Op == OCall {
			for i, a := range s.Args {
				if p.Takes[i] && h.is[a] {
					how = "given up again, by " + callText(s) + ","
				}
			}
		}
		if err := t.after(h, how); err != nil {
			return err
		}
	}
	switch s.Op {
	case OConst:
		if s.Lit != nil && (s.Lit.Kind == core.KBool || s.Lit.Kind == core.KInt) {
			next.truth[s.Res[0]] = s.Lit.Int
		}
	case OEq, ONe:
		if a, ok := h.truth[s.Args[0]]; ok {
			if b, ok := h.truth[s.Args[1]]; ok {
				next.truth[s.Res[0]] = truth((a == b) == (s.Op == OEq))
			}
		}
	case ONot:
		if b, ok := h.truth[s.Args[0]]; ok {
			next.truth[s.Res[0]] = 1 - b
		}
	case OIf:
		b, sure := h.truth[s.Args[0]]
		for k, sub := range s.Sub {
			if sure && b != truth(k == 0) {
				continue
			}
			arm := h.copy()
			arm.truth[s.Args[0]] = truth(k == 0)
			arm.at = loc{sub, 0}
			t.ask(arm)
		}
		return nil
	case OLoop:
		in := h.copy()
		for j, a := range s.Args {
			in.flow(h, a, s.Sub[0].Params[j])
		}
		in.at = loc{s.Sub[0], 0}
		t.ask(in)
		return nil
	case OThe:
		next.flow(h, s.Args[0], s.Res[0])
	case OCall:
		p, _ := t.tg.Prims.Get(s.Name)
		if emit.IsNiche(s.Name) && h.is[s.Args[0]] {
			next.truth[s.Res[0]] = 0 // where it is the niche nothing was given, and the path owes nothing
			break
		}
		for i, a := range s.Args {
			if p.Takes[i] && h.is[a] {
				next.taken = callText(s)
			} else if (h.is[a] || h.part[a] && !PlantTakenPartKept) && !p.Pure && p.HostCall() && p.Lent(i).Keeps && !PlantTakenWhenKept {
				// {p ↦ _} is the whole of it: what a host may hold a part of is not the function's to give up
				what := "what"
				if d := t.w.def[a]; d != nil && d.Op == OFn {
					return fmt.Errorf("what %s gives is read by a function that %s keeps, which may run after it is given up: read it before, and let the function have what was read (ADR 0261)", t.by, callText(s))
				}
				if !h.is[a] {
					what = "a part of what"
				}
				return fmt.Errorf("%s %s gives is given to %s, which may keep a part of it, its declaration not saying `ensure %s' ↦ _`: it could not then be given up (ADR 0261)",
					what, t.by, callText(s), core.Spell(paramName(p, i)))
			}
		}
		t.makes(s, h, &next)
	default:
		for _, sub := range s.Sub { // a rule's body, or a function the host calls: run as often as it is
			reads, takes := t.mentions(sub, h)
			if takes != nil {
				return fmt.Errorf("%s takes what %s gives inside a function run more than once, or never: give it up where it was given (ADR 0261)", callText(takes), t.by)
			}
			if reads {
				if err := t.after(h, "read"); err != nil {
					return err
				}
				for _, v := range s.Res {
					next.part[v] = true
				}
			}
		}
		if s.Op == OCellSet && h.touches(s.Args[1:]) {
			next.part[s.Args[0]] = true
		}
		t.makes(s, h, &next)
	}
	t.ask(next)
	return nil
}

func truth(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// makes marks what a statement makes of what it is given.
func (t *takenCtx) makes(s *Stmt, h lockState, next *lockState) {
	if !h.touches(s.Args) || PlantTakenPart {
		return
	}
	p, ok := t.tg.Prims.Get(s.Name)
	for j, v := range s.Res {
		if t.w.mem(v) && !(s.Op == OCall && ok && p.Gives(j)) {
			next.part[v] = true
		}
	}
}

// flow says b is a, on from here.
func (h *lockState) flow(from lockState, a, b V) {
	delete(h.is, b)
	delete(h.part, b)
	delete(h.truth, b)
	if from.is[a] {
		h.is[b] = true
	}
	if from.part[a] {
		h.part[b] = true
	}
	if v, ok := from.truth[a]; ok {
		h.truth[b] = v
	}
}

// leave is the end of a region.
func (t *takenCtx) leave(h lockState) error {
	r := h.at.r
	if h.touches(r.Args) {
		if err := t.after(h, "read"); err != nil {
			return err
		}
	}
	switch r.T {
	case TUnreachable:
		return nil
	case TBranch:
		b, sure := h.truth[r.Cond]
		for k, sub := range []*Region{r.Then, r.Else} {
			if sure && b != truth(k == 0) {
				continue
			}
			arm := h.copy()
			arm.truth[r.Cond] = truth(k == 0)
			arm.at = loc{sub, 0}
			t.ask(arm)
		}
		return nil
	}
	of := t.owner[r]
	if of.r == nil { // the function's answer
		for _, a := range r.Args {
			if h.is[a] && t.said[a] {
				return nil
			}
			if h.is[a] && h.taken == "" && !PlantTakenIsKept {
				return fmt.Errorf("what %s gives leaves the function, which does not say so: `ensure r ↦ _` tells its caller to give it up (ADR 0261)", t.by)
			}
		}
		return t.kept(h)
	}
	s := stmtAt(of)
	next := h.copy()
	for v := range t.within[s] { // out of the statement its values have no name
		delete(next.is, v)
		delete(next.part, v)
		delete(next.truth, v)
	}
	to := s.Res
	next.at = loc{of.r, of.i + 1}
	if r.T == TContinue {
		to, next.at = s.Sub[0].Params, loc{s.Sub[0], 0}
	}
	for j, a := range r.Args {
		if j < len(to) {
			next.flow(h, a, to[j])
		}
	}
	if len(next.is) == 0 && next.taken == "" {
		return t.kept(next)
	}
	if len(next.is)+len(next.part) == 0 {
		return nil // taken, and nothing of it has a name
	}
	t.ask(next)
	return nil
}
