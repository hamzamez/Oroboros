// sort by hand: the library's merge sort, from the bottom up, of two of one rank the first first (oro/sorting.oro).
package main

import "library/hand/bench"

const low = 1<<20 - 1

func sorted(t []uint32) []uint32 {
	n := len(t)
	a, b := append(make([]uint32, 0, n), t...), make([]uint32, n)
	for w := 1; w < n; w *= 2 {
		for lo := 0; lo < n; lo += 2 * w {
			mid := min(lo+w, n)
			hi := min(mid+w, n)
			i, j := lo, mid
			for k := lo; k < hi; k++ {
				if i < mid && (j == hi || a[j]&low >= a[i]&low) {
					b[k] = a[i]
					i++
				} else {
					b[k] = a[j]
					j++
				}
			}
		}
		a, b = b, a
	}
	return a
}

func main() {
	n := bench.Size()
	t := bench.Numbers(n)
	bench.Times(func(r int) int {
		t[r%n] = uint32(bench.Next(int(t[r%n])))
		a := sorted(t)
		return (int(a[0]) + 3*int(a[n-1]) + 5*int(a[n/2])) & bench.Mod31
	})
}
