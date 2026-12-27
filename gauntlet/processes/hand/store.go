//go:build ignore

// store by hand (../store.oro), a hundred goroutines that ask. FORM: channels, a goroutine that has the map; lock, the map behind a mutex.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

type count struct {
	key  int
	from chan<- int
}

func store(asks <-chan count) {
	m := make(map[int]int, 50000)
	for a := range asks {
		v := (m[a.key] + 1) % 1000003
		m[a.key] = v
		a.from <- v
	}
}

type counts struct {
	mu sync.Mutex
	m  map[int]int
}

func (s *counts) count(key int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := (s.m[key] + 1) % 1000003
	s.m[key] = v
	return v
}

// clients has each of a hundred ask n / 100 times, by a function that each makes for itself, and adds up what they were told
func clients(n int, asker func() func(key int) int) int {
	sums := make(chan int, 100)
	for c := range 100 {
		go func() {
			ask, r, sum := asker(), c+1, 0
			for range n / 100 {
				r = r * 48271 % (1<<31 - 1)
				sum = (sum + ask(r%50000*40009)) % 1000003
			}
			sums <- sum
		}()
	}
	sum := 0
	for range 100 {
		sum = (sum + <-sums) % 1000003
	}
	return sum
}

func channels(n int) int {
	asks := make(chan count)
	go store(asks)
	defer close(asks)
	return clients(n, func() func(int) int {
		me := make(chan int, 1)
		return func(key int) int { asks <- count{key, me}; return <-me }
	})
}

func lock(n int) int {
	s := &counts{m: make(map[int]int, 50000)}
	return clients(n, func() func(int) int { return s.count })
}

func main() {
	n, _ := strconv.Atoi(os.Args[2])
	fmt.Println(map[string]func(int) int{"channels": channels, "lock": lock}[os.Args[1]](n))
}
