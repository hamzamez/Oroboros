// a sequence by Go's append, which grows by its own rule (oro/sequence.oro).
package main

import "library/hand/bench"

func main() {
	n := bench.Size()
	bench.Times(func(r int) int {
		var l []uint32
		s := 1 + r%1000
		for i := 0; i < n; i++ {
			s = bench.Next(s)
			l = append(l, uint32(s))
		}
		a := 0
		for _, x := range l {
			a = (a*3 + int(x)) & bench.Mod31
		}
		return a
	})
}
