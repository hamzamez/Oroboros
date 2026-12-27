// matrix by hand: rows one after another in one table, the product by i, k, j, each row a slice (oro/matrix.oro).
package main

import "library/hand/bench"

const p = 1000003

func times(a, b []uint32, n int) []uint32 {
	c := make([]uint32, n*n)
	for i := 0; i < n; i++ {
		ci := c[i*n : i*n+n]
		for k, x := range a[i*n : i*n+n] {
			bk := b[k*n : k*n+n]
			for j := range ci {
				ci[j] = uint32((uint64(ci[j]) + uint64(x)*uint64(bk[j])) % p)
			}
		}
	}
	return c
}

func main() {
	n := bench.Size()
	t := bench.Numbers(n * n)
	for i := range t {
		t[i] %= p
	}
	bench.Times(func(r int) int {
		t[r%n] = uint32(bench.Next(int(t[r%n])+1) % p)
		a, b := make([]uint32, n*n), make([]uint32, n*n)
		copy(a, t)
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				b[i*n+j] = t[j*n+i]
			}
		}
		x := 0
		for _, y := range times(a, b, n) {
			x = (x*3 + int(y)) & bench.Mod31
		}
		return x
	})
}
