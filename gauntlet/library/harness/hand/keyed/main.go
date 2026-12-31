// keyed by hand: a binary heap that knows where each thing stands, the keys beside the things (oro/keyed.oro).
package main

import "library/hand/bench"

// items are all the things, the first `size` of them in the heap; rank[i] is the key of the one at i, and place says where each stands.
type queue struct {
	items, rank, place, key []uint32
	size                    int
}

func newQueue(n int, far uint32) *queue {
	q := &queue{make([]uint32, n), make([]uint32, n), make([]uint32, n), make([]uint32, n), 0}
	for i := range q.items {
		q.items[i], q.place[i], q.rank[i], q.key[i] = uint32(i), uint32(i), far, far
	}
	return q
}

func (q *queue) trade(i, j int) {
	x, y := q.items[i], q.items[j]
	q.rank[i], q.rank[j] = q.rank[j], q.rank[i]
	q.items[i], q.items[j] = y, x
	q.place[y], q.place[x] = uint32(i), uint32(j)
}

func (q *queue) rise(i int) {
	for i > 0 {
		p := (i - 1) / 2
		if q.rank[i] >= q.rank[p] {
			break
		}
		q.trade(p, i)
		i = p
	}
}

func (q *queue) sink(i int) {
	for 2*i+1 < q.size {
		j := 2*i + 1
		if j+1 < q.size && q.rank[j+1] < q.rank[j] {
			j++
		}
		if q.rank[j] >= q.rank[i] {
			break
		}
		q.trade(i, j)
		i = j
	}
}

func (q *queue) set(x int, k uint32) {
	i := int(q.place[x])
	was := q.rank[i]
	q.key[x], q.rank[i] = k, k
	switch {
	case i >= q.size:
		q.trade(q.size, i)
		q.size++
		q.rise(q.size - 1)
	case k < was:
		q.rise(i)
	default:
		q.sink(i)
	}
}

func (q *queue) offer(x int, k uint32) {
	if k < q.key[x] {
		q.set(x, k)
	}
}

func (q *queue) pop() int {
	x := q.items[0]
	q.size--
	q.trade(0, q.size)
	q.sink(0)
	return int(x)
}

func main() {
	n := bench.Size()
	to, far := make([]uint32, 4*n), make([]uint16, 4*n)
	s := 1
	for e := range to {
		x := bench.Next(s)
		s = bench.Next(x)
		to[e], far[e] = uint32(x%n), uint16(s%1000)
	}
	bench.Times(func(r int) int {
		q := newQueue(n, 1<<31-1)
		q.set(r%n, 0)
		a := 0
		for q.size > 0 {
			p := q.pop()
			for e := 4 * p; e < 4*p+4; e++ {
				q.offer(int(to[e]), q.key[p]+uint32(far[e]))
			}
			a = (a*3 + p + int(q.key[p])) & bench.Mod31
		}
		return a
	})
}
