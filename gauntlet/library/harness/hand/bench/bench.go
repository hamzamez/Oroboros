// Package bench is oro/bench.oro by hand: what every form here begins and ends with.
package bench

import (
	"fmt"
	"os"
	"strconv"
)

// Next is the next of Lehmer's numbers, from 1 to 2^31 - 2.
func Next(s int) int { return s * 48271 % 2147483647 }

// Size is the first argument.
func Size() int { return given(1) }

func given(k int) int {
	if k >= len(os.Args) {
		panic("a size and how many times are asked for")
	}
	n, err := strconv.Atoi(os.Args[k])
	if err != nil {
		panic(err)
	}
	return n
}

// planted, set at the link, makes a form answer wrongly: the harness must see it (main.go's -plant).
var planted string

// Times does work as often as the second argument says and prints its answers put together.
func Times(work func(r int) int) {
	n, a := given(2), 0
	for r := 0; r < n; r++ {
		a = (a*31 + work(r)) % 1000000007
	}
	if planted != "" {
		a++
	}
	fmt.Println(a)
}

// Numbers is a table of the first n numbers after 1.
func Numbers(n int) []uint32 {
	t := make([]uint32, n)
	s := 1
	for i := range t {
		s = Next(s)
		t[i] = uint32(s)
	}
	return t
}

const Mod31 = 1<<31 - 1
