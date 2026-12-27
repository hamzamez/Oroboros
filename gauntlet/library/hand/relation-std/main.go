// relation with Go's slices.Sort and slices.Compact for the rows' order, which is another sort than the library's; the rest is
// hand/relation (oro/relation.oro).
package main

import (
	"slices"

	"library/hand/bench"
)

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

// of is the rows of t in order, each once.
func of(t []uint64) []uint64 {
	a := slices.Clone(t)
	slices.Sort(a)
	return slices.Compact(a)
}
