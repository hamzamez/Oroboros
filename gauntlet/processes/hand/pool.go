//go:build ignore

// pool by hand (../pool.oro), eight workers. FORM: channels, jobs on one and what came of them on another; counter, each takes the next number off an
// atomic counter and adds up its own, and the eight sums are added at the end.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
)

func work(k int) int {
	x := k + 1
	for range 50 {
		x = x * 48271 % (1<<31 - 1)
	}
	return x
}

func channels(n int) int {
	jobs, done := make(chan int), make(chan int, 8)
	for range 8 {
		go func() {
			for k := range jobs {
				done <- work(k)
			}
		}()
	}
	go func() {
		for k := range n {
			jobs <- k
		}
		close(jobs)
	}()
	sum := 0
	for range n {
		sum = (sum + <-done) % 1000003
	}
	return sum
}

func counter(n int) int {
	var next, sum atomic.Int64
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			s := 0
			for k := int(next.Add(1)) - 1; k < n; k = int(next.Add(1)) - 1 {
				s = (s + work(k)) % 1000003
			}
			sum.Add(int64(s))
		})
	}
	wg.Wait()
	return int(sum.Load()) % 1000003
}

func main() {
	n, _ := strconv.Atoi(os.Args[2])
	fmt.Println(map[string]func(int) int{"channels": channels, "counter": counter}[os.Args[1]](n))
}
