//go:build ignore

// unionsize: links by number (next/union's algorithm) beside links by size with the least of each class kept, both with the way halved.
package main

import (
	"fmt"
	"math/bits"
	"time"
)

func findN(p []int32, a int32) int32 {
	x := a
	for {
		y := p[x]
		z := p[y]
		if z < y {
			p[x] = z
			x = z
		} else {
			return y
		}
	}
}
func joinN(p []int32, a, b int32) bool {
	u, v := findN(p, a), findN(p, b)
	if u < v {
		p[v] = u
		return true
	} else if v < u {
		p[u] = v
		return true
	}
	return false
}

// by size: p, s the size at an end, low the least of the class at an end
func rootS(p []int32, a int32) int32 {
	x := a
	for {
		y := p[x]
		z := p[y]
		if z == y {
			return y
		}
		p[x] = z
		x = z
	}
}
func findS(p, low []int32, a int32) int32 { return low[rootS(p, a)] }
func joinS(p, s, low []int32, a, b int32) bool {
	u, v := rootS(p, a), rootS(p, b)
	if u == v {
		return false
	}
	if s[u] < s[v] {
		u, v = v, u
	}
	p[v] = u
	s[u] += s[v]
	if low[v] < low[u] {
		low[u] = low[v]
	}
	return true
}

// by size in one table: an end holds less than 0, its size turned round; the least of a class is not known
func rootC(p []int32, a int32) int32 {
	x := a
	for {
		y := p[x]
		if y < 0 {
			return x
		}
		z := p[y]
		if z < 0 {
			return y
		}
		p[x] = z
		x = z
	}
}
func joinC(p []int32, a, b int32) bool {
	u, v := rootC(p, a), rootC(p, b)
	if u == v {
		return false
	}
	if p[u] > p[v] {
		u, v = v, u
	}
	p[u] += p[v]
	p[v] = u
	return true
}
func walkN(p []int32, a int32) int {
	n := 0
	for p[a] != a {
		a = p[a]
		n++
	}
	return n
}

type op struct{ kind, a, b int32 } // 0 join, 1 find

var sink int64

func byNumber(n int, ops []op) (ans int64) {
	p := make([]int32, n)
	for i := range p {
		p[i] = int32(i)
	}
	for _, o := range ops {
		if o.kind == 0 {
			if joinN(p, o.a, o.b) {
				ans++
			}
		} else {
			sink += int64(findN(p, o.a))
		}
	}
	return
}
func bySize(n int, ops []op) (ans int64) {
	q, s, low := make([]int32, n), make([]int32, n), make([]int32, n)
	for i := range q {
		q[i], s[i], low[i] = int32(i), 1, int32(i)
	}
	for _, o := range ops {
		if o.kind == 0 {
			if joinS(q, s, low, o.a, o.b) {
				ans++
			}
		} else {
			sink += int64(findS(q, low, o.a))
		}
	}
	return
}
func compact(n int, ops []op) (ans int64) {
	p := make([]int32, n)
	for i := range p {
		p[i] = -1
	}
	for _, o := range ops {
		if o.kind == 0 {
			if joinC(p, o.a, o.b) {
				ans++
			}
		} else {
			sink += int64(rootC(p, o.a))
		}
	}
	return
}

func run(name string, n int, ops []op, reps int) {
	forms := []func(int, []op) int64{byNumber, bySize, compact}
	best := [3]float64{1e18, 1e18, 1e18}
	var ans [3]int64
	inner := 1 + 4000000/len(ops) // a round of 20 ms at least: the clock ticks coarsely
	for r := 0; r < 9; r++ {
		for k := range forms {
			f := (k + r) % 3
			t0 := time.Now()
			for i := 0; i < inner; i++ {
				ans[f] = forms[f](n, ops)
			}
			best[f] = min(best[f], float64(time.Since(t0).Nanoseconds())/1e3/float64(inner))
		}
	}
	// steps
	p := make([]int32, n)
	q, s, low := make([]int32, n), make([]int32, n), make([]int32, n)
	for i := range p {
		p[i], q[i], s[i], low[i] = int32(i), int32(i), 1, int32(i)
	}
	cN, cS, dN, dS := 0, 0, 0, 0
	for _, o := range ops {
		x, y := walkN(p, o.a), walkN(q, o.a)
		dN, dS = max(dN, x), max(dS, y)
		cN += x
		cS += y
		if o.kind == 0 {
			x, y = walkN(p, o.b), walkN(q, o.b)
			dN, dS = max(dN, x), max(dS, y)
			cN += x
			cS += y
			joinN(p, o.a, o.b)
			joinS(q, s, low, o.a, o.b)
		} else {
			findN(p, o.a)
			findS(q, low, o.a)
		}
	}
	m := float64(len(ops))
	fmt.Printf("%-24s n=%8d ops=%8d us: number %9.1f  size+least %9.1f (%.2f)  size alone %9.1f (%.2f)  links an op %.2f / %.2f  longest %d / %d  %v\n", name, n, len(ops),
		best[0], best[1], best[1]/best[0], best[2], best[2]/best[0], float64(cN)/m, float64(cS)/m, dN, dS, ans[0] == ans[1] && ans[1] == ans[2])
}

func main() {
	next := func(s uint64) uint64 { return s * 48271 % 2147483647 }
	for _, n := range []int{1000, 100000, 1 << 20} {
		var ops []op
		s := uint64(1)
		for i := 0; i < 2*n; i++ {
			a := next(s)
			s = next(a)
			ops = append(ops, op{0, int32(a % uint64(n)), int32(s % uint64(n))})
		}
		run("random pairs", n, ops, max(3, 20000000/n/10))
	}
	{ // the pieces of a picture, 6 of 10 dots set: each with the one left and the one above
		w := 1000
		on := make([]bool, w*w)
		s := uint64(7)
		for i := range on {
			s = next(s)
			on[i] = s%10 < 6
		}
		var ops []op
		for i := range on {
			if on[i] && i%w > 0 && on[i-1] {
				ops = append(ops, op{0, int32(i), int32(i - 1)})
			}
			if on[i] && i >= w && on[i-w] {
				ops = append(ops, op{0, int32(i), int32(i - w)})
			}
		}
		for i := range on {
			ops = append(ops, op{1, int32(i), 0})
		}
		run("pieces of a picture", w*w, ops, 5)
	}
	{ // a chain, its end first, then each asked
		n := 1 << 20
		var ops []op
		for i := n - 1; i > 0; i-- {
			ops = append(ops, op{0, int32(i), int32(i - 1)})
		}
		for i := 0; i < n; i++ {
			ops = append(ops, op{1, int32(n - 1 - i), 0})
		}
		run("a chain, last first", n, ops, 5)
	}
	for _, n := range []int{1 << 12, 1 << 14} { // the worst found for links by number: a binomial tree, then a lesser thing over it and its deepest asked, again and again
		h := n / 2
		var ops []op
		p := make([]int32, n)
		for i := range p {
			p[i] = int32(i)
		}
		do := func(o op) {
			ops = append(ops, o)
			if o.kind == 0 {
				joinN(p, o.a, o.b)
			} else {
				findN(p, o.a)
			}
		}
		for w := 1; w < h; w *= 2 {
			for i := h; i < n; i += 2 * w {
				do(op{0, int32(i), int32(i + w)})
			}
		}
		depth := make([]int32, n)
		for k := h - 1; k >= 0; k-- {
			do(op{0, int32(k), int32(k + 1)})
			best := int32(k)
			for i := k; i < n; i++ {
				if int(p[i]) != i {
					depth[i] = depth[p[i]] + 1
				} else {
					depth[i] = 0
				}
				if depth[i] > depth[best] {
					best = int32(i)
				}
			}
			do(op{1, best, 0})
		}
		run(fmt.Sprintf("the worst found (log %d)", bits.Len(uint(n))-1), n, ops, 200)
	}
}
