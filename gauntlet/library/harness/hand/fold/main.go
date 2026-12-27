// fold by hand: one loop with four answers, one of them for each of eight groups (oro/fold.oro).
package main

import "library/hand/bench"

func main() {
	n := bench.Size()
	t := bench.Numbers(n)
	bench.Times(func(r int) int {
		t[r%n] = uint32(bench.Next(int(t[r%n])))
		var large, sum int
		var most uint32
		var by [8]int
		for _, x := range t {
			if x > 1000000000 {
				large++
			}
			sum += int(x % 1000)
			most = max(most, x)
			by[x/1024%8]++
		}
		return (large + sum + int(most) + 7*by[3] + 11*by[6]) & bench.Mod31
	})
}
