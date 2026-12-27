// fenwick by hand: Fenwick's tree of sums modulo 2^32 (oro/fenwick.oro).
package main

import "library/hand/bench"

type tree []uint32

func (t tree) add(i int, x uint32) {
	for j := i + 1; j <= len(t); j += j & -j {
		t[j-1] += x
	}
}

func (t tree) upto(k int) uint32 {
	var a uint32
	for j := k; j > 0; j &= j - 1 {
		a += t[j-1]
	}
	return a
}

func main() {
	n := bench.Size()
	place := bench.Numbers(n)
	for i := range place {
		place[i] %= uint32(n)
	}
	bench.Times(func(r int) int {
		place[r%n] = uint32(bench.Next(int(place[r%n])+1) % n)
		seen := make(tree, n)
		a := 0
		for i, p := range place {
			k := seen.upto(int(p) + 1)
			seen.add(int(p), 1)
			a = (a + int(uint32(i)-k)) & bench.Mod31
		}
		return a
	})
}
