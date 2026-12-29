// a sequence by hand: a table exchanged for one of twice the length and sixteen more when it is full (oro/sequence.oro).
package main

import "library/hand/bench"

type list struct {
	t []uint32
	n int
}

func (l *list) push(x uint32) {
	if l.n == len(l.t) {
		t := make([]uint32, 2*l.n+16)
		copy(t, l.t)
		l.t = t
	}
	l.t[l.n] = x
	l.n++
}

func main() {
	n := bench.Size()
	bench.Times(func(r int) int {
		l := list{t: make([]uint32, 16)}
		s := 1 + r%1000
		for i := 0; i < n; i++ {
			s = bench.Next(s)
			l.push(uint32(s))
		}
		a := 0
		for _, x := range l.t[:l.n] {
			a = (a*3 + int(x)) & bench.Mod31
		}
		return a
	})
}
