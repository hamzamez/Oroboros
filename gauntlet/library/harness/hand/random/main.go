// random by hand: xoshiro128** and the shuffle of Fisher and Yates, a draw below k by shares of 2^32, as the library draws it (oro/random.oro).
package main

import (
	"math/bits"

	"library/hand/bench"
)

type state struct{ a, b, c, d uint32 }

func (s *state) next() uint32 {
	x := bits.RotateLeft32(s.b*5, 7) * 9
	t := s.b << 9
	s.c ^= s.a
	s.d ^= s.b
	s.b ^= s.c
	s.a ^= s.d
	s.c ^= t
	s.d = bits.RotateLeft32(s.d, 11)
	return x
}

func stirred(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x85ebca6b
	x ^= x >> 13
	x *= 0xc2b2ae35
	return x ^ x>>16
}

func seed(n uint64) state {
	low, high := uint32(n), uint32(n>>32)
	return state{stirred(low), stirred(high ^ 0x9e3779b9), stirred(low ^ 0x3c6ef372), 0xdaa66d2b}
}

func (s *state) below(n uint32) uint32 {
	q := 1 << 32 / uint64(n)
	for {
		if y := uint64(s.next()) / q; y < uint64(n) {
			return uint32(y)
		}
	}
}

func main() {
	n := bench.Size()
	bench.Times(func(r int) int {
		s := seed(uint64(r))
		p := make([]uint32, n)
		for i := range p {
			p[i] = uint32(i)
		}
		for i := n - 1; i > 0; i-- {
			j := s.below(uint32(i + 1))
			p[j], p[i] = p[i], p[j]
		}
		return (int(p[0]) + 3*int(p[n-1]) + 5*int(p[n/2]) + int(s.next())) & bench.Mod31
	})
}
