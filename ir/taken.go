package ir

import (
	"cmp"
	inorder "container/heap"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"slices"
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

// WHAT IT HOLDS (ADR 0292). `ensure k ↦ x`: k is new, and x, a table, is out until k is given up,
//
//	{x ↦ v}   k = hold(x)     {k ↦ x}  →  end(k)  {x ↦ v}
//
// so while k is held no store is made in x, by any of its names (out, below); x read is x as it was, for the host only reads it. That x's storage outlives k is release.go's: k is lent by x.
//
// IN A CELL THE HOST'S CALLS SHARE. A window's procedure keeps k from one message to a later one, in a slot of the program's state (core/slot.go). Of such a leaf the program keeps one sentence true wherever a function of its may begin, which is where each
// of them begins and ends and at each call that may run one: *the leaf is NULL, or it has what it names* (O'Hearn 2007's resource invariant, the slot the resource). So
//
//	a store of what was given    is a move: the function has it no more, and what the leaf had is in hand, to be given up as anything given is
//	giving up what a leaf names  is refused until the leaf names something else
//	a name read out of it        is good until the next call that may run the program's functions: one of them may end it
//
// Every function that touches the leaf has to keep it, so it is asked of all of them, and of a leaf that no function gives anything to or takes anything from it is asked of none (cellSays).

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
	_, err := checkTaken(tg, f)
	return err
}

// checkTaken is CheckTaken with how many states it walked.
func checkTaken(tg *emit.Target, f *Func) (int, error) { return checkTakenIn(tg, f, mostWays) }

// checkTakenIn is checkTaken with no more than so many states to a walk.
func checkTakenIn(tg *emit.Target, f *Func, most int) (int, error) {
	var made, takes, mine []loc
	has := map[V]bool{}
	var cells []string // the slot leaves of a kind some call takes
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == ORequire && s.Claim != nil && s.Claim.Memory == GivenIt {
				mine, has[s.Args[0]] = append(mine, loc{r, i}), true
			}
			if s.Op != OCall {
				continue
			}
			if l, _ := leafAt(s); l != "" {
				if v := leafValue(s); v >= 0 && len(tg.TakenBy(f.Types[v])) > 0 && !slices.Contains(cells, l) {
					cells = append(cells, l)
				}
				continue
			}
			p, ok := tg.Prims.Get(s.Name)
			if !ok || !p.Tells() {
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
	if len(made)+len(takes)+len(cells)+len(mine) == 0 {
		return 0, nil
	}
	t := &takenCtx{tg: tg, f: f, most: most, w: whereItGoes(tg, f), owner: map[*Region]loc{}, within: map[*Stmt]map[V]bool{}, from: map[V][]V{}, said: map[V]bool{}, owns: map[string]bool{}, has: has}
	t.place(f.Body, loc{})
	t.propositions()
	for a, bs := range t.w.same {
		for _, b := range bs {
			if a != b {
				t.from[b] = append(t.from[b], a)
			}
		}
	}
	for _, at := range mine {
		if PlantTakenByABodyUnasked {
			break
		}
		s := stmtAt(at)
		t.when, t.answer, t.slot, t.mine = s.Claim.When, 0, false, true
		if t.when != nil {
			t.answer = s.Args[1]
		}
		err := t.pathsOf(at, s.Args[0], nil, "what it is given to give up")
		if err != nil && t.when == nil {
			if where := t.takenWhere(at, s.Args[0]); where != nil {
				where.error, err = err, where
			}
		}
		t.mine = false
		if err != nil {
			return t.asked, err
		}
	}
	for _, at := range takes {
		if err := t.known(stmtAt(at)); err != nil {
			return t.asked, err
		}
	}
	for _, at := range made {
		s := stmtAt(at)
		p, _ := tg.Prims.Get(s.Name)
		for j, v := range s.Res {
			if p.Gives(j) && len(tg.TakenBy(f.Types[v])) > 0 {
				t.when, t.answer, t.slot = p.When, 0, false
				if p.When != nil {
					t.answer = s.Args[len(s.Args)-1]
				}
				if u, ok := p.NewUnder[j]; ok && !PlantBodyGivesAlways {
					t.when, t.answer, t.slot = u.When, s.Res[u.Answer], true
				}
				if err := t.paths(at, v, t.holds(s, p, j)); err != nil {
					return t.asked, err
				}
			}
		}
	}
	return t.asked, t.cells(cells)
}

// holds are the names of the tables answer j of a call holds: each as it was given, and what it is a π of, which is what a store outside the π's region writes.
func (t *takenCtx) holds(s *Stmt, p emit.Prim, j int) map[V]bool {
	out := map[V]bool{}
	for i, k := range p.Holding {
		if k >= 0 && k != j || PlantHeldTableWritten {
			continue
		}
		t.held = core.Spell(paramName(p, i))
		for v, more := s.Args[i], true; more; v, more = t.alias[v] {
			out[v] = true
		}
	}
	return out
}

// PlantHeldTableWritten forgets that what a call answered holds the table it was given (TestATableIsHeldUntilItsHolderEnds).
var PlantHeldTableWritten bool

// leafAt is the slot leaf a statement reads or writes, and which.
func leafAt(s *Stmt) (leaf, op string) {
	if s.Op != OCall {
		return "", ""
	}
	if n, k, op, ok := slotLeafOf(s.Name); ok && (op == "get" || op == "set") {
		return core.SlotLeafName(n, k, "leaf"), op
	}
	return "", ""
}

// leafValue is the value it reads or writes, or −1.
func leafValue(s *Stmt) V {
	if _, op := leafAt(s); op == "get" && len(s.Res) == 1 {
		return s.Res[0]
	} else if op == "set" && len(s.Args) > 0 {
		return s.Args[len(s.Args)-1]
	}
	return -1
}

// cellSays is what one function says of a slot's leaf: whether it gives it anything or takes anything out of it, and how it breaks the leaf's sentence, nil where it does not.
type cellSays struct {
	owns bool
	err  error
}

// cells asks each leaf's sentence of this function, and refuses it where some function of the program rests on it and some function breaks it.
func (t *takenCtx) cells(leaves []string) error {
	reg := regOf(t.tg)
	for _, l := range leaves {
		says := cellSays{t.owns[l], t.cell(l)}
		if PlantCellUnasked {
			says.err = nil
		}
		calleeMu.Lock()
		if reg.cells == nil {
			reg.cells = map[string]map[string]cellSays{}
		}
		if reg.cells[l] == nil {
			reg.cells[l] = map[string]cellSays{}
		}
		reg.cells[l][t.f.Name] = says
		owns, err := false, error(nil)
		for _, n := range slices.Sorted(maps.Keys(reg.cells[l])) {
			owns = owns || reg.cells[l][n].owns
			if e := reg.cells[l][n].err; e != nil && err == nil {
				err = e
			}
		}
		calleeMu.Unlock()
		if owns && err != nil {
			return err
		}
	}
	return nil
}

// PlantCellUnasked asks nothing of what the program's state has (TestWhatACellHasIsGivenUpOnce).
var PlantCellUnasked bool

// cell walks f with what leaf l has.
func (t *takenCtx) cell(l string) error {
	t.seen, t.todo, t.kind, t.by = map[[16]byte]bool{}, nil, "", "what a cell of the program's state had"
	t.decide = nil
	t.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if x, _ := leafAt(&r.Stmts[i]); x == l && t.kind == "" {
				t.kind = t.f.Types[leafValue(&r.Stmts[i])]
			}
		}
	})
	h := lockState{at: loc{t.f.Body, 0}, leaf: l, is: map[V]bool{}, part: map[V]bool{}, truth: map[V]int64{}, out: map[V]bool{}, asks: map[V]int64{}, stale: map[V]bool{}}
	if strings.HasPrefix(l, t.f.Name+"~slot") {
		h.none, h.begun = isNone, true // the function whose cell it is: nothing was put in it, and nothing can be before its own first store, for no other function is the host's yet (eval's hold)
	}
	t.ask(h)
	return t.walk()
}

// mayRun is whether a call may run a function of the program's, one the host keeps: any that is not pure, as for what is known of a cell (ADR 0133).
func (t *takenCtx) mayRun(s *Stmt) bool {
	if l, _ := leafAt(s); l != "" || isNull(s.Name) || strings.HasPrefix(s.Name, "#null:") {
		return false
	}
	p, ok := t.tg.Prims.Get(s.Name)
	return ok && !p.Pure && (p.HostCall() || p.Program || p.Kind == emit.ProcessKind)
}

// isNull is a test of a kind's value against the one that says none.
func isNull(name string) bool { return emit.IsNiche(name) || strings.HasPrefix(name, "#null?:") }

// put is what is stored in a leaf: whether it is NULL, and why it may not be, where it is not a gift.
func (t *takenCtx) put(x V) (none int8, err error) {
	none = isNone
	for _, r := range t.roots(x) {
		g := t.w.def[r]
		if g != nil && (g.Op == OZero || g.Op == OCall && strings.HasPrefix(g.Name, "#null:")) {
			continue
		}
		none = 0
		if g != nil && g.Op == OCall {
			if l, _ := leafAt(g); l != "" {
				continue
			}
			if p, _ := t.tg.Prims.Get(g.Name); p.Tells() {
				for j, v := range g.Res {
					if v == r && p.Gives(j) {
						g = nil
						break
					}
				}
				if g == nil {
					continue
				}
			}
		}
		return 0, fmt.Errorf("a cell of the program's state has what it names, to be given up by %s, and it is given what is %s (ADR 0292)", t.takers(), t.whose(r, g))
	}
	return none, nil
}

// What is known of whether a leaf is NULL.
const (
	isNone int8 = 1
	isSome int8 = 2
)

// cellStep is a statement as a leaf's walk sees it: done where it says all there is.
func (t *takenCtx) cellStep(h lockState, s *Stmt, next *lockState) (done bool, err error) {
	if s.Op != ORequire && s.Op != OAssume {
		for _, a := range s.Args {
			if h.stale[a] {
				return true, fmt.Errorf("what a cell of the program's state names is read out of it, and used after a call that may run another of the program's functions, which may give it up: read the cell again, or take it out, `:= 'none`, before it is used (ADR 0292)")
			}
		}
	}
	for _, sub := range s.Sub {
		if s.Op == OIf || s.Op == OLoop {
			break
		}
		var in func(r *Region)
		in = func(r *Region) {
			for i := range r.Stmts {
				if l, op := leafAt(&r.Stmts[i]); l == h.leaf && op == "set" && err == nil {
					err = fmt.Errorf("a cell of the program's state that has a %s is written in a function run more than once, or never (ADR 0292)", core.ShowSet(t.kind))
				}
				for _, b := range r.Stmts[i].Sub {
					in(b)
				}
			}
			if r.T == TBranch {
				in(r.Then)
				in(r.Else)
			}
		}
		in(sub)
	}
	if err != nil || s.Op != OCall {
		return false, err
	}
	switch l, op := leafAt(s); {
	case op == "get" && l == h.leaf:
		next.is[s.Res[0]] = true
		return true, nil
	case op == "set" && l == h.leaf:
		x := leafValue(s)
		if h.is[x] {
			return true, nil // its own again
		}
		none, err := t.put(x)
		if err != nil {
			return true, err
		}
		if h.none != isNone {
			if len(h.is) == 0 {
				return true, fmt.Errorf("a cell of the program's state is written over, and it may have a %s that is then given up by nobody: ask what it has first, `case … { 'some(p) -> …; 'none -> … }`, after the last call that may run another of the program's functions (ADR 0292)", core.ShowSet(t.kind))
			}
			hand := next.copy()
			hand.leaf, hand.asks = "", map[V]int64{}
			t.ask(hand)
		}
		next.is, next.part, next.asks, next.none, next.begun = map[V]bool{}, map[V]bool{}, map[V]int64{}, none, false
		return true, nil
	case op == "set" && h.is[leafValue(s)]:
		return true, fmt.Errorf("what one cell of the program's state has is put in another, and is then in two: take it out of the first, `:= 'none` (ADR 0292)")
	case isNull(s.Name) && h.is[s.Args[0]]:
		if h.none != 0 {
			next.learn(t, s.Res[0], truth(h.none == isNone))
		} else {
			next.asks[s.Res[0]] = 1
		}
		return true, nil
	}
	p, _ := t.tg.Prims.Get(s.Name)
	for i, a := range s.Args {
		if p.Takes[i] && h.is[a] {
			return true, fmt.Errorf("%s takes what a cell of the program's state still names: a function the host calls may run and read it there. Take it out first, `:= 'none`, and give it up then (ADR 0292)", t.named(s))
		}
	}
	t.makes(s, h, next)
	if t.mayRun(s) && !h.begun && !PlantCellNamesLast {
		for _, m := range []map[V]bool{next.is, next.part} {
			for v := range m {
				next.stale[v] = true
			}
		}
		next.is, next.part, next.asks, next.none = map[V]bool{}, map[V]bool{}, map[V]int64{}, 0
	}
	return true, nil
}

// PlantCellNamesLast takes a name read out of the program's state to be good after a call that may run its functions (TestWhatACellHasIsGivenUpOnce).
var PlantCellNamesLast bool

type takenCtx struct {
	most   int        // the states a walk may have
	coarse bool       // this walk forgets what a loop's end rests on (pathsOf)
	slot   bool       // the answer is under the tag of a sum, whose slot is none in the other arms
	mine   bool       // what is followed is what a body is given to give up
	probe  *givenEnds // where it is given up is being found, and not asked (takenWhere)
	has    map[V]bool // the parameters a body is given to give up (bodygives.go)
	tg     *emit.Target
	f      *Func
	w      *goesTo
	owner  map[*Region]loc      // the statement a region is of; the function's body has none
	within map[*Stmt]map[V]bool // what is defined inside a statement
	from   map[V][]V            // a value to those it is, by a π, a loop or a join
	when   emit.When            // the answers what is asked of was given under, and the name of the answer (emit/givenwhen.go)
	answer V
	asked  int                      // how many states were walked
	reads  *lastRead                // where each value is last read
	says   map[V]asProposition      // what each comparison says, by the first that says it (takenprop.go)
	often  map[V]int                // how many comparisons say what one does
	uses   map[V]int                // how many times each value is read
	ended  map[*Stmt]bool           // the loops seen to end
	decide map[V]bool               // the values that decide what becomes of what is being followed, nil where a cell is
	alias  map[V]V                  // a π to what it renames
	owns   map[string]bool          // the slot leaves it gives something to, or takes something out of
	said   map[V]bool               // what the function says it gives, `ensure r ↦ _`
	seen   map[[16]byte]bool        // the states asked, each by its digest
	meets  bool                     // paths that left it alike are one (meet)
	knew   map[[16]byte]map[V]int64 // and what is known where they meet
	waits  map[[16]byte]lockState   // those that are to be walked
	next   metPlaces                // in this order
	todo   []lockState
	kind   string // the set of what was given
	held   string // the table it holds, as the declaration names it
	by     string // it, for a message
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
		if t.alias == nil {
			t.alias = map[V]V{}
		}
		t.alias[p.V] = p.Of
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

// PlantAnswerIsItsArgument has what a call answers its program's to give up where what it was given is, as before (TestWhatACallAnswersIsNotGiven).
var PlantAnswerIsItsArgument bool

// owners are what v is, one of them on each path, for whether v is the function's to give up. TO HAVE x IS NOT TO HAVE f(x) (drawdelete-2027-01-01): what a call answers may be what it was given, and is read after that is
// given up as that is (roots); but nothing says that it is, and only `ensure r ↦ _` says that it is the program's. So where roots goes on to the call's arguments, this stops at the call.
func (t *takenCtx) owners(v V) []V {
	if PlantAnswerIsItsArgument {
		return t.roots(v)
	}
	var out []V
	seen, todo := map[V]bool{v: true}, []V{v}
	for len(todo) > 0 {
		x := todo[0]
		todo = todo[1:]
		if g := t.w.def[x]; len(t.from[x]) == 0 || g != nil && g.Op == OCall && !t.w.itsArgument(g) {
			out = append(out, x)
			continue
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
		for _, r := range t.owners(a) {
			g := t.w.def[r]
			if g != nil && (g.Op == OZero || g.Op == OCall && strings.HasPrefix(g.Name, "#null:")) {
				continue // 'none's payload, which stands for nothing and is read on no path (sums.md): a program writes no zero of a host's kind, and what gives one up is under the test that it is there
			}
			if g != nil {
				if l, _ := leafAt(g); l != "" {
					t.owns[l] = true // what the program's state has, if it does (cells)
					continue
				}
			}
			var gp emit.Prim
			gives := false
			if g != nil && g.Op == OCall {
				gp, _ = t.tg.Prims.Get(g.Name)
				for j, v := range g.Res {
					gives = gives || v == r && gp.Tells() && gp.Gives(j)
				}
			}
			if !gives {
				if PlantTakenIsAnyones {
					continue
				}
				if at := slices.Index(t.f.Params, r); at >= 0 && !t.pairs(s, i) {
					if t.has[r] {
						continue
					}
					return &TakesUnsaid{at, fmt.Sprintf("%s takes %s, `where %s ↦ _`, and it is %s: only what a call gave the function, `ensure r ↦ _`, is its to give up (ADR 0261)", t.named(s), x, x, t.whose(r, g))}
				}
				return fmt.Errorf("%s takes %s, `where %s ↦ _`, and it is %s: only what a call gave the function, `ensure r ↦ _`, is its to give up (ADR 0261)", t.named(s), x, x, t.whose(r, g))
			}
			// THE PAIR: what is given of an object is taken with it, GlobalLock(h) and GlobalUnlock(h, p). An argument of both, of one kind, is one value.
			for k, b := range s.Args {
				for m, c := range g.Args {
					if k == i || PlantTakenOfAnother || !t.w.object(b) || t.f.Types[b] != t.f.Types[c] {
						continue
					}
					if rb, rc := t.roots(b), t.roots(c); len(rb) != 1 || len(rc) != 1 || !t.one(rb[0], rc[0]) {
						return fmt.Errorf("%s takes %s, which %s gave of its %s, and its own %s is not known to be the same one (ADR 0261)", t.named(s), x, t.named(g),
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

// private reports a call that its module keeps to itself and that is no function of the host's.
func (t *takenCtx) private(s *Stmt) bool {
	name := emit.CallOf(strings.TrimPrefix(s.Name, "#host:"))
	p, ok := t.tg.Prims.Get(s.Name)
	i := strings.LastIndexByte(name, '.')
	return ok && p.CSym == "" && i > 0 && t.tg.Hides(name[:i], name[i+1:]) && !PlantPrivateNamed
}

// named is a call as a program knows it: a declaration its module keeps to itself is called by the host's function it is, which the program's writer may look up, `GetStdHandle` for windows/processenv's private `standard` (the book's finding 393).
func (t *takenCtx) named(s *Stmt) string {
	if s != nil && s.Op == OCall && !PlantPrivateNamed {
		name := emit.CallOf(strings.TrimPrefix(s.Name, "#host:"))
		if p, ok := t.tg.Prims.Get(s.Name); ok && p.CSym != "" {
			if i := strings.LastIndexByte(name, '.'); i > 0 && t.tg.Hides(name[:i], name[i+1:]) {
				return "the host's " + p.CSym
			}
		}
	}
	return callText(s)
}

// PlantTakenByABodyUnasked has a body told that it is given what it gives up, and does not ask that it does on every path (TestABodyGivesWhatItWasGiven).
var PlantTakenByABodyUnasked bool

// PlantEmptySlotUnknown forgets that a sum's slot is none in the arm of another tag (TestWhatABodyAnswersIsEnded).
var PlantEmptySlotUnknown bool

// pairs is whether s gives argument i up with another object, which it was given of: GlobalUnlock(h, p).
func (t *takenCtx) pairs(s *Stmt, i int) bool {
	for k, b := range s.Args {
		if k != i && t.w.object(b) {
			return true
		}
	}
	return false
}

// PlantPrivateNamed says a private declaration by its own name, as before (TestAPrivateDeclarationIsNamedByTheHosts).
var PlantPrivateNamed bool

// whose says where a value no call gave comes from.
func (t *takenCtx) whose(v V, made *Stmt) string {
	for made != nil && made.Op == OCall && len(made.Args) == 1 && t.private(made) { // windowsx's own cast of what SelectObject answers: it is what was cast that the program wrote
		v, made = made.Args[0], t.w.def[made.Args[0]]
	}
	for _, p := range t.f.Params {
		if p == v {
			return "its caller's"
		}
	}
	switch {
	case made == nil:
		return "not known to be its own"
	case made.Op == OCall:
		return "what " + t.named(made) + " answers, which does not say it gives it"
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
	out   map[V]bool  // the tables it holds, by the names they have here
	put   bool        // taken by being put in the program's state
	// of what a slot's leaf has, "" where it is in hand
	leaf  string
	begun bool        // it is before the first store of the function whose cell it is
	none  int8        // whether the leaf is NULL, isNone, isSome or not known
	asks  map[V]int64 // the truths that say so: its value where the leaf is NULL
	stale map[V]bool  // the names read out of it before a call that may have run a function of the program's
	// of what is given where the call succeeded alone (emit/givenwhen.go)
	answers map[V]bool // the names of the call's answer here
	knows   emit.When  // what this path has learned of it
	void    bool       // the call gave nothing here
	full    bool       // it was asked whether it is none, and is not
}

func (h lockState) key() [16]byte {
	var b strings.Builder
	fmt.Fprintf(&b, "%p %d %s %v %s %d %v %v %v %v", h.at.r, h.at.i, h.taken, h.put, h.leaf, h.none, h.begun, h.knows, h.void, h.full)
	set := func(m map[V]bool) map[V]int64 {
		out := map[V]int64{}
		for v := range m {
			out[v] = 1
		}
		return out
	}
	for _, m := range []map[V]int64{set(h.is), set(h.part), h.truth, set(h.out), h.asks, set(h.stale), set(h.answers)} {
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
	d := sha256.Sum256([]byte(b.String())) // written out, the states of one game were 20 GB (takenways-2026-12-29)
	return [16]byte(d[:16])
}

func (h lockState) copy() lockState {
	h.is, h.part, h.truth = maps.Clone(h.is), maps.Clone(h.part), maps.Clone(h.truth)
	h.out, h.asks, h.stale, h.answers = maps.Clone(h.out), maps.Clone(h.asks), maps.Clone(h.stale), maps.Clone(h.answers)
	return h
}

func (t *takenCtx) ask(h lockState) {
	t.forget(h)
	if h.leaf == "" && h.taken != "" && len(h.is)+len(h.part) == 0 && !(h.put && len(h.out) > 0) && !PlantTakenForgetsNothing {
		return // taken, and nothing after reads it
	}
	if t.meets {
		t.meet(h)
		return
	}
	if k := h.key(); !t.seen[k] {
		t.seen[k] = true
		t.asked++
		t.todo = append(t.todo, h)
	}
}

// meet brings h together with the paths that came to its place before, where what was given is as it is on them: they know what all of them know, and false where that was known already.
//
// TWO PATHS THAT LEAVE IT ALIKE ARE ONE, AND KNOW WHAT BOTH KNOW (Das, Lerner and Seigle, ESP, 2002). Each kept what it had chosen, and k choices made while a thing is held were 2^k states: a game of two fonts, with a menu that loads a third, was refused for
// having more than 262,144 (the raylib session's wall 62). What they differ in is kept where it says what became of the thing, since it is another then on each. Every time one comes here what is known is less, so each place is walked at most once for each truth it
// knew, and to know less adds paths and takes none away.
//
// A PLACE IS WALKED WHEN WHAT COMES BEFORE IT IN THE TEXT HAS BEEN, so where two arms meet both have come. Taken as they were found, one game's places were walked 32 times each, a truth fewer each time.
func (t *takenCtx) meet(h lockState) {
	all := h.truth
	h.truth = nil
	k := h.key()
	if known, was := t.knew[k]; was {
		both := map[V]int64{}
		for v, b := range known {
			if x, ok := all[v]; ok && x == b {
				both[v] = b
			}
		}
		if len(both) == len(known) {
			return
		}
		all = both
	}
	t.knew[k], h.truth = all, all
	if _, waits := t.waits[k]; !waits {
		inorder.Push(&t.next, metAt{t.reads.at[h.at], t.asked, k})
		t.asked++
	}
	t.waits[k] = h
}

// metAt is a place to be walked: its number in the text, and what was given is as its digest says.
type metAt struct {
	at, nth int
	of      [16]byte
}

type metPlaces []metAt

func (q metPlaces) Len() int           { return len(q) }
func (q metPlaces) Less(i, j int) bool { return cmp.Or(q[i].at-q[j].at, q[i].nth-q[j].nth) < 0 }
func (q metPlaces) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *metPlaces) Push(x any)        { *q = append(*q, x.(metAt)) }
func (q *metPlaces) Pop() any {
	x := (*q)[len(*q)-1]
	*q = (*q)[:len(*q)-1]
	return x
}

// walkMet walks each place, where what was given is as it is there, with what all the paths to it know.
func (t *takenCtx) walkMet() error {
	for from := t.asked; len(t.next) > 0; {
		if t.asked-from > t.most && !PlantWaysUnbounded {
			return tooManyWays{t.by, t.most}
		}
		k := inorder.Pop(&t.next).(metAt).of
		h := t.waits[k]
		delete(t.waits, k)
		if err := t.step(h.copy()); err != nil {
			return err
		}
	}
	return nil
}

// lastRead says where each value is last mentioned: a place's number is its order in the function's text, and what a loop reads of outside it is read until the loop ends, by its next round.
type lastRead struct {
	at   map[loc]int
	last map[V]int
}

func readLast(f *Func, rep func(V) V) *lastRead {
	l := &lastRead{at: map[loc]int{}, last: map[V]int{}}
	def, n := map[V]int{}, 0
	type round struct {
		from int
		of   []V
	}
	var in []*round
	var read func(vs ...V)
	read = func(vs ...V) {
		for _, v := range vs {
			if g := rep(v); g != v { // what is known of it is kept of the one it says again
				read(g)
			}
			l.last[v] = max(l.last[v], n)
			for _, r := range in {
				if def[v] < r.from {
					r.of = append(r.of, v)
					break
				}
			}
		}
	}
	made := func(vs ...V) {
		for _, v := range vs {
			def[v] = n
		}
	}
	var region func(r *Region)
	region = func(r *Region) {
		n++
		made(r.Params...)
		n++ // its π are read as its first statement is come to (step)
		for _, p := range r.Pis {
			read(p.Of)
			made(p.V)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if i > 0 {
				n++
			}
			l.at[loc{r, i}] = n
			read(s.Args...)
			if s.Op != OIf && len(s.Sub) > 0 {
				in = append(in, &round{from: n})
			}
			for _, b := range s.Sub {
				region(b)
			}
			if s.Op != OIf && len(s.Sub) > 0 {
				of := in[len(in)-1].of
				in = in[:len(in)-1]
				read(of...)
			}
			made(s.Res...)
		}
		if len(r.Stmts) > 0 {
			n++
		}
		l.at[loc{r, len(r.Stmts)}] = n
		read(r.Args...)
		if r.T == TBranch {
			read(r.Cond)
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	return l
}

// forget takes out of a state what no later place can ask: a value nothing reads from here on, and the truth of one that decides nothing about what was given (deciding). Two states that differ in that alone are one state, for every verdict after them is the same. Kept, they were 2^k after k choices, each choice's answer telling two apart (views-2026-12-26). What was given is not
// forgotten before it is taken, nor what a cell has.
func (t *takenCtx) forget(h lockState) {
	if PlantTakenForgetsNothing {
		return
	}
	if t.reads == nil {
		t.reads = readLast(t.f, t.rep)
	}
	n := t.reads.at[h.at]
	dead := func(v V) bool { return t.reads.last[v] < n }
	maps.DeleteFunc(h.truth, func(v V, _ int64) bool { return dead(v) || t.decide != nil && !t.decide[v] })
	maps.DeleteFunc(h.asks, func(v V, _ int64) bool { return dead(v) })
	for _, m := range []map[V]bool{h.part, h.out, h.stale} {
		maps.DeleteFunc(m, func(v V, _ bool) bool { return dead(v) })
	}
	if h.leaf == "" && h.taken != "" {
		maps.DeleteFunc(h.is, func(v V, _ bool) bool { return dead(v) })
	}
}

// deciding are the values that decide what becomes of what was given, v, and of the tables it holds: the cone of influence of the choices about it, a least fixed point (Weiser's slice, 1981; Clarke, Grumberg and Peled, Model Checking, §13.1). A choice is about it where an arm has a name that may be its, or comes to no end, or where what the choice makes decides; and what such a choice is made on decides, with what that is computed of.
// A choice in a loop's end is the loop's, for it says whether there is another round, and is about it always: a loop that never ends is an arm that comes to no end. So a truth outside the cone changes no verdict: whichever arm is walked, the same is done to v.
func (t *takenCtx) deciding(v V, holds map[V]bool) map[V]bool {
	near := map[V]bool{v: true}
	maps.Copy(near, holds)
	out := map[V]bool{}
	more := true
	mark := func(m map[V]bool, vs ...V) {
		for _, v := range vs {
			if !m[v] {
				m[v], more = true, true
			}
		}
	}
	decides := func(vs ...V) {
		for _, v := range vs {
			mark(out, t.rep(v))
		}
	}
	has := func(m map[V]bool, vs []V) bool { return slices.ContainsFunc(vs, func(v V) bool { return m[v] }) }
	// give is a join: what was given flows down it, and what decides flows up
	give := func(as, to []V) {
		for i, a := range as {
			if i < len(to) {
				if near[a] {
					mark(near, to[i])
				}
				if out[to[i]] {
					decides(a)
				}
			}
		}
	}
	// region answers whether r is about it; the choices in its end are gathered in conds
	var region func(r *Region, yields, conts []V, conds *[]V) bool
	region = func(r *Region, yields, conts []V, conds *[]V) bool {
		about := has(near, r.Args) || r.T == TUnreachable && !t.coarse
		for _, p := range r.Pis {
			give([]V{p.Of}, []V{p.V})
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			here := has(near, s.Args)
			switch s.Op {
			case OIf:
				var in []V
				for _, b := range s.Sub {
					here = region(b, s.Res, nil, &in) || here
				}
				if here || has(out, s.Res) {
					decides(s.Args[0])
					decides(in...)
				}
			case OLoop:
				var in []V
				give(s.Args, s.Sub[0].Params)
				here = region(s.Sub[0], s.Res, s.Sub[0].Params, &in) || here
				// it may come to no end, and what a walk knows of its truths says so: Weiser's slice alone keeps no such loop
				here = here || !t.ends(s) && !PlantLoopsAllEnd && !t.coarse
				if (here || has(out, s.Res)) && !t.coarse {
					decides(in...)
				}
			default:
				for _, b := range s.Sub {
					var in []V
					here = region(b, nil, nil, &in) || here
				}
				if s.Op == OCall && here {
					if p, ok := t.tg.Prims.Get(s.Name); ok {
						for i, u := range p.TakesUnder { // whether it is taken there
							if near[s.Args[i]] {
								decides(s.Args[u.Answer])
							}
						}
					}
				}
				if here {
					for _, v := range s.Res {
						if t.w.mem(v) || s.Op == OThe {
							mark(near, v)
						}
					}
				}
				if slices.ContainsFunc(s.Res, func(v V) bool { return out[t.rep(v)] }) {
					decides(s.Args...)
				}
				if here && t.coarse && !PlantReadingDecides {
					here = !t.onlyReads(s, near)
				}
			}
			about = about || here
		}
		switch r.T {
		case TYield, TBreak:
			give(r.Args, yields)
		case TContinue:
			give(r.Args, conts)
		case TBranch:
			*conds = append(*conds, r.Cond)
			about = region(r.Then, yields, conts, conds) || about
			about = region(r.Else, yields, conts, conds) || about
		}
		return about
	}
	for more {
		more = false
		var in []V
		region(t.f.Body, nil, nil, &in)
		decides(in...)
	}
	return out
}

// onlyReads is whether a statement reads what was given and leaves it as it was: whether it runs or not, who gives it up is the same, and only what is read after it was given up is another verdict. So the walk that knows less forgets
// what chose it, and another name it makes of it is about it where that name leaves the arm (the region's ends): letters drawn where five numbers of the game said so, each kept between two ends, were 565,405 states of a font that is given up after the loop (the raylib session's wall 47).
func (t *takenCtx) onlyReads(s *Stmt, near map[V]bool) bool {
	if s.Op == ORequire || s.Op == OCellRef {
		return true
	}
	if len(s.Sub) > 0 || s.Op != OCall {
		return false
	}
	p, ok := t.tg.Prims.Get(s.Name)
	if !ok || len(p.TakesUnder) > 0 {
		return false
	}
	for i, a := range s.Args {
		if near[a] && p.Takes[i] {
			return false
		}
	}
	return true
}

// PlantReadingDecides has it remember what chose a reading, as before (TestWhatChoosesAReadingIsForgotten).
var PlantReadingDecides bool

// PlantPathsNeverMeet follows each path by itself, as before (TestPathsThatLeaveItAlikeAreOne).
var PlantPathsNeverMeet bool

// PlantOneWalk walks once, keeping what every loop's end rests on, as before (TestALoopsChoicesAreForgottenFirst).
var PlantOneWalk bool

// PlantTakenForgetsNothing keeps every truth a path has met, as before (TestWhatIsTakenIsAskedOnce).
var PlantTakenForgetsNothing bool

// paths walks every path from the call at `at`, which gives v.
func (t *takenCtx) paths(at loc, v V, holds map[V]bool) error {
	return t.pathsOf(at, v, holds, "what "+t.named(stmtAt(at))+" gives")
}

// IT IS WALKED TWICE AT MOST, FIRST KNOWING LESS. To forget a truth adds paths and takes none away, so what holds of every path of the coarse walk holds of every path there is, and only its refusal is no answer (Clarke,
// Grumberg, Jha, Lu and Veith, abstraction refined by a refusal, 2000). What the coarse one forgets is what a loop's end rests on, which is all that a round computes where the round decides whether another comes: ten
// cells written while a file is held were 2^10 states and more, for a file closed after the loop whichever way they went.
func (t *takenCtx) pathsOf(at loc, v V, holds map[V]bool, by string) error {
	if PlantTakenForgetsNothing || PlantOneWalk {
		return t.pathsKnowing(at, v, holds, by)
	}
	owns := maps.Clone(t.owns)
	if t.probe == nil && !PlantPathsNeverMeet {
		t.meets = true
		err := t.pathsKnowing(at, v, maps.Clone(holds), by)
		t.meets = false
		if err == nil {
			return nil
		}
		t.owns = maps.Clone(owns)
	}
	t.coarse = true
	err := t.pathsKnowing(at, v, maps.Clone(holds), by)
	t.coarse = false
	if err == nil {
		return nil
	}
	if errors.As(err, new(tooManyWays)) { // the walk that knows more has as many
		return err
	}
	t.owns = owns
	full := t.pathsKnowing(at, v, holds, by)
	if errors.As(full, new(tooManyWays)) {
		return fmt.Errorf("%w. Which of the program's paths come there is not known: there are more than %d", err, t.most)
	}
	return full
}

// A WALK HAS SO MANY STATES AND NO MORE, and then the program is refused by what the walk that knows less says, whose refusal is one of a program that may be right and never the reverse. Its states are the sets of what is remembered,
// 2^k of k truths: a compile of a game of 1,260 lines held 25.7 GB of them, and the machine with it (takenways-2026-12-29).
const mostWays = 1 << 18

// tooManyWays is a walk that was stopped.
type tooManyWays struct {
	by   string
	most int
}

func (e tooManyWays) Error() string {
	return fmt.Sprintf("%s is not followed on every path: there are more than %d, each a choice made while it is held. Hold it for less of the program, or make what chooses there a definition of its own", e.by, e.most)
}

// PlantWaysUnbounded walks them all, as before (TestAWalkOfTooManyWaysIsStopped).
var PlantWaysUnbounded bool

func (t *takenCtx) pathsKnowing(at loc, v V, holds map[V]bool, by string) error {
	t.seen, t.todo, t.kind, t.by = map[[16]byte]bool{}, nil, t.f.Types[v], by
	t.knew, t.waits, t.next = map[[16]byte]map[V]int64{}, map[[16]byte]lockState{}, nil
	t.decide = t.deciding(v, holds)
	h := lockState{at: loc{at.r, at.i + 1}, is: map[V]bool{v: true}, part: map[V]bool{}, truth: map[V]int64{}, out: holds, asks: map[V]int64{}, stale: map[V]bool{}, answers: map[V]bool{}}
	if t.probe != nil || t.when != nil && !PlantGivenAlways {
		h.answers[t.answer] = true
	}
	t.ledTo(&h)
	t.ask(h)
	return t.walk()
}

func (t *takenCtx) walk() error {
	if t.meets {
		return t.walkMet()
	}
	for len(t.todo) > 0 {
		if len(t.seen) > t.most && !PlantWaysUnbounded {
			return tooManyWays{t.by, t.most}
		}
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
	if h.put {
		return fmt.Errorf("%s is %s after it is put in a cell of the program's state, which has it from there on: use it before, or take it out of the cell, `:= 'none` (ADR 0292)", t.by, how)
	}
	return fmt.Errorf("%s is %s after %s, which takes it, `where p ↦ _`: it is read before that call, and given up once (ADR 0261)", t.by, how, h.taken)
}

func (t *takenCtx) kept(h lockState) error {
	if h.taken != "" || h.void || PlantTakenIsKept {
		return nil
	}
	if t.probe != nil {
		t.probe.kept, t.probe.keeps = t.probe.join(t.probe.kept, t.probe.keeps, h.knows), true
		return nil
	}
	return fmt.Errorf("%s is not given up on every path: %s takes it, `where p ↦ _` (ADR 0261)", t.by, t.takers())
}

// takers are the calls that end the kind of what was given, for a message.
func (t *takenCtx) takers() string {
	var out []string
	for _, n := range t.tg.EndedBy(t.kind) {
		if n := core.ShowName(emit.CallOf(n)); !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return strings.Join(out, " or ")
}

func (t *takenCtx) step(h lockState) error {
	r := h.at.r
	if h.at.i == 0 {
		for _, p := range r.Pis {
			for _, m := range []map[V]bool{h.is, h.part, h.out, h.stale} {
				if m[p.Of] {
					m[p.V] = true
				}
			}
			if h.answers[p.Of] {
				h.answers[p.V] = true
				h.learns(t, p)
			}
			if b, ok := h.asks[p.Of]; ok {
				h.asks[p.V] = b
			}
			if b, ok := h.truthOf(t, p.Of); ok {
				h.learn(t, p.V, b)
			}
		}
	}
	if h.at.i == len(r.Stmts) {
		return t.leave(h)
	}
	s := &r.Stmts[h.at.i]
	next := h
	next.at.i++
	if h.taken == "" || h.put {
		if err := t.writesHeld(h, s); err != nil {
			return err
		}
	}
	if h.leaf != "" {
		if done, err := t.cellStep(h.copy(), s, &next); err != nil {
			return err
		} else if done {
			t.ask(next)
			return nil
		}
	}
	if h.touches(s.Args) && !(s.Op == ORequire || s.Op == OAssume) {
		how := "read"
		if p, ok := t.tg.Prims.Get(s.Name); ok && s.Op == OCall {
			for i, a := range s.Args {
				if p.Takes[i] && h.is[a] {
					how = "given up again, by " + t.named(s) + ","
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
		if a, ok := h.truthOf(t, s.Args[0]); ok {
			if b, ok := h.truthOf(t, s.Args[1]); ok {
				next.learn(t, s.Res[0], truth((a == b) == (s.Op == OEq)))
			}
		}
		for k := range 2 {
			if a, ok := h.asks[s.Args[k]]; ok {
				if b, ok := h.truthOf(t, s.Args[1-k]); ok && (b == 0 || b == 1) {
					next.asks[s.Res[0]] = truth((a == b) == (s.Op == OEq))
				}
			}
		}
	case ONot:
		if b, ok := h.truthOf(t, s.Args[0]); ok {
			next.learn(t, s.Res[0], 1-b)
		}
		if b, ok := h.asks[s.Args[0]]; ok {
			next.asks[s.Res[0]] = 1 - b
		}
	case OIf:
		b, sure := h.truthOf(t, s.Args[0])
		for k, sub := range s.Sub {
			if sure && b != truth(k == 0) {
				continue
			}
			arm := h.copy()
			arm.chosen(t, s.Args[0], truth(k == 0))
			arm.at = loc{sub, 0}
			t.ask(arm)
		}
		return nil
	case OLoop:
		in := h.copy()
		for j, a := range s.Args {
			in.flow(t, h, a, s.Sub[0].Params[j])
		}
		in.at = loc{s.Sub[0], 0}
		t.ask(in)
		return nil
	case OThe:
		next.flow(t, h, s.Args[0], s.Res[0])
	case OCall:
		p, _ := t.tg.Prims.Get(s.Name)
		if isNull(s.Name) && h.is[s.Args[0]] {
			next.learn(t, s.Res[0], 0) // where it is the niche nothing was given, and the path owes nothing
			next.full = true
			break
		}
		if l, op := leafAt(s); op == "set" && h.is[leafValue(s)] {
			next.taken, next.put, t.owns[l] = t.named(s), true, true
			break
		}
		if len(p.TakesUnder) > 0 {
			if apart, err := t.apart(h, s, p); err != nil {
				return err
			} else if len(apart) > 0 { // some of what is known has it taken and some not: each by itself
				for _, one := range apart {
					t.ask(one)
				}
				return nil
			}
		}
		for i, a := range s.Args {
			if p.Takes[i] && h.is[a] && t.takesHere(h, s, p, i) {
				if t.mine && t.when != nil && len(h.knows.Outside(t.when)) > 0 && !PlantTakenWhateverTheTag {
					return fmt.Errorf("%s takes %s where nothing says that it was given: ask first (ADR 0261)", t.named(s), t.by)
				}
				if t.probe != nil {
					t.probe.taken, t.probe.takes = t.probe.join(t.probe.taken, t.probe.takes, h.knows), true
				}
				if h.void && (!t.slot || !h.full || PlantEmptySlotUnknown) { // a slot that is empty and is not none is on no path
					return fmt.Errorf("%s takes %s where that call says it did not succeed, and gave nothing: give it up where it did (ADR 0306)", t.named(s), t.by)
				}
				next.taken = t.named(s)
				next.out = map[V]bool{} // what it held is the program's again
				if t.tg.GivenAnew(s.Name) && !PlantCellHoldsTheOld {
					// A STRUCT WRITTEN IN PLACE, `where t.id ↦ _ ensure t'.id ↦ _`: the cell it crossed in has another there now
					maps.DeleteFunc(next.part, func(v V, _ bool) bool {
						d := t.w.def[v]
						return d != nil && d.Op == OCellRef && slices.Contains(d.Args, a)
					})
				}
			} else if (h.is[a] || h.part[a] && !PlantTakenPartKept) && (p.HostCall() || p.Program) && p.Left(i) == emit.LeftAnyone && !PlantTakenWhenKept {
				// {p ↦ _} is the whole of it: what a host may hold a part of is not the function's to give up
				what := ""
				if d := t.w.def[a]; d != nil && d.Op == OFn {
					return fmt.Errorf("%s is read by a function that %s keeps, which may run after it is given up: read it before, and let the function have what was read (ADR 0261)", t.by, t.named(s))
				}
				if !h.is[a] {
					what = "a part of "
				}
				return fmt.Errorf("%s%s is given to %s, which may keep a part of it, its declaration not saying `ensure %s' ↦ _`: it could not then be given up (ADR 0261)",
					what, t.by, t.named(s), core.Spell(paramName(p, i)))
			}
			if d := t.w.def[a]; d != nil && d.Op == OCellRef && !PlantTakenWhenKept {
				for j, x := range d.Args {
					if h.is[x] && t.tg.KeepsPart(p, i, j) {
						return fmt.Errorf("%s is given to %s in a struct, which may keep it, its declaration not saying `ensure %s' ↦ _`: it could not then be given up (ADR 0305)", t.by, t.named(s), core.Spell(paramName(p, i)))
					}
				}
			}
		}
		t.makes(s, h, &next)
	default:
		for _, sub := range s.Sub { // a rule's body, or a function the host calls: run as often as it is
			reads, takes := t.mentions(sub, h)
			if takes != nil {
				return fmt.Errorf("%s takes %s inside a function run more than once, or never: give it up where it was given (ADR 0261)", t.named(takes), t.by)
			}
			if reads {
				if err := t.after(h, "read"); err != nil {
					return err
				}
				for _, v := range s.Res {
					if s.Op != OTabulate || !ofNumbers(t.f.Types[v]) || PlantTableOfNumbersIsAPart {
						next.part[v] = true
					}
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

// PlantCellHoldsTheOld has the cell of a struct written in place hold what the call took of it still (TestWhatACStructOwns).
var PlantCellHoldsTheOld bool

// ofNumbers is a table whose entries are numbers or truths: filled here, it is storage of its own, and nothing of what its entries were read from is in it.
func ofNumbers(ty string) bool {
	e, ok := strings.CutPrefix(ty, "array ")
	return ok && (e == "int" || strings.HasPrefix(e, "int ") || e == "bool")
}

// PlantTableOfNumbersIsAPart takes a table filled by reading what was given for a part of it, as before (TestAKindEndsItself).
var PlantTableOfNumbersIsAPart bool

// learns takes what a choice says of the answer: where it is none that the claim is under, nothing was given (ADR 0306).
func (h *lockState) learns(t *takenCtx, p Pi) {
	c := t.w.def[p.Other]
	if p.Len || c == nil || c.Op != OConst || c.Lit == nil || c.Lit.Kind != core.KInt {
		return
	}
	k, ok := emit.Known(p.Rel, c.Lit.Int)
	if !ok {
		return
	}
	h.knows = h.knows.Meet(k)
	h.void = h.void || t.when.Excludes(h.knows)
}

// PlantGivenAlways hears no condition on what a call gives (TestWhatIsGivenWhereACallSucceeded).
var PlantGivenAlways bool

func truth(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// PlantPartGivenBack takes an answer for a part of what the call says it gives back whole, as before (TestATableIsHeldUntilItsHolderEnds).
var PlantPartGivenBack bool

// makes marks what a statement makes of what it is given.
func (t *takenCtx) makes(s *Stmt, h lockState, next *lockState) {
	if !h.touches(s.Args) || PlantTakenPart {
		return
	}
	p, ok := t.tg.Prims.Get(s.Name)
	// `x' ↦ _` says that no part of x is in the answer (given.go): a device read out of what carries it is the device. A table is a window all the same (emit/window.go)
	kept := !(s.Op == OCall && ok && p.HostCall()) || PlantPartGivenBack
	for i, a := range s.Args {
		kept = kept || (h.is[a] || h.part[a]) && p.Left(i) != emit.LeftBack && !holdsArg(p, i)
	}
	for j, v := range s.Res {
		if !kept && !strings.HasPrefix(t.f.Types[v], "array ") {
			continue
		}
		if t.w.mem(v) && !(s.Op == OCall && ok && p.Gives(j)) {
			next.part[v] = true
		}
	}
}

// chosen says a truth's value on this path.
func (h *lockState) chosen(t *takenCtx, c V, b int64) {
	h.learn(t, c, b)
	if a, ok := h.asks[c]; ok && h.leaf != "" {
		h.none = isSome
		if a == b {
			h.none = isNone
		}
	}
}

// holdsArg says that a call's answer holds what it is given as argument i, and the call keeps no more of it.
func holdsArg(p emit.Prim, i int) bool {
	_, ok := p.Holding[i]
	return ok
}

// PlantHeldEndedFirst lets an object that another holds be given up first (TestAnObjectIsHeldUntilItsHolderEnds).
var PlantHeldEndedFirst bool

// writesHeld refuses a store in a table that what was given holds, and the giving up of an object that it does.
func (t *takenCtx) writesHeld(h lockState, s *Stmt) error {
	if len(h.out) == 0 {
		return nil
	}
	refuse := func(how string) error {
		return fmt.Errorf("%s holds the table it was given, `ensure k ↦ %s`, and the table is %s before %s ends that: the host reads it until then. Write it after, or give the call a copy (ADR 0292)", t.by, t.held, how, t.takers())
	}
	switch s.Op {
	case OSet, OInsert:
		if h.out[s.Args[0]] {
			return refuse("written")
		}
	case OCall:
		p, _ := t.tg.Prims.Get(s.Name)
		for i, a := range s.Args {
			if h.out[a] && p.Takes[i] && !PlantHeldEndedFirst { // an object held, as a shortcut holds its thread's apartment
				return fmt.Errorf("%s holds what it was made from, `ensure k ↦ %s`, and %s gives that up before %s ends what holds it (ADR 0292)", t.by, t.held, t.named(s), t.takers())
			}
			if h.out[a] && !t.w.object(a) && (p.HostCall() && p.Writes(i) || i < len(p.Args) && core.IsBuffer(p.Args[i])) {
				return refuse("given to " + t.named(s) + ", which may write it,")
			}
		}
	}
	for _, b := range s.Sub {
		if s.Op == OIf || s.Op == OLoop {
			break
		}
		var err error
		var in func(r *Region)
		in = func(r *Region) {
			for i := range r.Stmts {
				if err == nil {
					err = t.writesHeld(h, &r.Stmts[i])
				}
				if op := r.Stmts[i].Op; op == OIf || op == OLoop {
					for _, b := range r.Stmts[i].Sub {
						in(b)
					}
				}
			}
			if r.T == TBranch {
				in(r.Then)
				in(r.Else)
			}
		}
		in(b)
		if err != nil {
			return err
		}
	}
	return nil
}

// flow says b is a, on from here.
func (h *lockState) flow(t *takenCtx, from lockState, a, b V) {
	delete(h.out, b)
	delete(h.stale, b)
	delete(h.asks, b)
	delete(h.answers, b)
	if from.answers[a] {
		h.answers[b] = true
	}
	if from.out[a] {
		h.out[b] = true
	}
	if from.stale[a] {
		h.stale[b] = true
	}
	if v, ok := from.asks[a]; ok {
		h.asks[b] = v
	}
	delete(h.is, b)
	delete(h.part, b)
	delete(h.truth, b)
	if from.is[a] {
		h.is[b] = true
	}
	if from.part[a] {
		h.part[b] = true
	}
	if v, ok := from.truthOf(t, a); ok {
		h.learn(t, b, v)
	}
}

// endsWell is whether a region that control never leaves ends the program with status 0: the end of a program that did what it was to do, and not a stop. WHAT IT WAS GIVEN IT HAS GIVEN UP THERE, as where `main` returns (ADR 0302). A windows
// program's `main` leaves by its own exit of 0, read as a stop is, and what it borrowed and kept was refused on Go and in a loop and not there. A program's `abandon`, a trap, an exit of any other status, owe nothing: the program is not where it was to end. PlantEndOwesNothing.
func (w *goesTo) endsWell(r *Region) bool {
	if r.T != TUnreachable || len(r.Stmts) == 0 || PlantEndOwesNothing {
		return false
	}
	s := &r.Stmts[len(r.Stmts)-1]
	if s.Op != OCall || len(s.Args) != 1 {
		return false
	}
	v := s.Args[0]
	if d := w.def[v]; d != nil && d.Op == OConst && d.Lit != nil {
		return d.Lit.Kind == core.KInt && d.Lit.Int == 0
	}
	// A STATUS THE RUN DECIDES may be 0, unless its fact says no: `ExitProcess(n mod 3)` was read as a stop, and what was open there was told to nobody
	if PlantRunsStatusStops || v < 0 || int(v) >= len(w.f.Types) || w.f.Types[v] != "int" && !strings.HasPrefix(w.f.Types[v], "int ") {
		return false
	}
	if w.facts == nil {
		w.facts = analyse(w.tg, w.f)
	}
	if int(v) >= len(w.facts) {
		return true
	}
	x := w.facts[v].v
	return !x.bot && (x.nlo || x.lo.sign() <= 0) && (x.phi || x.hi.sign() >= 0)
}

// PlantRunsStatusStops reads an exit whose status is not a constant as a stop, as before (TestAProgramThatEndsHasGivenBack).
var PlantRunsStatusStops bool

// PlantEndOwesNothing asks nothing of what is held where a program ends by an exit, as before (TestAProgramThatEndsHasGivenBack).
var PlantEndOwesNothing bool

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
		if h.leaf != "" || !t.w.endsWell(r) {
			return nil
		}
		return t.kept(h)
	case TBranch:
		b, sure := h.truthOf(t, r.Cond)
		for k, sub := range []*Region{r.Then, r.Else} {
			if sure && b != truth(k == 0) {
				continue
			}
			arm := h.copy()
			arm.chosen(t, r.Cond, truth(k == 0))
			arm.at = loc{sub, 0}
			t.ask(arm)
		}
		return nil
	}
	of := t.owner[r]
	if of.r == nil && h.leaf != "" {
		for _, a := range r.Args {
			if h.is[a] || h.part[a] || h.stale[a] {
				return fmt.Errorf("what a cell of the program's state has is answered by the function, and is then in two places: take it out of the cell, `:= 'none` (ADR 0292)")
			}
		}
		return nil // the leaf is as every function finds it
	}
	if of.r == nil { // the function's answer
		for i, a := range r.Args {
			if h.is[a] && t.said[a] && (t.tellsAt(i) || PlantBodySaysToNobody) {
				return nil
			}
			if h.is[a] && h.taken == "" && !PlantTakenIsKept {
				return &GivesUnsaid{i, t.by}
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
		delete(next.out, v)
		delete(next.stale, v)
		delete(next.asks, v)
	}
	to := s.Res
	next.at = loc{of.r, of.i + 1}
	if r.T == TContinue {
		to, next.at = s.Sub[0].Params, loc{s.Sub[0], 0}
	}
	for j, a := range r.Args {
		if j < len(to) {
			next.flow(t, h, a, to[j])
		}
	}
	if next.leaf == "" && len(next.is) == 0 && next.taken == "" {
		return t.kept(next)
	}
	if next.leaf == "" && len(next.is)+len(next.part) == 0 && !(next.put && len(next.out) > 0) {
		return nil // taken, and nothing of it has a name
	}
	t.ask(next)
	return nil
}
