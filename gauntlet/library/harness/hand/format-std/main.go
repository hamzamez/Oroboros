// format by Go's strconv and fmt; Go has no digits in threes, so those are by hand on strconv's (oro/format.oro).
package main

import (
	"fmt"
	"strconv"
	"strings"

	"library/hand/bench"
)

func decimal(n int) string { return strconv.Itoa(n) }

func grouped(d string) string {
	var b strings.Builder
	b.Grow(len(d) + len(d)/3)
	for i := range d {
		if i > 0 && (len(d)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(d[i])
	}
	return b.String()
}

func right(s string, w int) string { return fmt.Sprintf("%*s", w, s) }

func base16(n int) string { return strconv.FormatInt(int64(n), 16) }

func main() {
	n := bench.Size()
	bench.Times(func(r int) int {
		s, a := 1+r%1000, 0
		for i := 0; i < n; i++ {
			s = bench.Next(s)
			g := right(grouped(decimal(s)), 14)
			h := base16(s)
			a = (a*3 + len(g) + int(g[len(g)-5]) + len(h) + int(h[0])) & bench.Mod31
		}
		return a
	})
}
