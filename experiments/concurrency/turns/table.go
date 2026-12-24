//go:build ignore

// A TABLE OF A PURE FUNCTION ON SEVERAL PROCESSORS, by hand (docs/parallel-research.md §2): collatz.oro's, a million bytes.
//
//	go run table.go same          the table, and which place is said where some fail, the same however it is shared out
//	go run table.go time N P K    ns a place for a table of N on P processors, begun on one and shared out once it has been K wakings of a thread at it; K = 0 shares at once. P = 1 is the plain loop
//
// TIMES ARE FOR A QUIET MACHINE, and none has been taken (all.sh).
package main

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	line   = 64 // places taken at a time, a line of the cache being so many bytes: two processors never write one line
	waking = 16000
)

func steps(k int) byte {
	n, s := k+1, 0
	for n != 1 && s < 200 && n <= 1<<40 {
		if n&1 == 0 {
			n >>= 1
		} else {
			n = 3*n + 1
		}
		s++
	}
	return byte(s)
}

// fill is t[k] = f(k), and the least k at which f says it has none, or −1. claim is any order the places are taken in: each processor takes the next `many` lines nobody has.
//
// THE LEAST IS THE LEAST: a processor stops at the first place of its lines that fails, no lines after a failure are begun, and those begun before are ended, so every place below the least was found out.
func fill(t []byte, f func(int) (byte, bool), p, k int, late bool) int {
	n, at := len(t), 0
	one := func(from, to int) int {
		for i := from; i < to; i++ {
			x, ok := f(i)
			if !ok {
				return i
			}
			t[i] = x
		}
		return -1
	}
	if p == 1 {
		return one(0, n)
	}
	per := 1.0 // ns a place, guessed at until it is known
	if k > 0 {
		for began := time.Now(); at < n; {
			to := min(n, at+line)
			if bad := one(at, to); bad >= 0 {
				return bad
			}
			at = to
			gone := float64(time.Since(began).Nanoseconds())
			per = gone / float64(at)
			if gone > float64(k*waking) && per*float64(n-at) > float64(k*waking) {
				break // as much is left as was done: worth the others
			}
		}
		if at >= n {
			return -1
		}
	}
	many := line * max(1, int(2000/per/line)) // some thousandths of a thousandth of a second's work at a time
	var next, least atomic.Int64
	next.Store(int64(at))
	least.Store(math.MaxInt64)
	var wg sync.WaitGroup
	mine := func() {
		for {
			from := int(next.Add(int64(many))) - many
			if from >= n || int64(from) > least.Load() {
				return
			}
			if bad := one(from, min(n, from+many)); bad >= 0 {
				if late { // planted: who failed first in time is believed
					least.CompareAndSwap(math.MaxInt64, int64(bad))
					return
				}
				for l := least.Load(); int64(bad) < l && !least.CompareAndSwap(l, int64(bad)); l = least.Load() {
				}
			}
		}
	}
	for range p - 1 {
		wg.Add(1)
		go func() { defer wg.Done(); mine() }()
	}
	mine()
	wg.Wait()
	if l := least.Load(); l != math.MaxInt64 {
		return int(l)
	}
	return -1
}

func main() {
	num := func(i int) int { n, _ := strconv.Atoi(os.Args[i]); return n }
	all := func(k int) (byte, bool) { return steps(k), true }
	if os.Args[1] == "same" {
		bad, wrong := 0, 0
		want := make([]byte, 1000000)
		fill(want, all, 1, 0, false)
		for _, p := range []int{2, 3, 4, 8, 16} {
			for _, k := range []int{0, 1} {
				got := make([]byte, len(want))
				if fill(got, all, p, k, false) != -1 || !slices.Equal(got, want) {
					bad++
				}
			}
		}
		for seed := range 300 {
			n := 20000 + seed*37
			some := func(k int) (byte, bool) { // a few of them fail, and of the runs of places taken at once every other is quick
				x := uint64(k+1)*0x9E3779B97F4A7C15 ^ uint64(seed)<<20
				x ^= x >> 31
				if x%1501 == 0 {
					return 0, false
				}
				if k/1984%2 == 0 {
					steps(k)
				}
				return 1, true
			}
			t := make([]byte, n)
			want := fill(t, some, 1, 0, false)
			for _, p := range []int{2, 4, 16} {
				if fill(t, some, p, 0, false) != want {
					bad++
				}
				if fill(t, some, p, 0, true) != want {
					wrong++
				}
			}
		}
		fmt.Printf("10 tables of a million and 900 that fail: %d differ from the plain loop; with the first failure believed, %d\n", bad, wrong)
		return
	}
	n, p, k := num(2), num(3), num(4)
	t := make([]byte, n)
	times := max(1, 20000000/n)
	var ds []float64
	for range 7 {
		runtime.GC()
		b := time.Now()
		for range times {
			fill(t, all, p, k, false)
		}
		ds = append(ds, float64(time.Since(b).Nanoseconds())/float64(n*times))
	}
	sort.Float64s(ds)
	fmt.Printf("table of %d on %d, k %d: %.2f ns a place (min %.2f max %.2f)\n", n, p, k, ds[3], ds[0], ds[6])
}
