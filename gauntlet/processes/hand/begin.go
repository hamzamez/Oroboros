//go:build ignore

// begin by hand (../begin.oro). FORM: channels, a goroutine each that sends its answer; slots, a goroutine each that writes in a place of its own, and a WaitGroup.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

func answer(k int) int { return (k*48271 + 11) % (1<<31 - 1) }

func one(k int, to chan<- int) { to <- answer(k) }

func channels(n int) int {
	answers := make(chan int, 1000)
	sum := 0
	for i := 0; i < n; i += 1000 {
		to := min(i+1000, n)
		for k := i; k < to; k++ {
			go one(k, answers)
		}
		for k := i; k < to; k++ {
			sum = (sum + <-answers) % 1000003
		}
	}
	return sum
}

func slots(n int) int {
	var got [1000]int
	var wg sync.WaitGroup
	sum := 0
	for i := 0; i < n; i += 1000 {
		to := min(i+1000, n)
		for k := i; k < to; k++ {
			wg.Go(func() { got[k-i] = answer(k) })
		}
		wg.Wait()
		for _, y := range got[:to-i] {
			sum = (sum + y) % 1000003
		}
	}
	return sum
}

func main() {
	n, _ := strconv.Atoi(os.Args[2])
	fmt.Println(map[string]func(int) int{"channels": channels, "slots": slots}[os.Args[1]](n))
}
