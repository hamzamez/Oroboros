//go:build ignore

// ping by hand (../ping.oro). FORM: channels, a goroutine that answers; lock, the counter behind a mutex, called.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

const p = 1<<31 - 1

type ask struct {
	x    int
	from chan<- int
}

func server(asks <-chan ask) {
	c := 0
	for a := range asks {
		a.from <- (a.x*48271 + c) % p
		c = (c + 1) % 1000
	}
}

func channels(n int) int {
	asks, me := make(chan ask), make(chan int, 1)
	go server(asks)
	defer close(asks)
	x := 1
	for range n {
		asks <- ask{x, me}
		x = <-me
	}
	return x
}

type counter struct {
	mu sync.Mutex
	c  int
}

func (s *counter) ask(x int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	y := (x*48271 + s.c) % p
	s.c = (s.c + 1) % 1000
	return y
}

func lock(n int) int {
	s := new(counter)
	x := 1
	for range n {
		x = s.ask(x)
	}
	return x
}

func main() {
	n, _ := strconv.Atoi(os.Args[2])
	fmt.Println(map[string]func(int) int{"channels": channels, "lock": lock}[os.Args[1]](n))
}
