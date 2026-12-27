// union by hand: links to a thing no greater, the way halved at each find (oro/union.oro).
package main

import "library/hand/bench"

type classes []uint32

func (p classes) find(x uint32) uint32 {
	for {
		y := p[x]
		z := p[y]
		if z == y {
			return y
		}
		p[x] = z
		x = z
	}
}

func (p classes) join(a, b uint32) bool {
	u, v := p.find(a), p.find(b)
	switch {
	case u < v:
		p[v] = u
	case v < u:
		p[u] = v
	default:
		return false
	}
	return true
}

func main() {
	n := bench.Size()
	a, b := make([]uint32, 2*n), make([]uint32, 2*n)
	s := 1
	for i := range a {
		x := bench.Next(s)
		s = bench.Next(x)
		a[i], b[i] = uint32(x%n), uint32(s%n)
	}
	bench.Times(func(r int) int {
		a[r%n] = uint32(bench.Next(int(a[r%n])+1) % n)
		net := make(classes, n)
		for i := range net {
			net[i] = uint32(i)
		}
		c := 0
		for i := range a {
			if net.join(a[i], b[i]) {
				c++
			}
		}
		for i := range net {
			c = (c*3 + int(net.find(uint32(i)))) & bench.Mod31
		}
		return c
	})
}
