//go:build ignore

// A server by hand: C sessions, each R times: work on a request of B bytes (its CRC-32), then ask one of S stores to add to a count, and wait for the answer.
//
//	goroutines — a goroutine a process, a channel its mailbox;
//	steps      — a step function a process, P schedulers each on its thread, a process of one scheduler for good. What is sent within one is a push on its queue; what is sent
//	             to another is gathered and handed over under one lock, at the end of a turn or at 64;
//	apart      — steps, P = 2, the sessions on one and the stores on the other, so that every message crosses;
//	locks      — what a good programmer writes where nothing has to wait: 16 goroutines doing the sessions, a lock for each store.
//
// Usage: go run server.go FORM C R B [P]
package main

import (
	"fmt"
	"hash/crc32"
	"os"
	"runtime"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const stores, keys = 64, 1024

var request []byte

type session struct {
	at, sum uint64
	left    int
}

func (s *session) next() (store, key int32) {
	h := uint64(crc32.ChecksumIEEE(request)) // the work
	s.at = s.at*6364136223846793005 + 1442695040888963407 + h
	return int32(s.at >> 40 % stores), int32(s.at >> 20 % keys)
}

func begin(i, r int) session { return session{at: uint64(i) * 0x9E3779B97F4A7C15, left: r} }

// ---- goroutines

type ask struct {
	key  int32
	from chan uint64
}

func goroutines(c, r int) uint64 {
	in := make([]chan ask, stores)
	for i := range in {
		in[i] = make(chan ask, 16)
		go func(in chan ask) {
			var counts [keys]uint64
			for m := range in {
				counts[m.key]++
				m.from <- counts[m.key]
			}
		}(in[i])
	}
	var total atomic.Uint64
	var wg sync.WaitGroup
	for i := 0; i < c; i++ {
		wg.Add(1)
		go func() {
			s, me := begin(i, r), make(chan uint64, 1)
			for ; s.left > 0; s.left-- {
				st, k := s.next()
				in[st] <- ask{k, me}
				s.sum += <-me
			}
			total.Add(s.sum)
			wg.Done()
		}()
	}
	wg.Wait()
	for _, x := range in {
		close(x)
	}
	return total.Load()
}

// ---- locks

func locks(c, r int) uint64 {
	type store struct {
		sync.Mutex
		counts [keys]uint64
	}
	st := make([]store, stores)
	var total atomic.Uint64
	var wg sync.WaitGroup
	for w := 0; w < 16; w++ {
		wg.Add(1)
		go func() {
			for i := w; i < c; i += 16 {
				s := begin(i, r)
				for ; s.left > 0; s.left-- {
					n, k := s.next()
					x := &st[n]
					x.Lock()
					x.counts[k]++
					v := x.counts[k]
					x.Unlock()
					s.sum += v
				}
				total.Add(s.sum)
			}
			wg.Done()
		}()
	}
	wg.Wait()
	return total.Load()
}

// ---- steps

type msg struct {
	to, from int32 // a store is 0..stores-1, a session after them
	key      int32
	n        uint64
}

type inbox struct {
	mu     sync.Mutex
	wake   *sync.Cond
	in     []msg
	asleep bool
	some   atomic.Bool
	_      [64]byte
}

type world struct {
	p        int
	where    func(id int32) int
	boxes    []inbox
	live     atomic.Int64
	total    atomic.Uint64
	sessions []session
	counts   [][keys]uint64
}

const gather = 64

func (w *world) run(me int, first []msg) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	queue, head := first, 0
	out := make([][]msg, w.p)
	flush := func(q int) {
		b := &w.boxes[q]
		b.mu.Lock()
		b.in = append(b.in, out[q]...)
		b.some.Store(true)
		if b.asleep {
			b.asleep = false
			b.wake.Signal()
		}
		b.mu.Unlock()
		out[q] = out[q][:0]
	}
	send := func(m msg) {
		if q := w.where(m.to); q == me {
			queue = append(queue, m)
		} else {
			out[q] = append(out[q], m)
			if len(out[q]) == gather {
				flush(q)
			}
		}
	}
	b := &w.boxes[me]
	for {
		for ; head < len(queue); head++ {
			m := queue[head]
			if m.to < stores {
				c := &w.counts[m.to]
				c[m.key]++
				send(msg{to: m.from, n: c[m.key]})
				continue
			}
			s := &w.sessions[m.to-stores]
			s.sum += m.n
			if s.left == 0 {
				w.total.Add(s.sum)
				if w.live.Add(-1) == 0 {
					for q := range w.boxes {
						x := &w.boxes[q]
						x.mu.Lock()
						x.asleep = false
						x.some.Store(true)
						x.wake.Broadcast()
						x.mu.Unlock()
					}
				}
				continue
			}
			s.left--
			st, k := s.next()
			send(msg{to: st, from: m.to, key: k})
			if head >= 4096 && head*2 > len(queue) { // the queue's done half is given back
				queue = queue[:copy(queue, queue[head+1:])]
				head = -1
			}
		}
		queue, head = queue[:0], 0
		for q := range out {
			if len(out[q]) > 0 {
				flush(q)
			}
		}
		for spin := 0; spin < 2000 && !b.some.Load(); spin++ {
		}
		b.mu.Lock()
		for len(b.in) == 0 {
			if w.live.Load() == 0 {
				b.mu.Unlock()
				return
			}
			b.asleep = true
			b.wake.Wait()
		}
		queue, b.in = b.in, queue
		b.some.Store(false)
		b.mu.Unlock()
	}
}

func steps(c, r, p int, where func(int32) int) uint64 {
	w := &world{p: p, where: where, boxes: make([]inbox, p), sessions: make([]session, c), counts: make([][keys]uint64, stores)}
	for q := range w.boxes {
		w.boxes[q].wake = sync.NewCond(&w.boxes[q].mu)
	}
	w.live.Store(int64(c))
	first := make([][]msg, p)
	for i := range w.sessions {
		w.sessions[i] = begin(i, r)
		id := int32(i + stores)
		first[where(id)] = append(first[where(id)], msg{to: id})
	}
	var wg sync.WaitGroup
	for q := 0; q < p; q++ {
		wg.Add(1)
		go func() { w.run(q, first[q]); wg.Done() }()
	}
	wg.Wait()
	return w.total.Load()
}

func main() {
	form := os.Args[1]
	num := func(i int) int { n, _ := strconv.Atoi(os.Args[i]); return n }
	c, r, b, p := num(2), num(3), num(4), 1
	if len(os.Args) > 5 {
		p = num(5)
	}
	request = make([]byte, b)
	for i := range request {
		request[i] = byte(i * 7)
	}
	run := map[string]func(r int) uint64{
		"goroutines": func(r int) uint64 { return goroutines(c, r) },
		"locks":      func(r int) uint64 { return locks(c, r) },
		"steps":      func(r int) uint64 { return steps(c, r, p, func(id int32) int { return int(id) % p }) },
		"apart": func(r int) uint64 {
			return steps(c, r, 2, func(id int32) int {
				if id < stores {
					return 1
				}
				return 0
			})
		},
	}[form]
	run(r/10 + 1)
	var sum uint64
	var ds []float64
	for i := 0; i < 5; i++ {
		runtime.GC()
		t := time.Now()
		sum = run(r)
		ds = append(ds, float64(time.Since(t).Nanoseconds())/float64(c*r))
	}
	sort.Float64s(ds)
	fmt.Printf("go %s C=%d B=%d P=%d: %.1f ns a question (min %.1f max %.1f), sum %d\n", form, c, b, p, ds[2], ds[0], ds[4], sum)
}
