//go:build ignore

// PROCESSES ON SEVERAL PROCESSORS, A TURN AT A TIME, by hand (docs/parallel-research.md §3). A turn is what ir/schedule.go has already: the messages there are, taken in order, and what they send, taken next. Here the
// messages of a turn are shared out by whom they are for, each part done by a processor of its own, and what was sent is put where one processor would have put it: a message's place is the number of
// those sent by the messages before its sender's, and its own number among its sender's, a sum of prefixes. So the run is one processor's run, whatever their number.
//
//	go run turns.go same SEEDS            random programs, each on 1, 2, 3, 4, 8 and 16 processors against one queue: what each process was sent, in order, and what was said, in order
//	go run turns.go same SEEDS thread     the same with a planted fault, what is sent in a turn put in the order of the threads and not of the messages; and `loose`, a watcher told at once of an end of the same turn
//	go run turns.go width                 how much of three programs may be done at once, counted and not timed: a step 10, and the work it says
//	go run turns.go time PROGRAM P W K S A  ns a message: PROGRAM ask, jobs or chain; W, the work of a step; K, how many wakings of a thread a turn has to be worth before it is shared out (0: always);
//	                                        S, how many messages a process takes in a turn (0: all);
//	                                        A, 1 where a process is done by whichever processor is free, 0 by the one of its number
//
// TIMES ARE FOR A QUIET MACHINE, and none has been taken (all.sh).
package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// ---- a world

type msg struct {
	to   int32 // −1: nothing, a place kept for one who was not told
	what int32
	a, b int64
	addr int32
	free int64 // measured: when what sent it was done, on processors without number
}

type proc struct {
	kind  int32
	live  bool
	at    int32
	s     [5]int64
	peers []int32
	canon uint64 // who it is in any run: whose child, and which
	begun uint64
	trace uint64 // what it was sent, in order
	turn  int    // the last it did something in, and how many messages it took then
	took  int
	free  int64 // measured: when it was done
}

// rows never move, so one may be made while others are read
const chunk = 1 << 12

type table struct {
	mu   sync.Mutex
	part atomic.Pointer[[]*[chunk]proc]
	n    int32
}

func (t *table) at(i int32) *proc { return &(*t.part.Load())[i/chunk][i%chunk] }

// more gives a worker a run of new rows, its own.
func (t *table) more(k int32) (from, to int32) {
	t.mu.Lock()
	defer t.mu.Unlock()
	var ps []*[chunk]proc
	if p := t.part.Load(); p != nil {
		ps = *p
	}
	for int32(len(ps))*chunk < t.n+k {
		ps = append(slices.Clone(ps), new([chunk]proc))
	}
	t.part.Store(&ps)
	t.n += k
	return t.n - k, t.n
}

type sent struct {
	by int32 // the place of the message whose step sent it
	m  msg
}

type watch struct {
	by   int32
	slot int32 // its place among what the worker sent
	of   int32
	who  int32
	what int32
}

type ended struct {
	by      int32
	p       int32
	crashed bool
}

// doer is one processor's.
type doer struct {
	w        *world
	id       int
	by       int32
	me       int32
	out      []sent
	watches  []watch
	ends     []ended
	from, to int32 // rows of its own
	said     *[]int64
	kept     []int32 // the messages of this turn it left for the next, their process having had its share
	cost     int64   // of the step: 10, and the work it says
	_        [64]byte
}

type step func(d *doer, p *proc, m msg)

type world struct {
	rows     table
	kinds    []step
	tied     []bool // by kind: does something outside, so done by the first processor, in order
	now      []msg
	next     []msg
	base     []int32
	watched  map[int32][]watch
	crashed  map[int32]bool
	said     []int64
	over     bool // main has ended
	doers    []*doer
	team     *team
	fault    string
	turns    int
	msgs     int
	share    int     // the messages a process takes in a turn at most, 0 being all there are
	direct   bool    // one queue as ir/schedule.go has it, a watch and an end done where they are met: what the rest is held to
	anywhere bool    // a process is done by whichever processor is free, and not by the one of its number
	whom     []int32 // of the turn, each process once, those tied first
	tiedTo   int
	first    []int32 // by process, the first message for it, and by message the one after for the same: −1 where there is none
	last     []int32
	after    []int32
	claimed  atomic.Int32
	keep     []msg
	measure  bool
	cost     map[int32]int64 // of the turn, a process
	sums     [4][3]int64     // for 2, 4, 8 and 16 processors: as long as the turns must be, as a process on the processor of its number has them
	total    int64
	path     int64
	k        float64 // wakings a turn has to be worth
	perMsg   float64 // ns a message, of late
	shared   int     // turns shared out
	mostlyOn bool
}

func (d *doer) send(to, what int32, a, b int64, addr int32) {
	d.out = append(d.out, sent{d.by, msg{to, what, a, b, addr, 0}})
}

func (d *doer) start(kind int32, s [5]int64, peers ...int32) int32 {
	if d.from == d.to {
		d.from, d.to = d.w.rows.more(64)
	}
	n := d.from
	d.from++
	p, q := d.w.rows.at(d.me), d.w.rows.at(n)
	p.begun++
	*q = proc{kind: kind, live: true, s: s, peers: append([]int32(nil), peers...), canon: mix(p.canon, p.begun)}
	d.send(n, 0, 0, 0, 0)
	return n
}

// watching keeps a place where the caller will be told, if a has ended before this.
func (d *doer) watching(a, what int32) {
	if w := d.w; w.direct {
		if w.rows.at(a).live {
			w.watched[a] = append(w.watched[a], watch{who: d.me, what: what})
		} else {
			d.send(d.me, what, how(w.crashed[a]), 0, 0)
		}
		return
	}
	d.watches = append(d.watches, watch{d.by, int32(len(d.out)), a, d.me, what})
	d.send(-1, 0, 0, 0, 0)
}

func (d *doer) end(crashed bool) {
	w := d.w
	w.rows.at(d.me).live = false
	if w.direct {
		w.crashed[d.me] = crashed
		for _, u := range slices.Backward(w.watched[d.me]) {
			d.send(u.who, u.what, how(crashed), 0, 0)
		}
		delete(w.watched, d.me)
		return
	}
	d.ends = append(d.ends, ended{d.by, d.me, crashed})
}

func how(crashed bool) int64 {
	if crashed {
		return 1
	}
	return 0
}

// work is n units of it, a unit a multiplication and a shift.
func (d *doer) work(n int, x uint64) uint64 {
	d.cost += int64(n)
	return work(n, x)
}

func (d *doer) say(x int64) { *d.said = append(*d.said, x) }

func mix(a, b uint64) uint64 {
	x := (a ^ b) * 0x9E3779B97F4A7C15
	return x ^ x>>29
}

func (d *doer) do(i int32) {
	m := d.w.now[i]
	if m.to < 0 {
		return
	}
	p := d.w.rows.at(m.to)
	if !p.live {
		return
	}
	if d.w.share > 0 {
		if p.turn != d.w.turns {
			p.turn, p.took = d.w.turns, 0
		}
		if p.took == d.w.share {
			d.kept = append(d.kept, i)
			return
		}
		p.took++
	}
	d.by, d.me, d.cost = i, m.to, 10
	first := len(d.out)
	p.trace = mix(p.trace, uint64(m.what)<<40^uint64(m.a)<<8^uint64(m.b))
	d.w.kinds[p.kind](d, p, m)
	if d.w.measure {
		p.free = max(p.free, m.free) + d.cost
		for i := range d.out[first:] {
			d.out[first+i].m.free = p.free
		}
		d.w.cost[m.to] += d.cost
		d.w.total, d.w.path = d.w.total+d.cost, max(d.w.path, p.free)
	}
}

// ---- a turn

func newWorld(p int, kinds []step, tied []bool) *world {
	w := &world{kinds: kinds, tied: tied, watched: map[int32][]watch{}, crashed: map[int32]bool{}}
	for i := range p {
		w.doers = append(w.doers, &doer{w: w, id: i, said: &w.said})
	}
	w.team = newTeam(p)
	n, _ := w.rows.more(1)
	*w.rows.at(n) = proc{live: true, canon: 1}
	w.now = append(w.now, msg{to: n})
	return w
}

// waking is what it costs to have the others begin and to wait for them, ns: conc-known's 16,000 for a question and its answer, of two threads asleep.
const waking = 16000.0

func (w *world) run() {
	for len(w.now) > 0 && !w.over {
		w.turns++
		w.msgs += len(w.now)
		if w.measure {
			w.cost = map[int32]int64{}
		}
		n := len(w.doers)
		if w.k > 0 && w.perMsg*float64(len(w.now)) < w.k*waking {
			n = 1 // not worth waking anybody. The clock may choose, since the answer is the same
		}
		if n > 1 {
			w.shared++
		}
		t := time.Time{}
		if w.k > 0 && len(w.now) > 63 {
			t = time.Now()
		}
		w.turn(n)
		if w.measure {
			w.widths()
		}
		if !t.IsZero() {
			w.perMsg = 0.75*w.perMsg + 0.25*float64(time.Since(t).Nanoseconds())*float64(n)/float64(len(w.now))
		}
		w.now, w.next = w.next, w.now[:0]
	}
}

func (w *world) turn(n int) {
	if n == 1 {
		d := w.doers[0]
		for i := range w.now {
			if d.do(int32(i)); w.over {
				return
			}
		}
	} else {
		if w.anywhere {
			w.group()
		}
		w.team.all(n, func(id int) { // by whom they are for: one process, one processor
			d := w.doers[id]
			if w.anywhere {
				w.claims(d)
				return
			}
			for i := range w.now {
				to := w.now[i].to
				if to < 0 {
					continue
				}
				if tied := w.tied[w.rows.at(to).kind]; tied && id != 0 || !tied && int(uint32(to)%uint32(n)) != id {
					continue
				}
				if d.do(int32(i)); id == 0 && w.over {
					return
				}
			}
		})
		if w.over {
			return
		}
	}
	w.tells(n)
	w.next = w.next[:0]
	if w.share > 0 { // what was left goes before what was sent, as it came before
		w.keep = w.keep[:0]
		var left []int32
		for _, d := range w.doers[:n] {
			left = append(left, d.kept...)
			d.kept = d.kept[:0]
		}
		if n > 1 {
			slices.Sort(left)
		}
		for _, i := range left {
			w.keep = append(w.keep, w.now[i])
		}
		w.next = append(w.next, w.keep...)
	}
	if n == 1 { // in order already
		for _, s := range w.doers[0].out {
			w.next = append(w.next, s.m)
		}
		w.doers[0].out = w.doers[0].out[:0]
		return
	}
	if w.fault == "thread" {
		for _, d := range w.doers[:n] {
			for _, s := range d.out {
				w.next = append(w.next, s.m)
			}
			d.out = d.out[:0]
		}
		return
	}
	// how many each message sent, and so where its first goes
	if cap(w.base) < len(w.now)+1 {
		w.base = make([]int32, 2*len(w.now)+1)
	}
	w.base = w.base[:len(w.now)+1]
	clear(w.base)
	for _, d := range w.doers[:n] {
		for i := range d.out {
			w.base[d.out[i].by+1]++
		}
	}
	for i := 1; i < len(w.base); i++ {
		w.base[i] += w.base[i-1]
	}
	had := len(w.next)
	total := had + int(w.base[len(w.base)-1])
	if cap(w.next) < total {
		w.next = append(make([]msg, 0, 2*total), w.next...)
	}
	w.next = w.next[:total]
	w.team.all(n, func(id int) {
		d := w.doers[id]
		for i, k := 0, int32(0); i < len(d.out); i++ {
			if i > 0 && d.out[i].by == d.out[i-1].by {
				k++
			} else {
				k = 0
			}
			w.next[int32(had)+w.base[d.out[i].by]+k] = d.out[i].m
		}
		d.out = d.out[:0]
	})
}

// group puts together the messages for one process, in their order.
func (w *world) group() {
	for len(w.first) < int(w.rows.n) {
		w.first, w.last = append(w.first, -1), append(w.last, -1)
	}
	w.whom, w.after = w.whom[:0], slices.Grow(w.after[:0], len(w.now))[:len(w.now)]
	w.tiedTo = 0
	for i := range w.now {
		to := w.now[i].to
		if to < 0 {
			continue
		}
		w.after[i] = -1
		if w.first[to] < 0 {
			w.first[to] = int32(i)
			w.whom = append(w.whom, to)
			if w.tied[w.rows.at(to).kind] {
				k := len(w.whom) - 1
				w.whom[w.tiedTo], w.whom[k] = w.whom[k], w.whom[w.tiedTo]
				w.tiedTo++
			}
		} else {
			w.after[w.last[to]] = int32(i)
		}
		w.last[to] = int32(i)
	}
	w.claimed.Store(int32(w.tiedTo))
}

// claims does processes as long as there are any: the first processor those tied, whose messages are done in the order of all of them, and then as the others, any that nobody has.
func (w *world) claims(d *doer) {
	if d.id == 0 {
		var is []int32
		for _, to := range w.whom[:w.tiedTo] {
			for i := w.first[to]; i >= 0; i = w.after[i] {
				is = append(is, i)
			}
			w.first[to] = -1
		}
		slices.Sort(is)
		for _, i := range is {
			if d.do(i); w.over {
				return
			}
		}
	}
	const some = 8 // processes at a time
	for {
		k := w.claimed.Add(some) - some
		if int(k) >= len(w.whom) {
			return
		}
		for _, to := range w.whom[k:min(int(k)+some, len(w.whom))] {
			for i := w.first[to]; i >= 0; i = w.after[i] {
				d.do(i)
			}
			w.first[to] = -1
		}
	}
}

// tells has each who watches told of an end, as one processor would: the watches and the ends of a turn in the order of the messages that did them. A place was kept for one who watched what had ended;
// an end's are put after all its step sent.
func (w *world) tells(n int) {
	type event struct {
		by    int32
		d     *doer
		watch *watch
		end   *ended
	}
	var es []event
	for _, d := range w.doers[:n] {
		for i := range d.watches {
			es = append(es, event{d.watches[i].by, d, &d.watches[i], nil})
		}
		for i := range d.ends {
			es = append(es, event{d.ends[i].by, d, nil, &d.ends[i]})
		}
	}
	if len(es) == 0 {
		return
	}
	sort.SliceStable(es, func(i, j int) bool { return es[i].by < es[j].by })
	gone := map[int32]bool{} // ended in this turn, and not yet come to
	for _, e := range es {
		if e.end != nil {
			gone[e.end.p] = true
		}
	}
	late, said := map[*doer]map[int32][]sent{}, map[*doer][]int32{}
	for _, e := range es {
		if x := e.watch; x != nil {
			if !w.rows.at(x.of).live && (!gone[x.of] || w.fault == "loose") {
				e.d.out[x.slot].m = msg{to: x.who, what: x.what, a: how(w.crashed[x.of])}
			} else {
				w.watched[x.of] = append(w.watched[x.of], *x)
			}
			continue
		}
		x := e.end
		gone[x.p] = false
		w.crashed[x.p] = x.crashed
		for _, u := range slices.Backward(w.watched[x.p]) { // the last who watched first, as ir/schedule.go's list has it
			if late[e.d] == nil {
				late[e.d] = map[int32][]sent{}
			}
			if late[e.d][x.by] == nil {
				said[e.d] = append(said[e.d], x.by)
			}
			late[e.d][x.by] = append(late[e.d][x.by], sent{x.by, msg{to: u.who, what: u.what, a: how(x.crashed)}})
		}
		delete(w.watched, x.p)
	}
	for d, by := range late { // after all the step sent, which are together in out
		var out []sent
		for i, x := range d.out {
			out = append(out, x)
			if i+1 == len(d.out) || d.out[i+1].by != x.by {
				out = append(out, by[x.by]...)
				delete(by, x.by)
			}
		}
		for _, b := range said[d] { // of a step that sent nothing
			out = append(out, by[b]...)
		}
		if n == 1 { // where they are read in the order they are in
			slices.SortStableFunc(out, func(a, b sent) int { return int(a.by - b.by) })
		}
		d.out = out
	}
	for _, d := range w.doers[:n] {
		d.watches, d.ends = d.watches[:0], d.ends[:0]
	}
}

func (w *world) widths() {
	for j, n := range []int64{2, 4, 8, 16} {
		var sum, one, first int64 // the turn's, its longest process's, and of those tied to the first processor
		on := map[int64]int64{}
		for p, c := range w.cost {
			sum, one = sum+c, max(one, c)
			if w.tied[w.rows.at(p).kind] {
				first += c
				on[0] += c
			} else {
				on[int64(p)%n] += c
			}
		}
		w.sums[j][0] += max((sum+n-1)/n, one, first)
		most := int64(0)
		for _, c := range on {
			most = max(most, c)
		}
		w.sums[j][1] += most
	}
}

func (w *world) answer() string {
	var sum uint64
	for i := range w.rows.n {
		if p := w.rows.at(i); p.canon != 0 {
			sum += mix(mix(p.canon, p.trace), uint64(p.s[0]))
		}
	}
	return fmt.Sprintf("%016x %v", sum, w.said)
}

// ---- threads that begin together and are waited for

type team struct {
	n     int
	f     func(int)
	most  int
	round atomic.Uint32
	left  atomic.Int32
	mu    sync.Mutex
	wake  *sync.Cond
	quit  bool
}

func newTeam(n int) *team {
	t := &team{n: n}
	t.wake = sync.NewCond(&t.mu)
	for id := 1; id < n; id++ {
		go t.member(id)
	}
	return t
}

func (t *team) member(id int) {
	seen := uint32(0)
	for {
		for spin := 0; spin < 4000 && t.round.Load() == seen; spin++ {
			if spin%200 == 199 {
				runtime.Gosched()
			}
		}
		if t.round.Load() == seen {
			t.mu.Lock()
			for t.round.Load() == seen {
				t.wake.Wait()
			}
			t.mu.Unlock()
		}
		seen++
		if t.quit {
			return
		}
		if id < t.most {
			t.f(id)
		}
		t.left.Add(-1)
	}
}

// all has f done by the first `most`, the caller one of them.
func (t *team) all(most int, f func(int)) {
	t.f, t.most = f, most
	t.left.Store(int32(t.n - 1))
	t.mu.Lock()
	t.round.Add(1)
	t.wake.Broadcast()
	t.mu.Unlock()
	f(0)
	for spin := 0; t.left.Load() > 0; spin++ {
		if spin%200 == 199 {
			runtime.Gosched()
		}
	}
}

func (t *team) close() {
	t.quit = true
	t.mu.Lock()
	t.round.Add(1)
	t.wake.Broadcast()
	t.mu.Unlock()
}

// ---- programs

func work(n int, x uint64) uint64 {
	for range n {
		x = x*6364136223846793005 + 1442695040888963407
		x ^= x >> 31
	}
	return x
}

// chance is a program of any shape: each process by what it is sent and what it holds sends to those it knows, tells of them, begins others, watches, ends, crashes, and some say what they hold.
func chance(seed uint64, p int, fault string) *world {
	any := func(d *doer, p *proc, m msg) {
		x := mix(uint64(p.s[0])^seed, uint64(m.what)<<32^uint64(m.a)^uint64(m.b)<<16)
		p.s[0] = int64(x >> 1)
		if m.addr > 0 && len(p.peers) < 9 {
			p.peers = append(p.peers, m.addr)
		}
		if p.s[1]++; p.s[1] > 40 {
			d.end(false)
			return
		}
		pick := func(k uint64) int32 {
			if len(p.peers) == 0 {
				return d.me
			}
			return p.peers[k%uint64(len(p.peers))]
		}
		for k := range x % 4 {
			y := mix(x, k)
			switch y >> 8 % 8 {
			case 0:
				if p.s[2]++; p.s[2] < 4 && p.canon != 1 || p.s[2] < 9 && p.canon == 1 {
					p.peers = append(p.peers, d.start(int32(1+y>>20%2), [5]int64{int64(y >> 33)}, d.me, pick(y>>12)))
				}
			case 1:
				d.watching(pick(y>>12), int32(y>>30%5))
			case 2:
				d.send(pick(y>>12), int32(y>>30%5), int64(y>>40), 0, pick(y>>16))
			default:
				d.send(pick(y>>12), int32(y>>30%5), int64(y>>40), int64(k), 0)
			}
		}
		if p.kind == 1 {
			d.say(int64(x >> 40 % 1000))
		}
		if p.canon != 1 && x>>50%29 == 0 {
			d.end(x>>49%2 == 0)
		}
	}
	first := func(d *doer, p *proc, m msg) {
		if m.what == 0 && p.at == 0 {
			p.at = 1
			for i := range 6 {
				p.peers = append(p.peers, d.start(int32(1+i%2), [5]int64{int64(i)}, d.me))
			}
			for i := range 24 {
				d.send(p.peers[i%6], int32(i%5), int64(i), 0, p.peers[(i+1)%6])
			}
			return
		}
		any(d, p, m)
	}
	w := newWorld(p, []step{first, any, any}, []bool{false, true, false})
	w.fault = fault
	return w
}

// ask is conc-known's server: c sessions, each r times, do work and ask one of 64 stores, which adds one and answers.
func ask(p, c, r, load int) *world {
	const stores = 64
	mainly := func(d *doer, p *proc, m msg) {
		if m.what == 0 {
			for range stores {
				p.peers = append(p.peers, d.start(1, [5]int64{}))
			}
			for i := range c {
				d.start(2, [5]int64{int64(i), int64(i) * 77, int64(r)}, append([]int32{d.me}, p.peers...)...)
			}
			p.s[1] = int64(c)
			return
		}
		p.s[0] += m.a
		if p.s[1]--; p.s[1] == 0 {
			d.say(p.s[0] % 1000000007)
			d.w.over = true
		}
	}
	store := func(d *doer, p *proc, m msg) {
		if m.what == 1 {
			p.s[0]++
			d.send(m.addr, 2, p.s[0], 0, 0)
		}
	}
	session := func(d *doer, p *proc, m msg) {
		p.s[0] += m.a
		if p.s[2] == 0 {
			d.send(p.peers[0], 3, p.s[0]%1000003, 0, 0)
			d.end(false)
			return
		}
		p.s[2]--
		x := d.work(load, uint64(p.s[1]))
		p.s[1] = int64(x)
		d.send(p.peers[1+x>>40%stores], 1, 0, 0, d.me)
	}
	return newWorld(p, []step{mainly, store, session}, []bool{true, false, false})
}

// jobs is examples/processes/total.oro: a boss, workers that ask for work, one job in 97 a crash, and the time a job takes any of 1 to 16 parts.
func jobs(p, workers, n, load int) *world {
	const ready, sum, over, job, stop = 1, 2, 3, 4, 5
	boss := func(d *doer, p *proc, m msg) {
		hire := func() { d.watching(d.start(1, [5]int64{}, d.me), over) }
		switch m.what {
		case 0:
			p.s[1], p.s[3] = int64(n), int64(workers)
			for range workers {
				hire()
			}
		case ready:
			if p.s[2] < p.s[1] {
				d.send(m.addr, job, p.s[2], 0, 0)
				p.s[2]++
			} else {
				d.send(m.addr, stop, 0, 0, 0)
			}
		case sum:
			p.s[0] += m.a
		case over:
			if m.a == 1 {
				hire()
			} else if p.s[3]--; p.s[3] == 0 {
				d.say(p.s[0])
				d.w.over = true
			}
		}
	}
	worker := func(d *doer, p *proc, m msg) {
		switch m.what {
		case 0:
			d.send(p.peers[0], ready, 0, 0, d.me)
		case job:
			if m.a%97 == 96 {
				d.end(true)
				return
			}
			d.send(p.peers[0], sum, int64(d.work(load*int(1+mix(uint64(m.a), 5)%16), uint64(m.a))%1000), 0, 0)
			d.send(p.peers[0], ready, 0, 0, d.me)
		case stop:
			d.end(false)
		}
	}
	return newWorld(p, []step{boss, worker}, []bool{true, false})
}

// chain is examples/processes/primes.oro to n, a stage a prime, each step with work besides.
func chain(p, n, load int) *world {
	const number, end, prime, done = 1, 2, 3, 4
	mainly := func(d *doer, p *proc, m msg) {
		switch m.what {
		case 0:
			s := d.start(1, [5]int64{}, d.me)
			for i := 2; i <= n; i++ {
				d.send(s, number, int64(i), 0, 0)
			}
			d.send(s, end, 0, 0, 0)
		case prime:
			p.s[0] = p.s[0]*31%1000003 + m.a
		case done:
			d.say(p.s[0])
			d.w.over = true
		}
	}
	sieve := func(d *doer, p *proc, m msg) {
		switch {
		case m.what == number && p.s[0] == 0:
			p.s[0] = m.a
			d.send(p.peers[0], prime, m.a, 0, 0)
			p.peers = append(p.peers, d.start(1, [5]int64{}, p.peers[0]))
		case m.what == number:
			p.s[1] = int64(d.work(load, uint64(p.s[1])))
			if m.a%p.s[0] != 0 {
				d.send(p.peers[1], number, m.a, 0, 0)
			}
		case m.what == end && p.s[0] == 0:
			d.send(p.peers[0], done, 0, 0, 0)
			d.end(false)
		case m.what == end:
			d.send(p.peers[1], end, 0, 0, 0)
			d.end(false)
		}
	}
	return newWorld(p, []step{mainly, sieve}, []bool{true, false})
}

// bounded runs a program of chance, which need not end, for so many turns.
func bounded(w *world, most int) string {
	for len(w.now) > 0 && !w.over && w.turns < most && w.msgs < 200000 {
		w.turns++
		w.msgs += len(w.now)
		w.turn(len(w.doers))
		w.now, w.next = w.next, w.now[:0]
	}
	w.team.close()
	return w.answer()
}

func main() {
	num := func(i int) int { n, _ := strconv.Atoi(os.Args[i]); return n }
	ps := []int{1, 2, 3, 4, 8, 16}
	shares := []int{0, 1, 5}
	hand := map[string]func(p int) *world{
		"ask": func(p int) *world { return ask(p, 300, 20, 10) }, "jobs": func(p int) *world { return jobs(p, 8, 3000, 3) }, "chain": func(p int) *world { return chain(p, 600, 3) },
	}
	switch os.Args[1] {
	case "same":
		fault, bad, msgs, procs, told := "", 0, 0, 0, 0
		if len(os.Args) > 3 {
			fault = os.Args[3]
		}
		differs := func(what string, p, share int, got, want string) {
			if got != want {
				if bad++; bad < 4 {
					fmt.Printf("%s on %d, share %d: %.60s…, one queue %.60s…\n", what, p, share, got, want)
				}
			}
		}
		for _, share := range shares {
			for seed := range uint64(num(2)) {
				one := chance(seed, 1, "")
				one.direct, one.share = true, share
				want := bounded(one, 60)
				msgs, procs, told = msgs+one.msgs, procs+int(one.rows.n), told+len(one.crashed)
				for _, p := range ps {
					for _, any := range []bool{false, true} {
						w := chance(seed, p, fault)
						w.share, w.anywhere = share, any
						differs(fmt.Sprint("seed ", seed), p, share, bounded(w, 60), want)
					}
				}
			}
			for name, f := range hand {
				one := f(1)
				one.direct, one.share = true, share
				one.run()
				for _, p := range ps {
					for _, any := range []bool{false, true} {
						w := f(p)
						w.fault, w.share, w.anywhere = fault, share, any
						w.run()
						w.team.close()
						differs(name, p, share, w.answer(), one.answer())
					}
				}
			}
		}
		fmt.Printf("%d programs of chance and 3 by hand, a process's share of a turn any of %v: %d messages, %d processes, %d ended; each on %v, by number and anywhere: %d differ from one queue\n", num(2), shares, msgs, procs, told, ps, bad)
	case "width":
		fmt.Println("the most that may be had of 2, 4, 8 and 16 processors: by turns, each process anywhere | by turns, a process on the processor of its number | with no turns, first come first done")
		for _, x := range []struct {
			what string
			f    func() *world
		}{
			{"ask, 1 session, 100", func() *world { return ask(1, 1, 1000, 100) }}, {"ask, 100, 100", func() *world { return ask(1, 100, 100, 100) }}, {"ask, 10,000, 100", func() *world { return ask(1, 10000, 10, 100) }},
			{"jobs, 8 workers, 100", func() *world { return jobs(1, 8, 10000, 100) }}, {"jobs, 64 workers, 100", func() *world { return jobs(1, 64, 10000, 100) }},
			{"chain, 300, 100", func() *world { return chain(1, 300, 100) }}, {"chain, 10,000, 100", func() *world { return chain(1, 10000, 100) }},
		} {
			for _, share := range []int{0, 256, 16, 1} {
				w := x.f()
				w.measure, w.share = true, share
				w.run()
				fmt.Printf("%-22s share %3d: %7d turns |", x.what, share, w.turns)
				for j := range 2 {
					for i := range 4 {
						fmt.Printf(" %4.1f", float64(w.total)/float64(w.sums[i][j]))
					}
					fmt.Print(" |")
				}
				for _, n := range []int64{2, 4, 8, 16} {
					fmt.Printf(" %4.1f", float64(w.total)/float64(max(w.total/n, w.path)))
				}
				fmt.Println()
			}
		}
	case "time":
		p, load, k, share, any := num(3), num(4), num(5), num(6), num(7) == 1
		f := map[string]func() *world{
			"ask": func() *world { return ask(p, 1000, 200, load) }, "jobs": func() *world { return jobs(p, 64, 100000, load) }, "chain": func() *world { return chain(p, 5000, load) },
		}[os.Args[2]]
		var ds []float64
		var w *world
		for range 7 {
			w = f()
			w.k, w.share, w.anywhere = float64(k), share, any
			runtime.GC()
			t := time.Now()
			w.run()
			ds = append(ds, float64(time.Since(t).Nanoseconds())/float64(w.msgs))
			w.team.close()
		}
		sort.Float64s(ds)
		fmt.Printf("%s on %d, work %d, k %d, share %d, anywhere %v: %.1f ns a message (min %.1f max %.1f), %d of %d turns shared, says %v\n", os.Args[2], p, load, k, share, any, ds[3], ds[0], ds[6], w.shared, w.turns, w.said)
	}
}
