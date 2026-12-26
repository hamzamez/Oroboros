//go:build ignore

// The two parts of examples/report/sales.oro by hand, the same algorithms: one slice a field, one pass with eight groups and an
// insertion into ten, and Hoare's selection with three parts. bench.oro beside it times the library's, and both print one sum:
//
//	go build -o hand.exe hand.go
//	oro build -o=bench.exe bench.oro
package main

import (
	"fmt"
	"time"
)

const N = 1000000

type moments struct{ n, sum, squares int }

func pass(region []uint8, amount []uint32) ([8]moments, []uint32, moments) {
	var g [8]moments
	var n, sum, squares [8]int
	b := make([]uint32, 0, 10)
	for i := range amount {
		a := int(amount[i])
		r := region[i] & 7
		n[r]++
		sum[r] += a
		squares[r] += a * a
		if len(b) < 10 || amount[b[9]] < amount[i] {
			if len(b) < 10 {
				b = append(b, 0)
			}
			p := len(b) - 1
			for p > 0 && amount[b[p-1]] < amount[i] {
				b[p] = b[p-1]
				p--
			}
			b[p] = uint32(i)
		}
	}
	var all moments
	for r := range g {
		g[r] = moments{n[r], sum[r], squares[r]}
		m := g[r]
		all.n += m.n
		all.sum += m.sum
		all.squares += m.squares
	}
	return g, b, all
}

func part(t []uint32, k int) []uint32 {
	a := make([]uint32, len(t))
	copy(a, t)
	lo, hi := 0, len(a)
	for hi-lo > 1 {
		mid := lo + (hi-lo)/2
		a[lo], a[mid] = a[mid], a[lo]
		v := a[lo]
		i, j, g := lo, lo+1, hi
		for j < g {
			switch x := a[j]; {
			case x < v:
				a[i], a[j] = x, a[i]
				i++
				j++
			case x == v:
				j++
			default:
				g--
				a[j], a[g] = a[g], x
			}
		}
		if k < i {
			hi = i
		} else if k >= g {
			lo = g
		} else {
			break
		}
	}
	return a
}

func main() {
	region := make([]uint8, N)
	amount := make([]uint32, N)
	s := 20261226
	for i := range amount {
		a := s * 48271 % (1<<31 - 1)
		b := a * 48271 % (1<<31 - 1)
		region[i] = uint8(a / 1024 % 8)
		amount[i] = uint32(1 + b%90000)
		s = b
	}
	one, two, sum := time.Hour, time.Hour, 0
	for r := 0; r < 12; r++ {
		t0 := time.Now()
		x := 0
		for k := 0; k < 50; k++ {
			_, b, all := pass(region, amount)
			x = (x + all.n + all.sum + all.squares%(1<<31) + int(b[0])) % (1 << 31)
		}
		t1 := time.Now()
		m := part(amount, N/2)[N/2]
		t2 := time.Now()
		one, two = min(one, t1.Sub(t0)), min(two, t2.Sub(t1))
		sum = (sum + x + int(m)) % (1 << 31)
	}
	fmt.Println("pass", one.Microseconds()/50, "us")
	fmt.Println("median", two.Microseconds(), "us")
	fmt.Println(sum)
}
