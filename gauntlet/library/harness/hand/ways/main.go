// ways by hand: Floyd's three loops, a way that is none left out (oro/ways.oro).
package main

import "library/hand/bench"

const far = 1<<31 - 1

func of(n int, tail, head, cost []uint32) []uint32 {
	d := make([]uint32, n*n)
	for p := range d {
		d[p] = far
	}
	for i := 0; i < n; i++ {
		d[i*n+i] = 0
	}
	for e, t := range tail {
		p := int(t)*n + int(head[e])
		d[p] = min(d[p], cost[e])
	}
	return d
}

func closed(e []uint32, n int) []uint32 {
	d := append([]uint32(nil), e...)
	for k := 0; k < n; k++ {
		by := d[k*n : k*n+n]
		for i := 0; i < n; i++ {
			a := d[i*n+k]
			if a == far {
				continue
			}
			row := d[i*n : i*n+n]
			for j, b := range by {
				row[j] = min(row[j], a+b) // each at most 2^31 - 1, so the sum is a word's, and past FAR no less than row[j]
			}
		}
	}
	return d
}

func main() {
	n := bench.Size()
	m := 5 * n
	below := func(s, n, up int) []uint32 {
		t := make([]uint32, m)
		for e := range t {
			s = bench.Next(s)
			t[e] = uint32(up + s%n)
		}
		return t
	}
	tail, head, cost := below(1, n, 0), below(2, n, 0), below(3, 1000, 1)
	bench.Times(func(r int) int {
		cost[r%m] = 1 + (cost[r%m]+7)%1000
		d := closed(of(n, tail, head, cost), n)
		return (int(d[r%len(d)]) + int(d[r*7919%len(d)])) & bench.Mod31
	})
}
