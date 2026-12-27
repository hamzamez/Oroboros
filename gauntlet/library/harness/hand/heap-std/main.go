// heap by Go's container/heap: the same algorithm behind an interface (oro/heap.oro).
package main

import (
	"container/heap"

	"library/hand/bench"
)

type places struct {
	h   []uint32
	key []uint32
}

func (q *places) Len() int           { return len(q.h) }
func (q *places) Less(i, j int) bool { return q.key[q.h[i]] < q.key[q.h[j]] }
func (q *places) Swap(i, j int)      { q.h[i], q.h[j] = q.h[j], q.h[i] }
func (q *places) Push(x any)         { q.h = append(q.h, x.(uint32)) }
func (q *places) Pop() any {
	x := q.h[len(q.h)-1]
	q.h = q.h[:len(q.h)-1]
	return x
}

func main() {
	n := bench.Size()
	key := bench.Numbers(n)
	bench.Times(func(r int) int {
		key[r%n] = uint32(bench.Next(int(key[r%n])))
		q := &places{make([]uint32, 0, n), key}
		for i := 0; i < n; i++ {
			heap.Push(q, uint32(i))
		}
		a := 0
		for i := 0; i < n; i++ {
			a = (a*3 + int(heap.Pop(q).(uint32))) & bench.Mod31
		}
		return a
	})
}
