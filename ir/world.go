package ir

import (
	"errors"
	"fmt"
	"maps"
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A PROGRAM OF PROCESSES RUN AS spec/processes.md §4 SAYS, on the IR the evaluator writes, before any lowering: a world is the processes, what each has waiting, and what is on its way between two;
// one thing happens at a time, and which is the chooser's. So a program's runs are had, one a chooser, and a lowering's are to be among them (lowering-research §8 item 3).

// Processes runs a program of them.
type Processes struct {
	Funcs map[string]*Func // each process's function by its definition's name; the program's own is Main
	Main  string
	Pick  func(n int) int // which of n things that can happen does
	Say   func(name string, args []*big.Int)
	Limit int // the things that may happen
	// Met, where it is not nil, is asked before each choice whether the world as it is has been met: then the run ends with ErrMet, what can come of it being known
	Met func(world string) bool

	procs   []*process
	links   []link
	watch   []watched
	telling bool
}

// link is what from has sent to and it has not been given.
type link struct {
	from, to int
	sent     []sent
}

// sent is a message, and what of each process was before it was sent: the k-th sending of process i is before this one where was[i] >= k (a vector clock, Mattern 1989).
type sent struct {
	m   []cval
	by  int // the process that sent it, below 0 where none did
	was map[int]int
	ms  int64 // for later, by so many thousandths of a second; 0 for now
}

// PlantCauseForgotten lets a message overtake what caused it (TestAMessageDoesNotOvertakeItsCause).
var PlantCauseForgotten bool

// before says that a's sending is before b's, or is no other's.
//
// AND OF TWO FOR LATER, THE ONE DUE FIRST ARRIVES FIRST (ADR 0303). There is no clock here, and how long a step takes is anything: so it is known of two that one is due first where it was asked for before the other by what caused it and has no longer to go. One
// for later and one for now are in no order.
func (a sent) before(b sent) bool {
	if (a.ms > 0) != (b.ms > 0) || a.ms > b.ms {
		return false
	}
	return a.by >= 0 && b.by >= 0 && !PlantCauseForgotten && a.was[a.by] <= b.was[a.by] && a.was[a.by] > 0
}

// tells is a message of p's, sent by the last thing it has done.
func (p *process) tells(m []cval) sent { return sent{m: m, by: p.id, was: maps.Clone(p.knows)} }

type watched struct {
	of, who int
	say     [2][]cval // the message at 'finished, and at 'crashed
}

// process is one, its body run a step at a time by the world's loop: exactly one of all goroutines runs.
type process struct {
	w       *Processes
	id      int
	waiting []sent
	past    strings.Builder // what it was begun with, each thing it has done with another and what it was sent: all that it is a function of
	knows   map[int]int     // how much of what each process has sent is before what it does next
	seen    int             // the waiting ones its `receive` has looked at and left
	wants   bool
	go_     chan bool // true: go on; false: the world has ended
	did     chan bool // false: it has ended
	err     error
}

type (
	worldEnds struct{}
	passed    struct{}
)

// PlantPassForgets loses a message no arm took, where it is left as it was (TestAWorldOfProcesses).
var PlantPassForgets bool

// Run is one run: nil where main came to its end.
func (w *Processes) Run() error {
	defer func() {
		for _, p := range w.procs { // what is still there stops where it is
			if p.did != nil {
				p.go_ <- false
				<-p.did
			}
		}
	}()
	w.begin(w.Main, nil)
	for n := 0; ; n++ {
		if n > w.Limit {
			return fmt.Errorf("the run is longer than %d steps", w.Limit)
		}
		var can []func() error
		for _, p := range w.procs {
			if p.did != nil && (!p.wants || p.seen < len(p.waiting)) {
				can = append(can, func() error { return w.step(p) })
			}
		}
		for i := range w.links {
			if len(w.links[i].sent) > 0 && w.first(i) {
				can = append(can, func() error {
					l := &w.links[i]
					q := w.procs[l.to]
					q.waiting = append(q.waiting, l.sent[0])
					l.sent = l.sent[1:]
					return nil
				})
			}
		}
		if len(can) == 0 {
			return errNothing
		}
		if w.Met != nil && w.Met(w.state()) {
			return ErrMet
		}
		if err := can[w.Pick(len(can))](); err != nil {
			return err
		}
		if w.procs[0].did == nil {
			return w.procs[0].err
		}
	}
}

// first says that nothing on its way to the same process was sent before what link i has first (ADR 0293): of one sender the order is the link's own.
func (w *Processes) first(i int) bool {
	l := &w.links[i]
	for j := range w.links {
		if o := &w.links[j]; j != i && o.to == l.to && len(o.sent) > 0 && o.sent[0].before(l.sent[0]) {
			return false
		}
	}
	return true
}

// Arrivals is how many messages may arrive next: they are the last of what a chooser chooses among, but where it is asked which of those a death tells is told first.
func (w *Processes) Arrivals() (n int) {
	if w.telling {
		return 0
	}
	for i := range w.links {
		if len(w.links[i].sent) > 0 && w.first(i) {
			n++
		}
	}
	return n
}

// ErrMet is a run ended where Met said so.
var ErrMet = errors.New("this world was met before")

// state is the world, written: of each process all that it is a function of, and what waits and is on its way.
func (w *Processes) state() string {
	var b strings.Builder
	for _, p := range w.procs {
		fmt.Fprintf(&b, "%v %v %v %d %s", p.did != nil, p.err, p.wants, p.seen, p.past.String())
		for _, s := range p.waiting {
			b.WriteString(s.String())
		}
		fmt.Fprintf(&b, "%v\n", p.knows)
	}
	for _, l := range w.links {
		if len(l.sent) > 0 {
			fmt.Fprintf(&b, "%d>%d", l.from, l.to)
			for _, s := range l.sent {
				b.WriteString(s.String())
			}
		}
	}
	for _, x := range w.watch {
		fmt.Fprintf(&b, "|%d %d", x.of, x.who)
		writeVals(&b, x.say[0])
		writeVals(&b, x.say[1])
	}
	return b.String()
}

func (s sent) String() string {
	var b strings.Builder
	writeVals(&b, s.m)
	fmt.Fprintf(&b, "%d%v+%d", s.by, s.was, s.ms)
	return b.String()
}

func writeVals(b *strings.Builder, vs []cval) {
	b.WriteByte('(')
	for _, v := range vs {
		if v.tab {
			fmt.Fprint(b, v.arr, " ")
		} else {
			fmt.Fprint(b, v.i, v.b, " ")
		}
	}
	b.WriteByte(')')
}

// errNothing is a world in which nothing can happen, main waiting.
var errNothing = fmt.Errorf("nothing can happen: every process waits for a message, and none is on its way")

// step has p go on to the next thing it does with another, or to its end.
func (w *Processes) step(p *process) error {
	p.go_ <- true
	if <-p.did {
		return nil
	}
	p.did = nil
	if _, own := p.err.(Abandoned); p.err != nil && !own {
		return p.err // the run's own failure, no crash of the program's
	}
	var told []watched
	for _, x := range w.watch {
		if x.of == p.id {
			told = append(told, x)
		}
	}
	p.knows[p.id]++     // its end is one step, which sends them all: whatever comes of one is after each (ADR 0293)
	for len(told) > 0 { // a set's: of two told by one death neither is first
		i := 0
		if len(told) > 1 {
			w.telling = true
			i = w.Pick(len(told))
			w.telling = false
		}
		w.sends(p, told[i].who, told[i].say[p.how()])
		told = append(told[:i:i], told[i+1:]...)
	}
	return nil
}

// how is which of Ending's two p ended by.
func (p *process) how() int {
	if p.err != nil {
		return 1
	}
	return 0
}

func (w *Processes) send(by *process, to int, m []cval) {
	if w.procs[to].did != nil {
		by.knows[by.id]++
		w.sends(by, to, m)
	}
}

func (w *Processes) sends(by *process, to int, m []cval) {
	if w.procs[to].did == nil {
		return
	}
	from, said := by.id, by.tells(m)
	for i := range w.links {
		if w.links[i].from == from && w.links[i].to == to {
			w.links[i].sent = append(w.links[i].sent, said)
			return
		}
	}
	w.links = append(w.links, link{from, to, []sent{said}})
}

func (w *Processes) begin(name string, args []cval) int {
	f := w.Funcs[name]
	p := &process{w: w, id: len(w.procs), go_: make(chan bool), did: make(chan bool), knows: map[int]int{}}
	w.procs = append(w.procs, p)
	p.saw(name, args...)
	did := p.did
	go func() {
		defer func() {
			switch x := recover().(type) {
			case nil, worldEnds:
			case error:
				p.err = x
			default:
				p.err = fmt.Errorf("%v", x)
			}
			did <- false
		}()
		p.awaits()
		if f == nil {
			panic(fmt.Errorf("no process %s", core.ShowName(name)))
		}
		in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, world: p, quiet: true, budget: 1 << 30}
		in.host = func(n string, args []cval) ([]cval, bool) {
			out, ok := says(w.Say, n, args)
			if ok && !PlantOutsideWithNext {
				p.happens() // another may do something on the outside before this one does its next
			}
			return out, ok
		}
		for i, v := range f.Params {
			in.bind(v, args[i])
		}
		in.region(f.Body)
	}()
	return p.id
}

// PlantOutsideWithNext has a process do what it does on the outside and what follows as one thing, as before (TestAnOrderDrawnIsOneTheMeaningAllows).
var PlantOutsideWithNext bool

// says is a host's operation as a run has it: said, and answered by 0.
func says(say func(string, []*big.Int), n string, args []cval) ([]cval, bool) {
	if say == nil || n == "abandon" {
		return nil, false
	}
	var ns []*big.Int
	for _, a := range args {
		if a.tab {
			ns = append(ns, a.arr...)
		} else if a.i != nil {
			ns = append(ns, a.i)
		}
	}
	say(n, ns)
	return []cval{intv(0), intv(0), intv(0)}, true
}

// RunOne runs the one function a program of processes is made into (schedule.go), the tables that grow by their laws: T*'s, targets/go/proc.oro's.
func RunOne(f *Func, budget int, say func(name string, args []*big.Int)) error {
	return RunOneFrom(f, budget, -1, say)
}

// RunOneFrom is RunOne in the order drawn from seed, where the function was made to draw one (orders.go), below 0 the one it was made with.
func RunOneFrom(f *Func, budget int, seed int64, say func(name string, args []*big.Int)) (err error) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case error:
			err = x
		default:
			err = fmt.Errorf("%v", x)
		}
	}()
	in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, quiet: true, whole: true, budget: budget}
	var vecs [][]cval
	var clock int64 // one that goes on by what is waited, and by nothing else, so two times asked for may be one
	in.host = func(n string, args []cval) ([]cval, bool) {
		switch n {
		case "proc/order.seed":
			return []cval{intv(seed)}, true
		case "proc/clock.micros":
			return []cval{intv(clock)}, true
		case "proc/clock.pause":
			clock += args[0].i.Int64()
			return []cval{intv(0)}, true
		}
		op, ok := strings.CutPrefix(strings.TrimPrefix(n, "#raw:"), "proc/vec")
		if !ok {
			return says(say, n, args)
		}
		op, _, _ = strings.Cut(op[1:], "#")
		if op == "empty" {
			vecs = append(vecs, nil)
			return []cval{intv(int64(len(vecs) - 1))}, true
		}
		v := &vecs[args[0].i.Int64()]
		at := func() int {
			i := args[1].i.Int64()
			if i < 0 || i >= int64(len(*v)) {
				panic(outside("%s at %d of %d", op, i, len(*v)))
			}
			return int(i)
		}
		switch op {
		case "push":
			*v = append(*v, args[1].els...)
			return nil, true
		case "at", "take":
			return []cval{(*v)[at()]}, true
		case "put":
			(*v)[at()] = args[2]
			return nil, true
		case "size":
			return []cval{intv(int64(len(*v)))}, true
		case "cut":
			if n := args[1].i.Int64(); n < 0 || n > int64(len(*v)) {
				panic(outside("cut to %d of %d", n, len(*v)))
			}
			*v = append([]cval(nil), (*v)[:args[1].i.Int64()]...)
			return nil, true
		}
		return nil, false
	}
	in.region(f.Body)
	return nil
}

// saw keeps what p is a function of, where it is asked whether a world was met.
func (p *process) saw(what string, vs ...cval) {
	if p.w.Met != nil {
		p.past.WriteString(what)
		writeVals(&p.past, vs)
	}
}

// awaits stops p until the world has it go on.
func (p *process) awaits() {
	if !<-p.go_ {
		panic(worldEnds{})
	}
}

// happens has the world choose again, p having done something.
func (p *process) happens() {
	p.saw(".")
	p.did <- true
	p.awaits()
}

// op is one of a process's operations; took says the region's rest is done with it.
func (p *process) op(in *interp, s *Stmt, r *Region, i int) (exit, bool) {
	name, of, _ := strings.Cut(s.Name, ":")
	args := make([]cval, len(s.Args))
	for k, v := range s.Args {
		args[k] = in.env[v]
	}
	switch name {
	case core.SelfName:
		in.bind(s.Res[0], intv(int64(p.id)))
	case core.StartName:
		q := p.w.begin(of, args)
		maps.Copy(p.w.procs[q].knows, p.knows) // what its starter did is before all it does
		in.bind(s.Res[0], intv(int64(q)))
		p.saw("", intv(int64(q)))
		p.happens()
	case core.SendName:
		p.w.send(p, int(args[0].i.Int64()), args[1:])
		p.happens()
	case core.WatchName:
		n := 1 + (len(args)-1)/2
		x := watched{of: int(args[0].i.Int64()), who: p.id, say: [2][]cval{args[1:n], args[n:]}}
		if q := p.w.procs[x.of]; q.did == nil {
			p.w.send(q, x.who, x.say[q.how()])
		} else {
			p.w.watch = append(p.w.watch, x)
		}
		p.happens()
	case core.AfterName: // on its way by itself, in a list of its own
		to, m, ms := int(args[0].i.Int64()), args[1:len(args)-1], args[len(args)-1].i.Int64()
		if ms == 0 { // for now, and so as any is
			p.w.send(p, to, m)
		} else if p.w.procs[to].did != nil {
			p.knows[p.id]++
			s := p.tells(m)
			s.ms = ms
			p.w.links = append(p.w.links, link{-1 - len(p.w.links), to, []sent{s}})
		}
		p.happens()
	case core.YieldName:
		p.happens()
	case core.PassName:
		panic(passed{})
	case core.ReceiveName:
		p.seen = 0
		for {
			p.wants = true
			p.happens()
			p.wants = false
			m := p.waiting[p.seen]
			p.saw("", m.m...)
			for k, v := range s.Res {
				in.bind(v, m.m[k])
			}
			at := p.seen
			p.waiting = append(append([]sent(nil), p.waiting[:at]...), p.waiting[at+1:]...)
			knew := maps.Clone(p.knows)
			if m.ms == 0 { // one for later is sent by no one, and tells nothing of what was before it (ADR 0293)
				for q, n := range m.was {
					p.knows[q] = max(p.knows[q], n)
				}
			}
			out, left := p.arms(in, r, i+1)
			if !left {
				return out, true
			}
			p.knows = knew
			if PlantPassForgets {
				continue
			}
			p.waiting = append(append(append([]sent(nil), p.waiting[:at]...), m), p.waiting[at:]...)
			p.seen = at + 1
		}
	default:
		return exit{}, false
	}
	return exit{}, false
}

// arms runs what follows a `receive`, left where no arm takes the message: before anything else is done, so nothing is undone.
func (p *process) arms(in *interp, r *Region, i int) (out exit, left bool) {
	defer func() {
		if x := recover(); x != nil {
			if _, ok := x.(passed); !ok {
				panic(x)
			}
			left = true
		}
	}()
	return in.rest(r, i), false
}
