package ir

import (
	"fmt"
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

	procs []*process
	links []link
	watch []watched
}

// link is what from has sent to and it has not been given.
type link struct {
	from, to int
	sent     [][]cval
}

type watched struct {
	of, who int
	say     [2][]cval // the message at 'finished, and at 'crashed
}

// process is one, its body run a step at a time by the world's loop: exactly one of all goroutines runs.
type process struct {
	w       *Processes
	id      int
	waiting [][]cval
	seen    int // the waiting ones its `receive` has looked at and left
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
			if len(w.links[i].sent) > 0 {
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
		if err := can[w.Pick(len(can))](); err != nil {
			return err
		}
		if w.procs[0].did == nil {
			return w.procs[0].err
		}
	}
}

// errNothing is a world in which nothing can happen, main waiting.
var errNothing = fmt.Errorf("nothing can happen: every process waits for a message, and none is on its way")

// NothingCanHappen says a run ended so.
func NothingCanHappen(err error) bool { return err == errNothing }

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
	for _, x := range w.watch {
		if x.of == p.id {
			w.send(p.id, x.who, x.say[p.how()])
		}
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

func (w *Processes) send(from, to int, m []cval) {
	if w.procs[to].did == nil {
		return
	}
	for i := range w.links {
		if w.links[i].from == from && w.links[i].to == to {
			w.links[i].sent = append(w.links[i].sent, m)
			return
		}
	}
	w.links = append(w.links, link{from, to, [][]cval{m}})
}

func (w *Processes) begin(name string, args []cval) int {
	f := w.Funcs[name]
	p := &process{w: w, id: len(w.procs), go_: make(chan bool), did: make(chan bool)}
	w.procs = append(w.procs, p)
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
			return says(w.Say, n, args)
		}
		for i, v := range f.Params {
			in.bind(v, args[i])
		}
		in.region(f.Body)
	}()
	return p.id
}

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
func RunOne(f *Func, budget int, say func(name string, args []*big.Int)) (err error) {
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

// awaits stops p until the world has it go on.
func (p *process) awaits() {
	if !<-p.go_ {
		panic(worldEnds{})
	}
}

// happens has the world choose again, p having done something.
func (p *process) happens() {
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
		in.bind(s.Res[0], intv(int64(p.w.begin(of, args))))
		p.happens()
	case core.SendName:
		p.w.send(p.id, int(args[0].i.Int64()), args[1:])
		p.happens()
	case core.WatchName:
		n := 1 + (len(args)-1)/2
		x := watched{of: int(args[0].i.Int64()), who: p.id, say: [2][]cval{args[1:n], args[n:]}}
		if q := p.w.procs[x.of]; q.did == nil {
			p.w.send(x.of, x.who, x.say[q.how()])
		} else {
			p.w.watch = append(p.w.watch, x)
		}
		p.happens()
	case core.AfterName: // on its way by itself: when it arrives is the chooser's, and no other message is in order with it
		if to := int(args[0].i.Int64()); p.w.procs[to].did != nil {
			p.w.links = append(p.w.links, link{-1 - len(p.w.links), to, [][]cval{args[1 : len(args)-1]}})
		}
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
			for k, v := range s.Res {
				in.bind(v, m[k])
			}
			at := p.seen
			p.waiting = append(append([][]cval(nil), p.waiting[:at]...), p.waiting[at+1:]...)
			out, left := p.arms(in, r, i+1)
			if !left {
				return out, true
			}
			if PlantPassForgets {
				continue
			}
			p.waiting = append(append(append([][]cval(nil), p.waiting[:at]...), m), p.waiting[at:]...)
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
