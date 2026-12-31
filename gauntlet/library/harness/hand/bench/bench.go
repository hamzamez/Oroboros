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

// Fields is oro/split.oro's work, by who cuts and joins.
func Fields(cut func(s, p string) []string, fits func(t []string, p string) bool, join func(t []string, p string) string) {
	n := Size()
	all := make([]byte, 10*n)
	for i, s := range Numbers(n) {
		for k := range 8 {
			all[10*i+k] = byte('a' + s>>k%26)
		}
		all[10*i+8], all[10*i+9] = ',', ' '
		if s/1024%2 == 1 {
			all[10*i+8] = ';'
		}
	}
	t := string(all)
	Times(func(r int) int {
		p := ", "
		if r%2 == 1 {
			p = "; "
		}
		f := cut(t, p)
		x := f[r%len(f)]
		if !fits(f, p) {
			return -1
		}
		return (len(f)*1000 + len(join(f, p)) + len(x)) & Mod31
	})
}

// Units is oro/utf16.oro's work, by who makes a text units and units a text.
func Units(encode func(string) []uint16, decode func([]uint16) (string, bool)) {
	var c []rune
	for _, x := range Numbers(Size()) {
		y := x / 1024 % 128
		c = append(c, rune(y+[8]uint32{5: 0x100, 6: 0x3000, 7: 0x1F600}[x%8]))
	}
	s := string(c)
	Times(func(r int) int {
		u := encode(s)
		b := make([]byte, 2*len(u))
		for i, x := range u {
			b[2*i], b[2*i+1] = byte(x), byte(x>>8)
		}
		v := make([]uint16, len(b)/2)
		for i := range v {
			v[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
		}
		t, ok := decode(v)
		if !ok {
			return -1
		}
		return (len(u)*7 + int(b[r%len(b)])*1000 + len(t) + int(t[r%len(t)])) & Mod31
	})
}
