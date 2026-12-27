// sort by Go's slices.SortStableFunc, insertion and merges in place: another algorithm with the same answer (oro/sorting.oro).
package main

import (
	"slices"

	"library/hand/bench"
)

const low = 1<<20 - 1

func main() {
	n := bench.Size()
	t := bench.Numbers(n)
	bench.Times(func(r int) int {
		t[r%n] = uint32(bench.Next(int(t[r%n])))
		a := slices.Clone(t)
		slices.SortStableFunc(a, func(x, y uint32) int { return int(x&low) - int(y&low) })
		return (int(a[0]) + 3*int(a[n-1]) + 5*int(a[n/2])) & bench.Mod31
	})
}
