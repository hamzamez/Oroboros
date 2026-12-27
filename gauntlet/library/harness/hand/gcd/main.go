// int by hand: Euclid's divisor and Heron's root, from a power of two above it (oro/gcd.oro).
package main

import "library/hand/bench"

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}

func root(n int) int {
	r := n
	for m := n; m >= 4; m /= 4 {
		r /= 2
	}
	for uint64(r)*uint64(r) > uint64(n) { // r is below 2^32, twice the root of a number below 2^62
		r = (r + n/r) / 2
	}
	return r
}

func main() {
	n := bench.Size()
	bench.Times(func(r int) int {
		s, a := 1+r%1000, 0
		for i := 0; i < n; i++ {
			x := bench.Next(s)
			s = bench.Next(x)
			a = (a*3 + gcd(x, s) + root(x*s)) & bench.Mod31
		}
		return a
	})
}
