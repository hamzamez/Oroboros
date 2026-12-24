//go:build ignore

// What a turn costs, by hand. A scheduler of one thread runs N processes' steps, each a little work on the process's state, in turns of K messages:
//
//	none   — no crash is caught;
//	turn   — one recover round a turn, entered again after a crash;
//	step   — a recover round every step.
//
// And a long step, a loop that adds up a table or runs a generator, with nothing at its back edge, or a count taken down at each and asked at nothing.
//
// Usage: go run turn.go
package main

import (
	"fmt"
	"runtime"
	"sort"
	"time"
)

type proc struct{ a, b, n uint64 }

var ps = make([]proc, 1024)

//go:noinline
func step(p *proc, m uint64) {
	p.a = p.a*6364136223846793005 + m
	p.b ^= p.a >> 29
	if p.n++; p.b == 0x123456789 {
		panic("a crash")
	}
}

func none(n, k int) {
	for i := 0; i < n; i++ {
		step(&ps[i&1023], uint64(i))
	}
}

func turn(n, k int) {
	some := func(lo, hi int) {
		defer func() { recover() }()
		for i := lo; i < hi; i++ {
			step(&ps[i&1023], uint64(i))
		}
	}
	for i := 0; i < n; i += k {
		some(i, min(i+k, n))
	}
}

func each(p *proc, m uint64) {
	defer func() { recover() }()
	step(p, m)
}

func stepwise(n, k int) {
	for i := 0; i < n; i++ {
		each(&ps[i&1023], uint64(i))
	}
}

var table = make([]uint64, 1<<14)
var budget int64
var yields int

//go:noinline
func yield() { yields++; budget = 1 << 16 }

func sum(n, _ int) {
	var s uint64
	for r := 0; r < n; r += len(table) {
		for _, x := range table {
			s += x
		}
	}
	ps[0].a += s
}

func sumCounted(n, _ int) {
	var s uint64
	c := budget // held in a register, as a pass could
	for r := 0; r < n; r += len(table) {
		for _, x := range table {
			s += x
			if c--; c < 0 {
				yield()
				c = budget
			}
		}
	}
	ps[0].a += s
	budget = c
}

func sumOuter(n, _ int) { // the inner loop's trips, which are proven bounded, taken off at once
	var s uint64
	c := budget
	for r := 0; r < n; r += len(table) {
		for _, x := range table {
			s += x
		}
		if c -= int64(len(table)); c < 0 {
			yield()
			c = budget
		}
	}
	ps[0].a += s
	budget = c
}

func gen(n, _ int) {
	x := ps[1].a | 1
	for i := 0; i < n; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	ps[1].a = x
}

func genCounted(n, _ int) {
	x := ps[1].a | 1
	c := budget
	for i := 0; i < n; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if c--; c < 0 {
			yield()
			c = budget
		}
	}
	ps[1].a = x
	budget = c
}

func main() {
	runtime.LockOSThread()
	for i := range table {
		table[i] = uint64(i)
	}
	const n = 1 << 25
	for _, c := range []struct {
		name string
		run  func(n, k int)
		k    int
	}{
		{"steps, nothing caught", none, 0}, {"a catch a turn of 1", turn, 1}, {"a catch a turn of 16", turn, 16}, {"a catch a turn of 256", turn, 256}, {"a catch a step", stepwise, 0},
		{"a sum", sum, 0}, {"a sum, counted at each back edge", sumCounted, 0}, {"a sum, its trips counted at once", sumOuter, 0},
		{"a generator", gen, 0}, {"a generator, counted at each back edge", genCounted, 0},
	} {
		c.run(n/8, c.k)
		var ds []float64
		for i := 0; i < 7; i++ {
			t := time.Now()
			c.run(n, c.k)
			ds = append(ds, float64(time.Since(t).Nanoseconds())/n)
		}
		sort.Float64s(ds)
		fmt.Printf("%-40s %.3f ns (min %.3f max %.3f)\n", c.name, ds[3], ds[0], ds[6])
	}
}
