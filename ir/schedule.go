package ir

import (
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A PROGRAM OF PROCESSES AS ONE FUNCTION (lowering-research): its processes cut (cut.go), and one loop that takes the messages in the order they were sent and does, for each, the piece its process stopped at. It is a run of spec/processes.md §4 where
// each message arrives as it is sent.
//
// WHAT IT KEEPS is in tables that grow, a target's `proc/vec`, one for each CLASS of representation:
//
//	row    a process's record: its name now, the entry it stopped at, and a place for each value it keeps. A name is g·2^k + p, the g-th process of row p, so a name of one that ended is no row's, and what is sent to it is dropped as it is read.
//	now    the messages of this turn, each whom it is for, its constructor's number in the program and its payload's places.
//	next   those sent since, taken at the next turn.
//	free   the rows of those that ended.
//	left   the messages a process left for a later `receive`, each linked to the next of its process, and those told when a process ends, two each, linked from the one watched.
//
// A turn is `now` read to its end; then the two change places.

const (
	rowName = iota
	rowAt
	rowHead                       // the words of a row before its places
	rowFirst = rowHead + iota - 3 // of a process that may leave a message: the first left, and the last
	rowLast
	rowWatch // the first to be told of its end
	rowHand  // and the one after which it is next asked who of them has ended (forgets)
)

const (
	msgTo = iota
	msgCtor
	msgHead
)

// Schedule makes the program whose processes' functions are fs, by their names, the one function of main. Each is IR_P.
func Schedule(tg *emit.Target, fs map[string]*Func, main string) (*Func, error) {
	if tg.Orders != nil {
		return drawnOrder(tg, fs, main)
	}
	return schedule(tg, fs, main)
}

func schedule(tg *emit.Target, fs map[string]*Func, main string) (*Func, error) {
	m := fs[main]
	if m == nil {
		return nil, fmt.Errorf("no function %s", core.ShowName(main))
	}
	out := *m
	out.Types, out.Params, out.Body, out.facts, out.final = nil, nil, nil, nil, true
	out.last, out.bodies, out.Long, out.same = nil, nil, nil, nil
	c := &cutter{f: &out, main: main, jumps: map[*Region]*jump{}, ren: names{}, again: map[V]Stmt{}}
	w := &world{tg: tg, c: c, f: &out, units: map[string]*procUnit{}, ctor: map[string]int{}, spots: map[string][]spot{}, rows: map[string]int{}, msgs: map[string]int{}, msgHead: msgHead, live: map[V]bool{}, outside: map[V]bool{}, goSlots: map[string]int{}}
	if tg.Orders != nil {
		w.drawn, w.msgHead = &drawn{}, msgOrders
	}
	if err := w.gather(fs, main); err != nil {
		return nil, err
	}
	w.measure()
	if err := w.write(m); err != nil {
		return nil, err
	}
	// The functions the blocks of these would be made of are its own from here: what a process called is where it was called, a piece of it on either side of a cut, and the blocks are those of the target's terms.
	out.Walk(func(r *Region) { r.Stmts = slices.DeleteFunc(r.Stmts, func(s Stmt) bool { return IsBlockMark(&s) }) })
	regOf(tg).blocked = []*Func{&out}
	if tg.States() { // the operations written here are the target's too
		if _, err := RealizeOps(tg, &out); err != nil {
			return nil, fmt.Errorf("%s: %w", main, err)
		}
	}
	Canonicalize(&out)
	if d := os.Getenv("ORO_IRC_DIR"); d != "" { // what was written, to be read
		os.WriteFile(filepath.Join(d, main+"-one.ir"), []byte(Print(&Program{Target: tg.Name, Stage: StageP, Funcs: []*Func{&out}})), 0o644)
	}
	if err := Verify(tg, &Program{Target: tg.Name, Stage: StageP, Funcs: []*Func{&out}}); err != nil {
		return nil, fmt.Errorf("%s: its processes' one function does not verify:\n%v", main, err)
	}
	return &out, nil
}

type world struct {
	tg      *emit.Target
	c       *cutter
	f       *Func
	order   []*procUnit
	units   map[string]*procUnit
	entries []*entry // by number, from 1

	classes []string       // the words' first
	rows    map[string]int // a row's places of a class, the row's head among the words'
	msgs    map[string]int // a message's
	msgHead int            // the words of a message before its parts
	goSlots map[string]int // the loop's variables of a class, for a piece gone to
	live    map[V]bool     // the buffers and maps still written
	ctor    map[string]int // a constructor's number in the program
	spots   map[string][]spot

	r    *Region // where a statement is written
	err  error
	rowV map[string]V // a table of each kind, by class
	now  map[string]V
	next map[string]V
	free V
	cons map[string]V

	drawn *drawn // of a program run in an order drawn (orders.go), nil otherwise

	saves, watches bool       // a process may leave a message; one is watched
	delays         bool       // a message is sent for later
	timers, asked  V          // those messages, the soonest first, and how many there have been, in a table of one (timers.go)
	open           bool       // one of its functions, the host's to call, sends
	outside        map[V]bool // those functions
	out            bool       // one of them is being written
	door           V          // the target's (outside.go), and what came through it
	came           map[string]V
	head           int // the words of a row before its places
	left           map[string]V
	links, loose   V                                                // what follows each of them, by number from 1, and the first of those free, in a table of one
	crashed        V                                                // the names of those that crashed, where one may be watched after
	ix             struct{ where, look, prev, at, name, slots int } // the loop's variables, −1 where it has none
}

// spot is a part of a constructor's payload: its class, and its place among a message's of that class.
type spot struct {
	class string
	at    int
}

const word = "int"

// class is the representation a value of type ty is kept in: every integer of the word is one, and one past it is of the class the target holds it in, the unsigned word or the host's integer of any size, since what a message is
// declared to hold is held so (ADR 0079), as at an entry point.
func (w *world) class(ty string) string {
	ty = numbered(ty)
	if _, _, ok := core.IntRangeBig(ty); ok || ty == word || core.UnboundedRange(ty) && !PlantNaturalsApart {
		switch t := w.tg.ValueType(ty); {
		case PlantWideInTheWords:
		case t == core.BigType && !w.tg.HasBig():
			return NumeralType(w.tg) // loweredInMessages
		case t == core.BigType, t == core.U64Type && w.tg.Word.Pair: // a pair is no type of the host's (heldInMessages)
			return core.BigType
		case t == core.U64Type:
			return t
		}
		return word
	}
	if e, ok := strings.CutPrefix(ty, "array "); ok && !PlantWideTableInTheWords { // and a table of numbers past the word holds them so (heldAs)
		if c := w.class(e); (c == core.BigType || c == NumeralType(w.tg)) && !strings.HasPrefix(e, "array ") {
			return "array " + c
		}
	}
	return ty
}

// PlantNaturalsApart has the numbers of a set with one end, `Nat`, a class of their own and no representation's, as before: a program with such a message was refused on windows in the verifier's words (TestAMessagesNumberIsHeldBySet).
var PlantNaturalsApart bool

// PlantWideInTheWords keeps every integer of a message among the words, as before: one past the word was refused, in the verifier's words (TestAMessagesNumberIsHeldBySet).
var PlantWideInTheWords bool

// numbered is ty with each address in it a process's name, a number of the word: a table of addresses is one of numbers.
func numbered(ty string) string {
	for {
		i := strings.Index(ty, core.AddressType+"(")
		if i < 0 {
			return ty
		}
		deep, end := 0, len(ty)
		for j := i + len(core.AddressType); j < len(ty); j++ {
			if ty[j] == '(' {
				deep++
			} else if ty[j] == ')' {
				if deep--; deep == 0 {
					end = j + 1
					break
				}
			}
		}
		ty = ty[:i] + word + ty[end:]
	}
}

func (w *world) classOf(v V) string {
	ty := w.f.Types[v]
	if w.live[v] {
		ty = finished(ty)
	}
	return w.class(ty)
}

// A BUFFER KEPT WHILE ITS PROCESS WAITS IS A FINISHED TABLE IN ITS ROW, and the row's alone: what is put there is frozen, the store its last use, and what is read back is written again,
// the read the one use of what the row holds until the next store. So the buffer has one owner throughout, the process, as it has in the program, and W7 asks it of each piece.
func finished(ty string) string {
	if x, ok := strings.CutPrefix(ty, "buffer "); ok {
		if strings.HasPrefix(x, "map ") {
			return x
		}
		return "array " + x
	}
	return ty
}

// TakenOut begins the name of the operation that reads one back.
const TakenOut = "proc/vec.take#"

// A MESSAGE THAT REACHES NOBODY ENDS WHAT IT HOLDS (docs/ownership-research.md §6, step 4): one sent to a process that has ended, one its process left and never took, and of the two told of an end the other. The rest is each
// process's own, whose function gives a text to a message, is given one by it, and ends it (modes.go), before its processes are made one function: a row holds what they hold as a register does.
func (w *world) drop(q map[string]V, i V) {
	if w.drawn != nil {
		w.unpast(past{q[word], w.plus(w.offset(i, w.msgs[word]), msgPast)})
	}
	held := map[string][]V{}
	for _, cl := range w.classes {
		if !w.owns(cl) || PlantDroppedKept {
			continue
		}
		b := w.offset(i, w.msgs[cl])
		for j := range w.msgs[cl] {
			held[cl] = append(held[cl], w.vec("at", cl, q[cl], w.plus(b, int64(j))))
		}
	}
	w.dropAll(held)
}

// owns says a message owns what it holds of this class, and some message holds some.
func (w *world) owns(cl string) bool {
	return ownMessages(w.tg) && w.msgs[cl] > 0 && ownedInMessages(w.tg, cl)
}

// dropAll does so of one that was never put anywhere.
func (w *world) dropAll(vs map[string][]V) {
	for _, cl := range w.classes {
		if !w.owns(cl) || len(vs[cl]) == 0 || PlantDroppedKept {
			continue
		}
		name := "proc/vec.drop"
		if !isString(cl) {
			name = "proc/vec.drop-table"
			if ElemOf(w.tg, cl) == "string" {
				name = "proc/vec.drop-texts"
			} else if numeralTableType(w.tg, cl) {
				name = "proc/vec.drop-numbers"
			}
		}
		end, err := keepRealization(w.tg, name)
		if err != nil {
			w.fail("%v", err)
			return
		}
		for _, v := range vs[cl] {
			if isString(cl) {
				w.call(end, v)
				continue
			}
			p := w.add(Stmt{Op: OStorage, Args: []V{v}, Res: []V{w.fresh("ptr")}})
			if ElemOf(w.tg, cl) == "string" { // its words with it, and its length read only where it is the last (one it has not is nowhere)
				w.call(end, v, p, w.num(int64(ElemBytes(w.tg, cl))))
				continue
			}
			if numeralTableType(w.tg, cl) {
				w.call(end, v, p, w.num(int64(ElemBytes(w.tg, cl))), w.num(int64(ElemBytes(w.tg, NumeralType(w.tg)))))
				continue
			}
			n := w.add(Stmt{Op: OLen, Args: []V{v}, Res: []V{w.fresh(word)}})
			w.call(end, p, n, w.num(int64(ElemBytes(w.tg, cl))))
		}
	}
}

// PlantDroppedKept ends nothing of it (TestWhatAMessageHoldsIsGivenBack).
var PlantDroppedKept bool

// dropLeft does so of a chain of those left, from the one numbered first, 0 being none.
func (w *world) dropLeft(first V) {
	if !slices.ContainsFunc(w.classes, w.owns) && w.drawn == nil {
		return
	}
	zero := w.zero(word)
	w.loop([]V{first}, func(ps []V) {
		w.branch(w.op(OEq, ps[0], zero), func() { w.breaks(zero) }, func() {
			i := w.op(OSub, ps[0], w.num(1))
			w.drop(w.left, i)
			w.continues(w.vec("at", word, w.links, i))
		})
	})
}

// keep puts what v is in its place in the row, and kept reads it back.
func (w *world) keepIn(t *doing, v, x V) {
	if w.live[v] {
		x = w.add(Stmt{Op: OFreeze, Args: []V{x}, Res: []V{w.fresh(w.classOf(v))}})
	}
	w.vec("put", w.classOf(v), w.rowV[w.classOf(v)], w.place(t, v), x)
}

func (w *world) keptIn(t *doing, v V) V {
	cl := w.classOf(v)
	if !w.live[v] {
		return w.vec("at", cl, w.rowV[cl], w.place(t, v))
	}
	x := w.vec("take", cl, w.rowV[cl], w.place(t, v))
	if el, ok := strings.CutPrefix(cl, "array "); ok {
		w.f.Types[x] = "buffer " + el
	}
	return x
}

// gather takes main and all that is started from it, each cut, their values numbered together.
func (w *world) gather(fs map[string]*Func, main string) error {
	todo := []string{main}
	for len(todo) > 0 {
		n := todo[0]
		todo = todo[1:]
		if w.units[n] != nil {
			continue
		}
		f := fs[n]
		if f == nil {
			return fmt.Errorf("no process %s", core.ShowName(n))
		}
		at := V(len(w.f.Types))
		for v := range outsides(w.tg, f) {
			w.outside[v+at] = true
		}
		for v, is := range buffers(w.tg, f) {
			if is {
				w.live[V(v)+at] = true
			}
		}
		for _, ty := range f.Types {
			w.f.Types = append(w.f.Types, numbered(ty))
		}
		by := func(v V) V {
			if v < 0 {
				return v
			}
			return v + at
		}
		g := &Func{Name: f.Name, Body: copyRegion(f.Body, by)}
		for _, p := range f.Params {
			g.Params = append(g.Params, by(p))
		}
		u := &procUnit{name: n, f: g}
		w.units[n], w.order = u, append(w.order, u)
		w.c.unit(u)
		u.passes = u.passes || w.drawn != nil // what comes to one that is stopped at a `yield` waits
		if w.c.err != nil {
			return w.c.err
		}
		g.Walk(func(r *Region) {
			for i := range r.Stmts {
				if op, of := opOf(&r.Stmts[i]); op == core.StartName {
					todo = append(todo, of)
				}
			}
		})
	}
	for _, u := range w.order {
		w.c.resolve(u)
		w.c.lives(u)
		w.c.places(u, w.classOf)
		for _, e := range u.entries {
			w.entries = append(w.entries, e)
			e.code = len(w.entries)
		}
	}
	return nil
}

// measure gives each class its places, in a row and in a message, and each constructor its number.
func (w *world) measure() {
	seen := map[string]bool{word: true}
	for _, u := range w.order {
		w.saves = w.saves || u.passes
		u.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				n, _ := opOf(&r.Stmts[i])
				w.watches = w.watches || n == core.WatchName
				w.delays = w.delays || n == core.AfterName
				if s := &r.Stmts[i]; s.Op == OFn && len(s.Res) == 1 && w.outside[s.Res[0]] {
					w.open = w.open || slices.ContainsFunc(s.Sub, sends)
				}
			}
		})
	}
	w.head = rowHead
	if w.saves {
		w.head = rowLast + 1
	}
	if w.watches {
		w.head = rowHand + 1
	}
	if w.drawn != nil {
		w.drawn.row, w.head = int64(w.head), w.head+1
	}
	w.rows[word], w.msgs[word] = w.head, w.msgHead
	have := func(cl string) {
		if !seen[cl] {
			seen[cl] = true
			w.classes = append(w.classes, cl)
		}
	}
	for _, u := range w.order {
		for v, s := range u.slot {
			cl := w.classOf(v)
			have(cl)
			head := 0
			if cl == word {
				head = w.head
			}
			w.rows[cl] = max(w.rows[cl], head+s+1)
		}
		for _, e := range u.entries {
			if e.kind == goes {
				for v := range e.need {
					if w.live[v] {
						continue // in the row, one owner
					}
					w.goSlots[w.classOf(v)] = max(w.goSlots[w.classOf(v)], u.slot[v]+1)
				}
			}
		}
		u.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				p, ok := w.tg.Prims.Get(r.Stmts[i].Name)
				if !ok || r.Stmts[i].Op != OCall || p.Msg == nil {
					continue
				}
				for types, k := w.partTypes(p), 0; k == 0; k++ {
					for _, k := range p.Msg.Ctors {
						w.placed(k, types, have)
					}
				}
			}
		})
	}
	sort.Strings(w.classes)
	w.classes = append([]string{word}, w.classes...)
}

// partTypes are the types of a message's parts, of one of a process's operations.
func (w *world) partTypes(p emit.Prim) []string {
	switch {
	case !strings.HasPrefix(p.Name, core.ReceiveName+":"):
		return p.Args[1 : 1+p.Msg.Parts]
	case p.Results == nil:
		return []string{p.Result}
	}
	return p.Results
}

// ctorKey names a constructor by what it carries too: `'add` of two sets may be held apart.
func (w *world) ctorKey(k emit.Ctor, types []string) string {
	key := k.Key
	for _, i := range k.Took {
		key += "|" + w.class(types[i])
	}
	return key
}

func (w *world) placed(k emit.Ctor, types []string, have func(string)) {
	key := w.ctorKey(k, types)
	if _, ok := w.ctor[key]; ok {
		return
	}
	w.ctor[key] = len(w.ctor) + 1
	n := map[string]int{word: w.msgHead}
	for _, i := range k.Took {
		cl := w.class(types[i])
		have(cl)
		w.spots[key] = append(w.spots[key], spot{cl, n[cl]})
		n[cl]++
		w.msgs[cl] = max(w.msgs[cl], n[cl])
	}
}

// ---- the writing of statements

func (w *world) fresh(ty string) V { return w.f.fresh(ty) }

func (w *world) add(s Stmt) V {
	w.r.Stmts = append(w.r.Stmts, s)
	if len(s.Res) == 0 {
		return -1
	}
	return s.Res[0]
}

func (w *world) num(n int64) V {
	return w.add(Stmt{Op: OConst, Lit: core.Int(n), Res: []V{w.fresh(word)}})
}

func (w *world) op(o Op, a, b V) V {
	ty, mode := word, MExact
	if o.IsCmp() {
		ty, mode = "bool", MNone
	}
	return w.add(Stmt{Op: o, Mode: mode, Args: []V{a, b}, Res: []V{w.fresh(ty)}})
}

func (w *world) plus(a V, n int64) V {
	if n == 0 {
		return a
	}
	return w.op(OAdd, a, w.num(n))
}

// call is a call of the target's own name.
func (w *world) call(name string, args ...V) V {
	p, ok := w.tg.Prims.Get(name)
	if !ok && w.tg.IsDefinition(name) { // a term of the target's
		kept, err := keepRealization(w.tg, name)
		if err != nil {
			w.fail("%v", err)
			return -1
		}
		name = kept
		p, ok = w.tg.Prims.Get(name)
	}
	if !ok {
		w.fail("this target has no %s, which a program of processes is made of", core.ShowName(name))
		return -1
	}
	return w.add(Stmt{Op: OCall, Name: name, Args: args, Res: []V{w.fresh(p.Result)}})
}

func (w *world) fail(f string, a ...any) {
	if w.err == nil {
		w.err = fmt.Errorf(f, a...)
	}
}

func (w *world) vec(op, class string, args ...V) V {
	name := "proc/vec." + op
	if _, ok := w.tg.Prims.Get(name); !ok { // one whose answer may be the host's nil is its raw call
		name = "#raw:proc/vec:" + op
	}
	name, err := w.tg.Instantiate(name, []string{class})
	if err != nil {
		w.fail("a process keeps a value of %s, or a message has one: %v", core.ShowSet(class), err)
		return -1
	}
	return w.call(name, args...)
}

func (w *world) push(class string, v V, xs ...V) {
	if _, asks := w.tg.Prims.Get("proc/vec.full"); asks { // one that has no memory of its own is given it (targets/llvm/proc.oro)
		k := w.num(int64(len(xs)))
		w.either(w.vec("full", class, v, k), nil, func() []V {
			grow, err := keepRealization(w.tg, "proc/vec.grow")
			if err != nil {
				w.fail("%v", err)
				return nil
			}
			n := w.vec("size", class, v)
			room := w.op(OAdd, w.op(OMul, n, w.num(2)), w.num(int64(4*len(xs))))
			w.vec("hold", class, v, w.call(grow, w.vec("data", class, v), n, room), room)
			return nil
		}, func() []V { return nil })
	}
	if p := w.tg.Prims.At("proc/vec.push"); !p.Variadic { // a host that takes one at a time
		for _, x := range xs {
			w.vec("push", class, v, x)
		}
		return
	}
	w.vec("push", class, v, w.add(Stmt{Op: OArray, Args: xs, Res: []V{w.fresh("array " + class)}}))
}

// zero is what stands where nobody reads.
func (w *world) zero(class string) V {
	if v, ok := w.cons["zero "+class]; ok {
		return v
	}
	s := Stmt{Op: OZero, Res: []V{w.fresh(class)}}
	switch class {
	case word, core.BigType, core.U64Type:
		s.Op, s.Lit = OConst, core.Int(0)
	case "string":
		s.Op, s.Lit = OConst, core.Str("")
	case "bool":
		s.Op, s.Lit = OConst, core.Bool(false)
	case "f64":
		s.Op, s.Lit = OConst, core.Int(0)
	}
	return w.add(s)
}

// either is `if c { a } else { b }`, each arm writing what it answers.
func (w *world) either(c V, types []string, a, b func() []V) []V {
	at := w.r
	arm := func(f func() []V) *Region {
		w.r = &Region{T: TYield}
		r := w.r
		r.Args = f()
		return r
	}
	x, y := arm(a), arm(b)
	w.r = at
	s := Stmt{Op: OIf, Args: []V{c}, Sub: []*Region{x, y}}
	for _, t := range types {
		s.Res = append(s.Res, w.fresh(t))
	}
	w.add(s)
	return s.Res
}

// ---- the program

// bits is how many bits of a name are its row's: half of the word's.
func (w *world) bits() uint {
	if RowBits > 0 {
		return RowBits
	}
	return uint(big.NewInt(w.tg.Word.Hi).BitLen()) / 2
}

// PlantNamesRepeat gives a row's next process the name of the last, so what is sent to one that has ended is another's (TestANameIsNeverGivenTwice).
var PlantNamesRepeat bool

// RowBits, where a test sets it, is the bits of a name that say its row, and NameEnd the greatest name there is.
var (
	RowBits uint
	NameEnd int64
)

// lastName is the greatest name whose row has another after it.
func (w *world) lastName() int64 {
	end := w.tg.Word.Hi
	if NameEnd > 0 {
		end = NameEnd
	}
	return end - 1<<w.bits()
}

// doing is what a piece knows while it is written.
type doing struct {
	e    *entry
	name V            // the process's name
	row  map[string]V // where its row begins, of each class
	is   map[V]V      // a name of the process to the value read of it here
	kept map[V]bool   // those its row holds as they are
	loop []V          // the loop's variables
	src  map[string]V // the tables the message is in, and its number in them
	idx  V
}

func (w *world) write(m *Func) error {
	w.r = &Region{T: TYield}
	w.f.Body = w.r
	w.rowV, w.now, w.next, w.cons = map[string]V{}, map[string]V{}, map[string]V{}, map[string]V{}
	for _, cl := range w.classes {
		z := w.zero(cl)
		w.cons["zero "+cl] = z
		if w.rows[cl] > 0 {
			w.rowV[cl] = w.vec("empty", cl)
		}
		if w.msgs[cl] > 0 {
			w.now[cl], w.next[cl] = w.vec("empty", cl), w.vec("empty", cl)
		}
	}
	w.free = w.vec("empty", word)
	if w.saves || w.watches || w.delays || w.drawn != nil {
		w.left = map[string]V{}
		for _, cl := range w.classes {
			if w.msgs[cl] > 0 {
				w.left[cl] = w.vec("empty", cl)
			}
		}
		w.links, w.loose = w.vec("empty", word), w.vec("empty", word)
		w.push(word, w.loose, w.zero(word))
	}
	if w.watches {
		w.crashed = w.vec("empty", word)
	}
	if w.delays {
		w.timers, w.asked = w.vec("empty", word), w.vec("empty", word)
		w.push(word, w.asked, w.zero(word), w.zero(word)) // how many were asked for, and how many messages were taken since the clock was read
	}
	if w.open {
		w.opens()
	}
	if w.drawn != nil {
		w.beginsDrawn()
	}
	mu := w.units[w.c.main]
	w.f.Params = mu.f.Params
	w.begin(mu, w.f.Params)
	if w.err != nil {
		return w.err
	}
	// the loop: `now` and `next` of each class, then the message, the entry gone to, the process, and the places of a piece gone to
	loop := Stmt{Op: OLoop, Halts: false}
	in := &Region{}
	loop.Sub = []*Region{in}
	param := func(init V, ty string) V {
		v := w.fresh(ty)
		loop.Args, in.Params = append(loop.Args, init), append(in.Params, v)
		return v
	}
	zero := w.zero(word)
	var mc []string
	for _, cl := range w.classes {
		if w.msgs[cl] > 0 {
			mc = append(mc, cl)
		}
	}
	was := map[string][2]V{}
	for _, cl := range mc {
		was[cl] = [2]V{w.now[cl], w.next[cl]}
	}
	for _, cl := range mc { // main's beginning is what `next` holds, so the first turn is of that
		w.now[cl] = param(was[cl][1], w.f.Types[was[cl][1]])
		w.next[cl] = param(was[cl][0], w.f.Types[was[cl][0]])
	}
	st := &doing{}
	w.ix.look, w.ix.prev, w.ix.at, w.ix.name = -1, -1, -1, -1
	w.ix.where = len(in.Params)
	st.idx = param(zero, word)
	if w.saves {
		w.ix.look = len(in.Params)
		param(zero, word)
		w.ix.prev = len(in.Params)
		param(zero, word)
	}
	jumping := false
	for _, e := range w.entries {
		jumping = jumping || e.kind == goes
	}
	if jumping || w.saves {
		w.ix.name = len(in.Params)
		st.name = param(zero, word)
	}
	var at V
	vars := map[string][]V{}
	if jumping {
		w.ix.at = len(in.Params)
		at = param(zero, word)
		w.ix.slots = len(in.Params)
		for _, cl := range w.classes {
			for range w.goSlots[cl] {
				vars[cl] = append(vars[cl], param(w.zero(cl), cl))
			}
		}
	}
	st.loop = in.Params
	for _, ty := range m.Results {
		loop.Res = append(loop.Res, w.fresh(ty))
	}
	outer := w.r
	w.r = in
	if jumping {
		here := w.op(OEq, at, zero)
		a, b := &Region{}, &Region{}
		in.T, in.Cond, in.Then, in.Else = TBranch, here, a, b
		w.r = b
		var gone []*entry
		for _, e := range w.entries {
			if e.kind == goes {
				gone = append(gone, e)
			}
		}
		w.choose(at, gone, func(e *entry) {
			t := &doing{e: e, name: st.name, is: map[V]V{}, kept: map[V]bool{}, loop: st.loop, idx: st.idx, row: map[string]V{}}
			for _, v := range sorted(e.need) {
				if w.live[v] {
					t.is[v], t.kept[v] = w.keptIn(t, v), true
					continue
				}
				t.is[v] = vars[w.classOf(v)][e.of.slot[v]]
			}
			w.piece(t)
		})
		w.r = a
	}
	w.take(st)
	w.r = outer
	w.add(loop)
	w.r.Args = loop.Res
	return w.err
}

// choose writes a search for the entry of number at among es, in halves.
func (w *world) choose(at V, es []*entry, f func(*entry)) {
	if len(es) == 1 {
		f(es[0])
		return
	}
	h := len(es) / 2
	c := w.op(OLt, at, w.num(int64(es[h].code)))
	r := w.r
	r.T, r.Cond, r.Then, r.Else = TBranch, c, &Region{}, &Region{}
	w.r = r.Then
	w.choose(at, es[:h], f)
	w.r = r.Else
	w.choose(at, es[h:], f)
}

func (w *world) branch(c V, then, els func()) {
	r := w.r
	r.T, r.Cond, r.Then, r.Else = TBranch, c, &Region{}, &Region{}
	w.r = r.Then
	then()
	w.r = r.Else
	els()
}

// again has the loop go round with its variables as they are but those set.
func (w *world) again(st *doing, set map[int]V) {
	args := append([]V(nil), st.loop...)
	for i, v := range set {
		args[i] = v
	}
	w.r.T, w.r.Args = TContinue, args
}

// goOn takes the message after this one: the end of a piece whose process has stopped, and has no message left that it may now take.
func (w *world) goOn(st *doing) {
	set := map[int]V{w.ix.where: w.plus(st.loop[w.ix.where], 1)}
	if w.ix.look >= 0 {
		set[w.ix.look] = w.zero(word)
	}
	if w.ix.at >= 0 {
		set[w.ix.at] = w.zero(word)
	}
	w.again(st, set)
}

// stopped is the end of a piece whose process waits again: it looks first at what it left before.
func (w *world) stopped(t *doing) {
	if !t.e.of.passes {
		w.goOn(t)
		return
	}
	first := w.vec("at", word, w.rowV[word], w.plus(w.at(t, word), rowFirst))
	w.branch(w.op(OEq, first, w.zero(word)), func() { w.goOn(t) }, func() {
		set := map[int]V{w.ix.look: first, w.ix.prev: w.zero(word), w.ix.name: t.name}
		if w.ix.at >= 0 {
			set[w.ix.at] = w.zero(word)
		}
		w.again(t, set)
	})
}

// turned is how many classes a message has.
func (w *world) turned() int {
	n := 0
	for _, cl := range w.classes {
		if w.msgs[cl] > 0 {
			n++
		}
	}
	return n
}

// offset is where the i-th of what is n long begins.
func (w *world) offset(i V, n int) V {
	if n == 1 {
		return i
	}
	return w.op(OMul, i, w.num(int64(n)))
}

// take takes the next message, one its process left before where it looks at those, and does its process's piece.
func (w *world) take(st *doing) {
	where := st.loop[w.ix.where]
	st.src = w.now
	b := w.offset(where, w.msgs[word])
	over := func() V { return w.op(OGe, b, w.vec("size", word, w.now[word])) }
	var queued, done V
	if w.saves {
		queued = w.op(OEq, st.loop[w.ix.look], w.zero(word))
		done = w.either(queued, []string{"bool"}, func() []V { return []V{over()} }, func() []V { return []V{w.add(Stmt{Op: OConst, Lit: core.Bool(false), Res: []V{w.fresh("bool")}})} })[0]
	} else {
		done = over()
	}
	w.branch(done, func() { // the turn is over
		if w.drawn != nil {
			w.draws()
		} else if w.open {
			w.hears()
		} else if w.delays {
			w.falls()
		}
		w.branch(w.op(OEq, w.vec("size", word, w.next[word]), w.zero(word)), func() {
			s := w.add(Stmt{Op: OConst, Lit: core.Str("nothing can happen: every process waits for a message, and none is on its way"), Res: []V{w.fresh("string")}})
			w.add(Stmt{Op: OCall, Name: "abandon", Args: []V{s}, Res: []V{w.fresh("string")}})
			w.r.T = TUnreachable
		}, func() {
			set := map[int]V{w.ix.where: w.zero(word)}
			i := 0
			for _, cl := range w.classes {
				if w.msgs[cl] > 0 {
					w.vec("cut", cl, w.now[cl], w.zero(word))
					set[i], set[i+1] = st.loop[i+1], st.loop[i]
					i += 2
				}
			}
			w.again(st, set)
		})
	}, func() {
		t := &doing{loop: st.loop, idx: where, src: w.now}
		if w.saves {
			var cls, types []string
			for _, cl := range w.classes {
				if w.msgs[cl] > 0 {
					cls, types = append(cls, cl), append(types, w.f.Types[w.now[cl]])
				}
			}
			vs := w.either(queued, append([]string{word, word}, types...), func() []V {
				out := []V{where, w.vec("at", word, w.now[word], b)}
				for _, cl := range cls {
					out = append(out, w.now[cl])
				}
				return out
			}, func() []V {
				out := []V{w.op(OSub, st.loop[w.ix.look], w.num(1)), st.loop[w.ix.name]}
				for _, cl := range cls {
					out = append(out, w.left[cl])
				}
				return out
			})
			t.idx, t.name, t.src = vs[0], vs[1], map[string]V{}
			for i, cl := range cls {
				t.src[cl] = vs[2+i]
			}
			b = w.offset(t.idx, w.msgs[word])
		} else {
			t.name = w.vec("at", word, w.now[word], b)
		}
		t.row = map[string]V{"": w.rowOf(t.name)}
		rb := w.at(t, word)
		w.branch(w.op(OEq, w.vec("at", word, w.rowV[word], rb), t.name), func() {
			at := w.vec("at", word, w.rowV[word], w.plus(rb, rowAt))
			var stopped []*entry
			for _, e := range w.entries {
				if e.kind != goes {
					stopped = append(stopped, e)
				}
			}
			w.choose(at, stopped, func(e *entry) {
				u := t.arm()
				u.e, u.is, u.kept = e, map[V]V{}, map[V]bool{}
				for _, v := range sorted(e.need) {
					u.is[v], u.kept[v] = w.keptIn(u, v), true
				}
				if e.kind == receives {
					w.message(u, b)
				} else if w.drawn != nil { // it waits for nothing: what comes meanwhile is left
					w.branch(w.op(OEq, w.vec("at", word, u.src[word], w.plus(b, msgCtor)), w.zero(word)), func() { w.piece(u.arm()) }, func() { w.leaves(u.arm()) })
					return
				}
				w.piece(u)
			})
		}, func() { w.drop(t.src, t.idx); w.goOn(t) })
	})
}

// rowOf is which row a name is of.
func (w *world) rowOf(name V) V {
	if w.tg.Word.Hi > 1<<60 { // a mask, where the word has its bits
		return w.op(OAnd, name, w.num(1<<w.bits()-1))
	}
	row := w.op(ORem, name, w.num(1<<w.bits()))
	w.f.Types[row] = fmt.Sprintf("int 0 %d", int64(1)<<w.bits()-1) // a name is none below 0: a mask in the browser too (jsmaps-2026-12-27)
	return row
}

// at is where the process's row begins, of class cl.
func (w *world) at(t *doing, cl string) V {
	if v, ok := t.row[cl]; ok {
		return v
	}
	if _, ok := t.row[""]; !ok {
		t.row[""] = w.rowOf(t.name)
	}
	v := w.offset(t.row[""], w.rows[cl])
	t.row[cl] = v
	return v
}

// place is where a name of the process is kept.
func (w *world) place(t *doing, v V) V {
	cl := w.classOf(v)
	n := int64(t.e.of.slot[v])
	if cl == word {
		n += int64(w.head)
	}
	return w.plus(w.at(t, cl), n)
}

// message reads what a `receive` was given: its number in the receive's own set, and its parts, each where its constructor has it.
func (w *world) message(t *doing, b V) {
	p := w.tg.Prims.At(t.e.call)
	types := w.partTypes(p)
	starts := map[string]V{word: b}
	from := func(cl string) {
		if _, ok := starts[cl]; !ok {
			starts[cl] = w.offset(t.idx, w.msgs[cl])
		}
	}
	read := func(s spot) V {
		from(s.class)
		return w.vec("at", s.class, t.src[s.class], w.plus(starts[s.class], int64(s.at)))
	}
	var num V
	if p.Msg.Ctors[0].Tag >= 0 {
		num = w.vec("at", word, t.src[word], w.plus(b, msgCtor))
	}
	for i, v := range t.e.took {
		if p.Msg.Ctors[0].Tag >= 0 && i == 0 { // the number in its set, of the number in the program: the same where they follow each other
			t.is[v] = w.tagOf(p.Msg, types, num)
			continue
		}
		// where each constructor that has this part has it, most often in one place
		var at []spot
		var who []int
		for _, k := range p.Msg.Ctors {
			key := w.ctorKey(k, types)
			for j, part := range k.Took {
				if part == i {
					at, who = append(at, w.spots[key][j]), append(who, w.ctor[key])
				}
			}
		}
		cl := w.class(types[i])
		if w.owns(cl) && !PlantPlaceSharedByParts && w.placeShared(p.Msg, types, i, at) {
			// A PLACE THAT IS TWO CONSTRUCTORS' DIFFERENT PARTS' IS READ AS THE ONE THAT CAME: each part is the process's own, and the other's is a text that is nobody's
			from(cl) // before the arms, which both may read it
			t.is[v] = w.either(w.has(num, who), []string{cl}, func() []V {
				return []V{w.oneOf(num, who, cl, func(j int) V { return read(at[j]) })}
			}, func() []V { return []V{w.zero(cl)} })[0]
			continue
		}
		switch {
		case len(at) == 0:
			t.is[v] = w.zero(cl)
		case !slices.ContainsFunc(at, func(s spot) bool { return s != at[0] }):
			t.is[v] = read(at[0])
		default:
			t.is[v] = w.oneOf(num, who, cl, func(j int) V { return read(at[j]) })
		}
	}
}

// PlantPlaceSharedByParts reads the place whichever came, as where no one owns what is read (TestWhatAMessageHoldsIsGivenBack).
var PlantPlaceSharedByParts bool

// placeShared says a constructor that has not part i has another where i is kept.
func (w *world) placeShared(m *emit.Message, types []string, i int, at []spot) bool {
	if len(at) == 0 {
		return false
	}
	for _, k := range m.Ctors {
		if slices.Contains(k.Took, i) {
			continue
		}
		for _, s := range w.spots[w.ctorKey(k, types)] {
			if slices.Contains(at, s) {
				return true
			}
		}
	}
	return slices.ContainsFunc(at, func(x spot) bool { return x != at[0] }) && len(at) < len(m.Ctors) // read where the last has it, for want of another
}

// has says num is one of who.
func (w *world) has(num V, who []int) V {
	is := w.op(OEq, num, w.num(int64(who[0])))
	for _, k := range who[1:] {
		was := is
		is = w.either(w.op(OEq, num, w.num(int64(k))), []string{"bool"}, func() []V { return []V{w.add(Stmt{Op: OConst, Lit: core.Bool(true), Res: []V{w.fresh("bool")}})} }, func() []V { return []V{was} })[0]
	}
	return is
}

// oneOf is f(j) where num is who[j].
func (w *world) oneOf(num V, who []int, cl string, f func(j int) V) V {
	var from func(j int) V
	from = func(j int) V {
		if j == len(who)-1 {
			return f(j)
		}
		return w.either(w.op(OEq, num, w.num(int64(who[j]))), []string{cl}, func() []V { return []V{f(j)} }, func() []V { return []V{from(j + 1)} })[0]
	}
	return from(0)
}

func (w *world) tagOf(m *emit.Message, types []string, num V) V {
	by := func(k emit.Ctor) int64 { return int64(w.ctor[w.ctorKey(k, types)]) - k.Tag }
	d := by(m.Ctors[0])
	var who []int
	same := true
	for _, k := range m.Ctors {
		same = same && by(k) == d
		who = append(who, w.ctor[w.ctorKey(k, types)])
	}
	if same {
		return w.plus(num, -d)
	}
	return w.oneOf(num, who, word, func(j int) V { return w.num(m.Ctors[j].Tag) })
}

// ---- a piece

// piece writes t's entry's piece where w.r is.
func (w *world) piece(t *doing) {
	// A CONSTANT IS WRITTEN AGAIN WHERE IT IS READ, but for a table's, a numeral's digits, which is one table to all of the piece: what a guard says of its length is said of what the arm reads (Theorem E)
	one := map[V]V{}
	if !PlantConstantTableAgain {
		tables := func(v V) {
			s, ok := w.c.again[v]
			if _, is := one[v]; ok && !is && s.Op == OConst && ElemOf(w.tg, w.f.Types[v]) != "" {
				one[v] = w.made(t, v, s)
			}
		}
		var in func(r *Region)
		in = func(r *Region) {
			for _, pi := range r.Pis {
				tables(pi.Of)
			}
			for i := range r.Stmts {
				for _, a := range r.Stmts[i].Args {
					tables(a)
				}
				for _, sub := range r.Stmts[i].Sub {
					in(sub)
				}
			}
			if r.T == TBranch {
				in(r.Then)
				in(r.Else)
			}
		}
		in(t.e.body)
	}
	w.believes(t)
	to := func(v V) V {
		if x, ok := t.is[v]; ok {
			return x
		}
		if x, ok := one[v]; ok {
			return x
		}
		if s, ok := w.c.again[v]; ok {
			return w.made(t, v, s)
		}
		return v
	}
	w.region(t, t.e.body, to)
}

// believes says in the text what was proven of the numbers a piece takes from where they were kept, a row, a message or the loop's own variables, each of which holds many values and says nothing of one. What is proven of a piece rests on
// it, and a reader of the text alone (ir/judge) had no reason for it, or found an arm that no run takes to deny it. An assumption is no code.
func (w *world) believes(t *doing) {
	for _, v := range sorted(t.is) {
		x := t.is[v]
		lo, hi, ok := core.IntRangeBig(w.f.Types[v])
		if !ok || PlantKeptRangeUnsaid || w.f.Types[x] != "int" && !strings.HasPrefix(w.f.Types[x], "(int ") { // a comparison is of words: of a big integer and of the unsigned word it would be another
			continue
		}
		if a, b, said := core.IntRangeBig(w.f.Types[x]); said && lo.Cmp(a) <= 0 && b.Cmp(hi) <= 0 {
			continue
		}
		for _, end := range []struct {
			o  Op
			at *big.Int
		}{{OGe, lo}, {OLe, hi}} {
			if !end.at.IsInt64() || w.tg.Word.Lo >= end.at.Int64() || w.tg.Word.Hi <= end.at.Int64() { // the word itself says nothing
				continue
			}
			w.add(Stmt{Op: OAssume, Args: []V{w.op(end.o, x, w.num(end.at.Int64()))}})
		}
	}
}

// PlantKeptRangeUnsaid says nothing of them (TestWhatWasProvenOfAKeptValueIsSaid).
var PlantKeptRangeUnsaid bool

// PlantConstantTableAgain writes a numeral of a constant at each place that reads it, as a number is: the length a guard asked is another table's than the arm reads, and the function does not verify (TestAMessagesNumberIsHeldBySet).
var PlantConstantTableAgain bool

// made is a constant written again, or the process's own name.
func (w *world) made(t *doing, v V, s Stmt) V {
	if n, _ := opOf(&s); n == core.SelfName {
		return t.name
	}
	s.Res = []V{w.fresh(w.f.Types[v])}
	return w.add(s)
}

// region writes one of a piece's regions, and how it ends.
func (w *world) region(t *doing, r *Region, to func(V) V) {
	for i := range r.Stmts {
		w.stmt(t, r.Stmts[i], to)
	}
	if j := w.c.jumps[r]; j != nil {
		w.jump(t, j, to)
		return
	}
	switch r.T {
	case TBranch:
		w.branch(to(r.Cond), func() { w.region(t.arm(), r.Then, to) }, func() { w.region(t.arm(), r.Else, to) })
	default:
		w.r.T = r.T
		w.r.Args = nil
		for _, a := range r.Args {
			w.r.Args = append(w.r.Args, to(a))
		}
	}
}

// arm is t in a region of its own, whose row's beginnings are found there.
func (t *doing) arm() *doing {
	u := *t
	u.row = map[string]V{}
	for k, v := range t.row {
		u.row[k] = v
	}
	return &u
}

func (w *world) stmt(t *doing, s Stmt, to func(V) V) {
	name, of := opOf(&s)
	args := make([]V, len(s.Args))
	if len(s.Res) == 1 {
		if _, ok := w.c.again[s.Res[0]]; ok {
			return // where it is read
		}
	}
	for i, a := range s.Args {
		args[i] = to(a)
	}
	switch name {
	case core.StartName:
		w.learns(t)
		t.is[s.Res[0]] = w.start(w.units[of], args)
		w.inherits(t, t.is[s.Res[0]])
		return
	case core.SendName:
		if w.out {
			w.sendIn(w.tg.Prims.At(s.Name), args)
			return
		}
		w.learns(t)
		w.send(t, w.tg.Prims.At(s.Name), args)
		return
	case core.WatchName:
		w.learns(t)
		w.watched(t, w.tg.Prims.At(s.Name), args)
		return
	case core.AfterName:
		p, ms := w.tg.Prims.At(s.Name), args[len(args)-1]
		if n, ok := w.known(ms); ok && n != 0 || PlantNoTimeIsATime {
			w.later(p, args)
			return
		}
		// NO TIME IS NOW: `send(a, m, 0)` is `send(a, m)`, in its order with what the process sends (ADR 0303)
		now := func() {
			if w.out {
				w.sendIn(p, args[:len(args)-1])
				return
			}
			w.learns(t)
			w.send(t, p, args[:len(args)-1])
		}
		if n, ok := w.known(ms); ok && n == 0 {
			now()
			return
		}
		w.either(w.op(OEq, ms, w.zero(word)), nil, func() []V { now(); return nil }, func() []V { w.later(p, args); return nil })
		return
	}
	s.Args = args
	store := make([]V, len(s.Store))
	for i, v := range s.Store {
		store[i] = to(v)
	}
	s.Store = store
	subs, out := s.Sub, w.out
	s.Sub = nil
	w.out = out || s.Op == OFn && len(s.Res) == 1 && w.outside[s.Res[0]]
	for _, sub := range subs {
		at := w.r
		x := &Region{Params: sub.Params, Binders: sub.Binders, Pis: pis(sub, to)}
		w.r = x
		w.inner(t, sub, to)
		w.r = at
		s.Sub = append(s.Sub, x)
	}
	w.out = out
	w.add(s)
}

// pis are a region's π-parameters, what they read written before it.
func pis(r *Region, to func(V) V) (out []Pi) {
	for _, p := range r.Pis {
		out = append(out, Pi{p.V, to(p.Of), to(p.Other), p.Rel, p.Len})
	}
	return out
}

// inner writes a region inside a statement, whose π-parameters stay.
func (w *world) inner(t *doing, r *Region, to func(V) V) {
	for i := range r.Stmts {
		w.stmt(t, r.Stmts[i], to)
	}
	x := w.r
	x.T = r.T
	if r.T == TBranch {
		x.Cond = to(r.Cond)
		a, b := &Region{Pis: pis(r.Then, to)}, &Region{Pis: pis(r.Else, to)}
		w.r = a
		w.inner(t, r.Then, to)
		w.r = b
		w.inner(t, r.Else, to)
		x.Then, x.Else = a, b
		return
	}
	for _, a := range r.Args {
		x.Args = append(x.Args, to(a))
	}
}

// send puts a message at the end of what is sent this turn.
func (w *world) send(t *doing, p emit.Prim, args []V) {
	from := w.pastOf(t)
	w.asMessage(p, args[0], args[1:], func(vs map[string][]V) { w.sentBy(from, vs) })
}

// asMessage gives f a message's places, each class's in order: which constructor it is is known where it was written, most often, and is asked where not.
func (w *world) asMessage(p emit.Prim, whom V, parts []V, f func(map[string][]V)) {
	types := w.partTypes(p)
	of := func(k emit.Ctor) {
		key := w.ctorKey(k, types)
		vs := map[string][]V{word: {whom, w.num(int64(w.ctor[key]))}}
		for len(vs[word]) < w.msgHead {
			vs[word] = append(vs[word], w.zero(word))
		}
		for j, i := range k.Took {
			vs[w.spots[key][j].class] = append(vs[w.spots[key][j].class], parts[i])
		}
		for _, cl := range w.classes {
			for len(vs[cl]) < w.msgs[cl] {
				vs[cl] = append(vs[cl], w.zero(cl))
			}
		}
		f(vs)
	}
	if len(p.Msg.Ctors) == 1 {
		of(p.Msg.Ctors[0])
		return
	}
	if n, ok := w.known(parts[0]); ok {
		for _, k := range p.Msg.Ctors {
			if k.Tag == n {
				of(k)
			}
		}
		return
	}
	var from func(j int)
	from = func(j int) {
		if j == len(p.Msg.Ctors)-1 {
			of(p.Msg.Ctors[j])
			return
		}
		w.either(w.op(OEq, parts[0], w.num(p.Msg.Ctors[j].Tag)), nil, func() []V { of(p.Msg.Ctors[j]); return nil }, func() []V { from(j + 1); return nil })
	}
	from(0)
}

// known is a value written just above as a constant.
func (w *world) known(v V) (int64, bool) {
	for i := len(w.r.Stmts) - 1; i >= 0; i-- {
		if s := &w.r.Stmts[i]; len(s.Res) == 1 && s.Res[0] == v {
			if s.Op != OConst {
				return 0, false
			}
			n, ok := ConstValue(s.Lit)
			return n.Int64(), ok
		}
	}
	return 0, false
}

// post is a message written down, each class's places filled.
func (w *world) post(vs map[string][]V) { w.into(w.next, vs) }

func (w *world) into(queue map[string]V, vs map[string][]V) {
	for _, cl := range w.classes {
		if w.msgs[cl] == 0 {
			continue
		}
		for len(vs[cl]) < w.msgs[cl] {
			vs[cl] = append(vs[cl], w.zero(cl))
		}
		w.push(cl, queue[cl], vs[cl]...)
	}
}

// keep puts a message among those left, and gives its number there, from 1; what follows it is next.
func (w *world) keep(vs map[string][]V, next V) V {
	first := w.vec("at", word, w.loose, w.zero(word))
	return w.either(w.op(OEq, first, w.zero(word)), []string{word}, func() []V {
		for _, cl := range w.classes {
			if w.msgs[cl] > 0 {
				w.push(cl, w.left[cl], vs[cl]...)
			}
		}
		w.push(word, w.links, next)
		return []V{w.vec("size", word, w.links)}
	}, func() []V {
		i := w.op(OSub, first, w.num(1))
		w.vec("put", word, w.loose, w.zero(word), w.vec("at", word, w.links, i))
		for _, cl := range w.classes {
			if w.msgs[cl] > 0 {
				b := w.offset(i, w.msgs[cl])
				for j, x := range vs[cl] {
					w.vec("put", cl, w.left[cl], w.plus(b, int64(j)), x)
				}
			}
		}
		w.vec("put", word, w.links, i, next)
		return []V{first}
	})[0]
}

// taken is a message of those left no more: it has gone to its process. One of the queue's is none.
func (w *world) taken(t *doing) {
	if t.e.kind != receives || !t.e.of.passes {
		return
	}
	look, prev, zero := t.loop[w.ix.look], t.loop[w.ix.prev], w.zero(word)
	w.either(w.op(OEq, look, zero), nil, func() []V { return nil }, func() []V {
		b := w.at(t.arm(), word)
		i := w.op(OSub, look, w.num(1))
		next := w.vec("at", word, w.links, i)
		w.either(w.op(OEq, prev, zero), nil, func() []V { w.vec("put", word, w.rowV[word], w.plus(b, rowFirst), next); return nil }, func() []V {
			w.vec("put", word, w.links, w.op(OSub, prev, w.num(1)), next)
			return nil
		})
		w.either(w.op(OEq, next, zero), nil, func() []V { w.vec("put", word, w.rowV[word], w.plus(b, rowLast), prev); return nil }, func() []V { return nil })
		w.vec("put", word, w.links, i, w.vec("at", word, w.loose, zero))
		w.vec("put", word, w.loose, zero, look)
		return nil
	})
}

// leaves is a message no arm takes: the queue's is put last of those its process left, one of those stays where it is, and the next of them is looked at.
func (w *world) leaves(t *doing) {
	look, zero := t.loop[w.ix.look], w.zero(word)
	b := w.at(t, word)
	w.branch(w.op(OEq, look, zero), func() {
		if PlantLeftLost {
			w.goOn(t)
			return
		}
		vs := map[string][]V{}
		for _, cl := range w.classes {
			for i := range w.msgs[cl] {
				vs[cl] = append(vs[cl], w.vec("at", cl, t.src[cl], w.plus(w.offset(t.idx, w.msgs[cl]), int64(i))))
			}
		}
		n := w.keep(vs, zero)
		last := w.vec("at", word, w.rowV[word], w.plus(b, rowLast))
		w.either(w.op(OEq, last, zero), nil, func() []V { w.vec("put", word, w.rowV[word], w.plus(b, rowFirst), n); return nil }, func() []V {
			w.vec("put", word, w.links, w.op(OSub, last, w.num(1)), n)
			return nil
		})
		w.vec("put", word, w.rowV[word], w.plus(b, rowLast), n)
		w.goOn(t)
	}, func() {
		next := w.vec("at", word, w.links, w.op(OSub, look, w.num(1)))
		w.branch(w.op(OEq, next, zero), func() { w.goOn(t) }, func() { w.again(t, map[int]V{w.ix.look: next, w.ix.prev: look}) })
	})
}

// PlantLeftLost loses a message no arm takes (TestAProgramOfProcessesRuns).
var PlantLeftLost bool

// watched has the process told when a's ends: its two messages are left with that one, or sent, where it has ended.
func (w *world) watched(t *doing, p emit.Prim, args []V) {
	a, n := args[0], p.Msg.Parts
	fin, bad := args[1:1+n], args[1+n:]
	of := &doing{name: a, row: map[string]V{"": w.rowOf(a)}}
	b := w.at(of, word)
	zero := w.zero(word)
	w.either(w.op(OEq, w.vec("at", word, w.rowV[word], b), a), nil, func() []V {
		at := w.plus(b, rowWatch)
		first := w.vec("at", word, w.rowV[word], at)
		w.asMessage(p, t.name, bad, func(vs map[string][]V) {
			second := w.keep(vs, first)
			w.asMessage(p, t.name, fin, func(vs map[string][]V) { w.vec("put", word, w.rowV[word], at, w.keep(vs, second)) })
		})
		w.forgets(b)
		return nil
	}, func() []V { // how it ended is what is asked of those that crashed
		types := []string{word}
		loop := Stmt{Op: OLoop, Halts: true, Args: []V{w.vec("size", word, w.crashed)}, Res: []V{w.fresh(word)}}
		in := &Region{Params: []V{w.fresh(word)}}
		loop.Sub = []*Region{in}
		outer := w.r
		w.r = in
		i := in.Params[0]
		w.branch(w.op(OEq, i, zero), func() { w.r.T, w.r.Args = TBreak, []V{zero} }, func() {
			j := w.op(OSub, i, w.num(1))
			w.branch(w.op(OEq, w.vec("at", word, w.crashed, j), a), func() { w.r.T, w.r.Args = TBreak, []V{i} }, func() { w.r.T, w.r.Args = TContinue, []V{j} })
		})
		w.r = outer
		found := w.add(loop)
		_ = types
		w.either(w.op(OEq, found, zero), nil, func() []V {
			from := w.pastOfDead(a)
			w.asMessage(p, t.name, fin, func(vs map[string][]V) { w.sentBy(from, vs) })
			w.asMessage(p, t.name, bad, w.dropAll)
			return nil
		}, func() []V {
			from := w.pastOfDead(a)
			w.asMessage(p, t.name, bad, func(vs map[string][]V) { w.sentBy(from, vs) })
			w.asMessage(p, t.name, fin, w.dropAll)
			return nil
		})
		return nil
	})
}

// forgets takes out of those a process tells of its end two that have ended themselves, or passes two that have not, from where it stopped the last time: a hand that goes round. A server is watched by each that asks
// it, for as long as the answer takes, and they were kept until the server's end: 600 MB for four million (servers-2026-12-26 §5). Each `watch` puts in one and the hand passes two, so when it has been round, those
// that had ended when it began are out, and there are never more than about twice those that watch.
func (w *world) forgets(b V) {
	if PlantDeadWatchersKept {
		return
	}
	zero := w.zero(word)
	hand := w.plus(b, rowHand)
	after := func(i V) V { return w.op(OSub, w.vec("at", word, w.links, w.op(OSub, i, w.num(1))), w.num(1)) } // where the one after i is said
	loop := Stmt{Op: OLoop, Halts: true, Args: []V{w.num(2)}}
	in := &Region{Params: []V{w.fresh(word)}}
	loop.Sub = []*Region{in}
	outer := w.r
	w.r = in
	left := in.Params[0]
	w.branch(w.op(OEq, left, zero), func() { w.r.T = TBreak }, func() {
		prev := w.vec("at", word, w.rowV[word], hand)
		first := w.op(OEq, prev, zero)
		i := w.either(first, []string{word}, func() []V { return []V{w.vec("at", word, w.rowV[word], w.plus(b, rowWatch))} }, func() []V { return []V{w.vec("at", word, w.links, after(prev))} })[0]
		w.either(w.op(OEq, i, zero), nil, func() []V { w.vec("put", word, w.rowV[word], hand, zero); return nil }, func() []V {
			fin := w.op(OSub, i, w.num(1))
			who := w.vec("at", word, w.left[word], w.plus(w.offset(fin, w.msgs[word]), msgTo))
			its := w.vec("at", word, w.rowV[word], w.offset(w.rowOf(who), w.rows[word]))
			w.either(w.op(OEq, its, who), nil, func() []V { w.vec("put", word, w.rowV[word], hand, i); return nil }, func() []V {
				bad := after(i)
				next := w.vec("at", word, w.links, bad)
				w.drop(w.left, fin)
				w.drop(w.left, bad)
				w.either(first, nil, func() []V { w.vec("put", word, w.rowV[word], w.plus(b, rowWatch), next); return nil }, func() []V { w.vec("put", word, w.links, after(prev), next); return nil })
				w.vec("put", word, w.links, bad, w.vec("at", word, w.loose, zero))
				w.vec("put", word, w.loose, zero, i)
				return nil
			})
			return nil
		})
		w.r.T, w.r.Args = TContinue, []V{w.op(OSub, left, w.num(1))}
	})
	w.r = outer
	w.add(loop)
}

// PlantDeadWatchersKept keeps who has ended among those told of an end (TestAWatcherThatEndsIsForgotten).
var PlantDeadWatchersKept bool

// tells sends each that watched a process what it is told of its end, and gives back where those were kept.
func (w *world) tells(b V, crashed bool) {
	zero := w.zero(word)
	loop := Stmt{Op: OLoop, Halts: true, Args: []V{w.vec("at", word, w.rowV[word], w.plus(b, rowWatch))}}
	in := &Region{Params: []V{w.fresh(word)}}
	loop.Sub = []*Region{in}
	outer := w.r
	w.r = in
	i := in.Params[0]
	w.branch(w.op(OEq, i, zero), func() { w.r.T = TBreak }, func() {
		fin := w.op(OSub, i, w.num(1))
		second := w.vec("at", word, w.links, fin)
		bad := w.op(OSub, second, w.num(1))
		next := w.vec("at", word, w.links, bad)
		say, not := fin, bad
		if crashed {
			say, not = bad, fin
		}
		w.drop(w.left, not)
		vs := map[string][]V{}
		for _, cl := range w.classes {
			for j := range w.msgs[cl] {
				vs[cl] = append(vs[cl], w.vec("at", cl, w.left[cl], w.plus(w.offset(say, w.msgs[cl]), int64(j))))
			}
		}
		if w.drawn != nil {
			w.told(vs)
		} else {
			w.post(vs)
		}
		w.vec("put", word, w.links, bad, w.vec("at", word, w.loose, zero))
		w.vec("put", word, w.loose, zero, i)
		w.r.T, w.r.Args = TContinue, []V{next}
	})
	w.r = outer
	w.add(loop)
}

// start is a new process doing u on args: a row, one that is free or a new one, and a message that has it begin.
func (w *world) start(u *procUnit, args []V) V {
	size := w.vec("size", word, w.free)
	row := w.either(w.op(OEq, size, w.zero(word)), []string{word}, func() []V { return []V{w.newRow()} }, func() []V {
		n := w.op(OSub, size, w.num(1))
		p := w.vec("at", word, w.free, n)
		w.vec("cut", word, w.free, n)
		return []V{p}
	})[0]
	return w.set(u, row, args)
}

// begin is main, the first process.
func (w *world) begin(u *procUnit, args []V) { w.set(u, w.newRow(), args) }

func (w *world) newRow() V {
	n := w.vec("size", word, w.rowV[word])
	p := n
	if w.rows[word] > 1 {
		p = w.op(ODiv, n, w.num(int64(w.rows[word])))
	}
	for _, cl := range w.classes {
		if w.rows[cl] == 0 {
			continue
		}
		var xs []V
		if cl == word {
			xs = append(xs, p)
		}
		for len(xs) < w.rows[cl] {
			xs = append(xs, w.zero(cl))
		}
		w.push(cl, w.rowV[cl], xs...)
	}
	return p
}

func (w *world) set(u *procUnit, row V, args []V) V {
	t := &doing{e: u.begin, row: map[string]V{"": row}}
	b := w.at(t, word)
	name := w.vec("at", word, w.rowV[word], b)
	w.vec("put", word, w.rowV[word], w.plus(b, rowAt), w.num(int64(u.begin.code)))
	for i, p := range u.f.Params {
		if u.begin.need[p] {
			w.vec("put", w.classOf(p), w.rowV[w.classOf(p)], w.place(t, p), args[i])
		}
	}
	if w.drawn != nil {
		w.goesOn(name)
		return name
	}
	w.post(map[string][]V{word: {name}})
	return name
}

func (w *world) jump(t *doing, j *jump, to func(V) V) {
	val := func(v V) V {
		if a, ok := j.set[v]; ok {
			return to(a)
		}
		return to(v)
	}
	if j.how != passes {
		w.learns(t)
	}
	switch j.how {
	case ends, crashes:
		if t.e.of.name == w.c.main && j.how == ends {
			w.r.T = TBreak
			var args []V
			for _, a := range j.args {
				args = append(args, to(a))
			}
			w.r.Args = args
			return
		}
		w.dies(t, j.how == crashes)
	case passes:
		w.leaves(t)
	case stopAt:
		w.taken(t)
		// a place is written where it is not what the row holds already
		var vs, xs []V
		for _, v := range sorted(j.to.need) {
			x := val(v)
			if t.kept[v] && x == t.is[v] {
				continue
			}
			vs, xs = append(vs, v), append(xs, x)
		}
		for i, v := range vs {
			w.keepIn(t, v, xs[i])
		}
		if j.to != t.e {
			w.vec("put", word, w.rowV[word], w.plus(w.at(t, word), rowAt), w.num(int64(j.to.code)))
		}
		if j.to.kind == offered {
			w.goesOn(t.name)
			w.goOn(t)
			return
		}
		w.stopped(t)
	case goTo:
		w.taken(t)
		args := append([]V(nil), t.loop...)
		args[w.ix.at], args[w.ix.name] = w.num(int64(j.to.code)), t.name
		for _, v := range sorted(j.to.need) {
			if x := val(v); w.live[v] && !(t.kept[v] && x == t.is[v]) {
				w.keepIn(t, v, x)
			}
		}
		at := w.ix.slots
		for _, cl := range w.classes {
			for i := range w.goSlots[cl] {
				for _, v := range sorted(j.to.need) {
					if w.classOf(v) == cl && j.to.of.slot[v] == i && !w.live[v] {
						args[at] = val(v)
					}
				}
				at++
			}
		}
		w.r.T, w.r.Args = TContinue, args
	}
}

// dies ends a process: who watched is told, after all it sent, what it left is no one's, its row has another name from here, and is free.
func (w *world) dies(t *doing, crashed bool) {
	b := w.at(t, word)
	zero := w.zero(word)
	if t.e.of.passes {
		w.either(w.op(OEq, w.vec("at", word, w.rowV[word], w.plus(b, rowFirst)), zero), nil, func() []V { return nil }, func() []V {
			first := w.vec("at", word, w.rowV[word], w.plus(b, rowFirst))
			last := w.vec("at", word, w.rowV[word], w.plus(b, rowLast))
			w.dropLeft(first)
			w.vec("put", word, w.links, w.op(OSub, last, w.num(1)), w.vec("at", word, w.loose, zero))
			w.vec("put", word, w.loose, zero, first)
			return nil
		})
	}
	if w.saves {
		w.vec("put", word, w.rowV[word], w.plus(b, rowFirst), zero)
		w.vec("put", word, w.rowV[word], w.plus(b, rowLast), zero)
	}
	if w.watches {
		w.tells(b, crashed)
		w.vec("put", word, w.rowV[word], w.plus(b, rowWatch), zero)
		w.vec("put", word, w.rowV[word], w.plus(b, rowHand), zero)
		if crashed {
			w.push(word, w.crashed, t.name)
		}
	}
	w.buried(t, b)
	// A NAME IS NEVER GIVEN TWICE: a row whose names are all given, 2^32 processes after one another on Go and 2^27 in the browser, is no one's again, −1 being no name.
	w.either(w.op(OGt, t.name, w.num(w.lastName())), nil, func() []V { w.vec("put", word, w.rowV[word], b, w.num(-1)); return nil }, func() []V {
		if !PlantNamesRepeat {
			w.vec("put", word, w.rowV[word], b, w.op(OAdd, t.name, w.num(1<<w.bits())))
		}
		w.push(word, w.free, t.row[""])
		return nil
	})
	w.goOn(t)
}

// HasProcesses says a function has a process's operation in it.
func HasProcesses(f *Func) bool {
	found := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			switch n, _ := opOf(&r.Stmts[i]); n { // a name of the compiler's own begins so too, `#raw:…`, a call's lent out
			case core.ReceiveName, core.SelfName, core.StartName, core.SendName, core.WatchName, core.AfterName:
				found = true
			}
		}
	})
	return found
}
