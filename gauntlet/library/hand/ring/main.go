// ring by hand: a queue in a table whose places come round again (oro/ring.oro).
package main

import "library/hand/bench"

type ring struct {
	items   []uint32
	head, n int
}

func (q *ring) put(x uint32) {
	k := q.head + q.n
	if k >= len(q.items) {
		k -= len(q.items)
	}
	q.items[k] = x
	q.n++
}

func (q *ring) take() uint32 {
	x := q.items[q.head]
	q.head++
	if q.head == len(q.items) {
		q.head = 0
	}
	q.n--
	return x
}

func main() {
	n := bench.Size()
	bench.Times(func(r int) int {
		q := ring{items: make([]uint32, n)}
		s := 1 + r%1000
		for i := 0; i < n; i++ {
			s = bench.Next(s)
			q.put(uint32(s))
		}
		a := 0
		for i := 0; i < 16*n; i++ {
			x := int(q.take())
			q.put(uint32((x*5 + i) & bench.Mod31))
			a = (a + x) & bench.Mod31
		}
		return a
	})
}
