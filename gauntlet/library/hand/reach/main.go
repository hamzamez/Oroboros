// reach by hand: the walk of a graph, the nearest first, with the step each place was come to by (oro/reach.oro). A place is reached
// where it stands below t in a permutation, as the library does it (Briggs and Torczon).
package main

import "library/hand/bench"

func starts(tail []uint32, n int) []uint32 {
	at := make([]uint32, n+1)
	e := 0
	for v := range at {
		for e < len(tail) && int(tail[e]) < v {
			e++
		}
		at[v] = uint32(e)
	}
	return at
}

func traced(tail, head []uint32, n, s int) (count int, order, place, via, back []uint32) {
	at := starts(tail, n)
	order, place = make([]uint32, n), make([]uint32, n)
	via, back = make([]uint32, n), make([]uint32, n)
	for i := range order {
		order[i], place[i] = uint32(i), uint32(i)
	}
	order[0], order[s] = uint32(s), 0
	place[s], place[0] = 0, uint32(s)
	t := 1
	for h := 0; h < t; h++ {
		u := order[h]
		for e := at[u]; e < at[u+1]; e++ {
			v := head[e]
			j := place[v]
			if int(j) < t {
				continue
			}
			via[t], back[t] = e, uint32(h)
			x := order[t]
			order[t], order[j] = v, x
			place[x], place[v] = j, uint32(t)
			t++
		}
	}
	return t, order, place, via, back
}

func way(via, back []uint32, i uint32) []uint32 {
	var w []uint32
	for ; i != 0; i = back[i] {
		w = append(w, via[i])
	}
	for a, b := 0, len(w)-1; a < b; a, b = a+1, b-1 {
		w[a], w[b] = w[b], w[a]
	}
	return w
}

func main() {
	n := bench.Size()
	tail := make([]uint32, 3*n)
	head := bench.Numbers(3 * n)
	for e := range tail {
		tail[e] = uint32(e / 3)
		head[e] %= uint32(n)
	}
	bench.Times(func(r int) int {
		count, order, place, via, back := traced(tail, head, n, r%n)
		last := order[count-1]
		w := way(via, back, place[last])
		return (count + int(last) + 1000*len(w)) & bench.Mod31
	})
}
