// heap by hand: the binary heap of Williams in one table, places ordered by a key elsewhere (oro/heap.oro).
package main

import "library/hand/bench"

type heap struct {
	h   []uint32
	key []uint32
}

func (q *heap) push(x uint32) {
	q.h = append(q.h, x)
	h, key := q.h, q.key
	for i := len(h) - 1; i > 0; {
		p := (i - 1) / 2
		if key[h[i]] >= key[h[p]] {
			break
		}
		h[i], h[p] = h[p], h[i]
		i = p
	}
}

func (q *heap) pop() uint32 {
	n := len(q.h) - 1
	h, key := q.h[:n], q.key
	x := q.h[0]
	if n > 0 {
		h[0] = q.h[n]
	}
	q.h = h
	for i := 0; 2*i+1 < n; {
		j := 2*i + 1
		if j+1 < n && key[h[j+1]] < key[h[j]] {
			j++
		}
		if key[h[j]] >= key[h[i]] {
			break
		}
		h[i], h[j] = h[j], h[i]
		i = j
	}
	return x
}

func main() {
	n := bench.Size()
	key := bench.Numbers(n)
	bench.Times(func(r int) int {
		key[r%n] = uint32(bench.Next(int(key[r%n])))
		q := heap{make([]uint32, 0, n), key}
		for i := 0; i < n; i++ {
			q.push(uint32(i))
		}
		a := 0
		for i := 0; i < n; i++ {
			a = (a*3 + int(q.pop())) & bench.Mod31
		}
		return a
	})
}
