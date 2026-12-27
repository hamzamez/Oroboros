//go:build ignore

// table by hand (../table.oro). FORM: channels, a slice made for each message; lock, one slice filled again each time and added up under a mutex.
package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
)

type add struct {
	t    []uint32
	from chan<- int
}

func total(t []uint32) int {
	s := 0
	for _, x := range t {
		s += int(x)
	}
	return s
}

func adder(adds <-chan add) {
	for a := range adds {
		a.from <- total(a.t) % 1000003
	}
}

func fill(t []uint32, x int) {
	for j := range t {
		t[j] = uint32(x + j)
	}
}

func channels(n int) int {
	adds, me := make(chan add), make(chan int, 1)
	go adder(adds)
	defer close(adds)
	x := 1
	for range n {
		t := make([]uint32, 1000)
		fill(t, x)
		adds <- add{t, me}
		x = <-me
	}
	return x
}

type sums struct{ mu sync.Mutex }

func (s *sums) add(t []uint32) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return total(t) % 1000003
}

func lock(n int) int {
	s, t := new(sums), make([]uint32, 1000)
	x := 1
	for range n {
		fill(t, x)
		x = s.add(t)
	}
	return x
}

func main() {
	n, _ := strconv.Atoi(os.Args[2])
	fmt.Println(map[string]func(int) int{"channels": channels, "lock": lock}[os.Args[1]](n))
}
