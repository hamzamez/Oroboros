// relation by hand: rows in order in one table, made by the library's own merge sort, from the bottom up (oro/relation.oro).
package main

import "library/hand/bench"

const names = 1 << 23

// beside reads two relations side by side and keeps a row by where it is: in r alone, in s alone, in both.
func beside(r, s []uint64, inR, inS, inBoth bool) []uint64 {
	b := make([]uint64, 0, len(r)+len(s))
	i, j := 0, 0
	for i < len(r) || j < len(s) {
		switch {
		case j == len(s) || i < len(r) && r[i] < s[j]:
			if inR {
				b = append(b, r[i])
			}
			i++
		case i == len(r) || s[j] < r[i]:
			if inS {
				b = append(b, s[j])
			}
			j++
		default:
			if inBoth {
				b = append(b, r[i])
			}
			i++
			j++
		}
	}
	return b
}

// place is where the first row is that is x or after it.
func place(r []uint64, x uint64) int {
	lo, hi := 0, len(r)
	for lo < hi {
		m := lo + (hi-lo)/2
		if r[m] >= x {
			hi = m
		} else {
			lo = m + 1
		}
	}
	return lo
}

// compose is (a, c) for every (a, b) in r and (b, c) in s: counted, then written, then put in order.
func compose(r, s []uint64) []uint64 {
	from, many := make([]int, len(r)), make([]int, len(r))
	all := 0
	for i, x := range r {
		b := x % names
		lo := place(s, b*names)
		from[i], many[i] = lo, place(s, (b+1)*names)-lo
		all += many[i]
	}
	t := make([]uint64, 0, all)
	for i, x := range r {
		for _, y := range s[from[i] : from[i]+many[i]] {
			t = append(t, x/names*names+y%names)
		}
	}
	return of(t)
}

func middle(t []uint64) int {
	if len(t) == 0 {
		return 0
	}
	return int(t[len(t)/2])
}

func main() {
	n := bench.Size()
	t := make([]uint64, 2*n)
	s := 1
	for i := range t {
		x := bench.Next(s)
		s = bench.Next(x)
		t[i] = uint64(x%n*names + s%n)
	}
	bench.Times(func(k int) int {
		x := t[k%n]
		t[k%n] = x%names*names + x/names
		r, s := of(t[:n]), of(t[n:])
		u := beside(r, s, true, true, true)
		d := beside(r, s, true, false, false)
		c := compose(r, s)
		return (len(u) + 3*len(d) + middle(u) + (len(c)+middle(c))&bench.Mod31) & bench.Mod31
	})
}

// sorted is t in order: runs of 1, 2, 4 … merged from one table into another.
func sorted(t []uint64) []uint64 {
	n := len(t)
	a, b := append(make([]uint64, 0, n), t...), make([]uint64, n)
	for w := 1; w < n; w *= 2 {
		for lo := 0; lo < n; lo += 2 * w {
			mid := min(lo+w, n)
			hi := min(mid+w, n)
			i, j := lo, mid
			for k := lo; k < hi; k++ {
				if i < mid && (j == hi || a[j] >= a[i]) {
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

// of is the rows of t in order, each once.
func of(t []uint64) []uint64 {
	a := sorted(t)
	k := 0
	for i, x := range a {
		if i == 0 || x != a[k-1] {
			a[k] = x
			k++
		}
	}
	return a[:k]
}
