//go:build ignore

// The digits of π by hand, beside examples/big/pidigits.oro (gauntlet/results/pidigits2-2026-12-16.md): Gibbons' spigot, six objects written into.
// go run gauntlet/pidigits/hand.go > out.txt prints 6,000 digits, fifty a line, as the program does with digits(6000).
package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
)

func main() {
	count := 6000
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	q, r, t := big.NewInt(1), big.NewInt(0), big.NewInt(1)
	d, e, u := new(big.Int), new(big.Int), new(big.Int)
	k, n := int64(1), 0
	line := make([]byte, 0, 64)
	for n < count && k < 1000000 {
		// d = (3q + r) / t; e = d * t
		u.Mul(q, big.NewInt(3))
		u.Add(u, r)
		d.Quo(u, t)
		e.Mul(d, t)
		// 4q + r - t < e
		u.Lsh(q, 2)
		u.Add(u, r)
		u.Sub(u, t)
		if u.Cmp(e) < 0 {
			line = append(line, d.String()...)
			n++
			if n%50 == 0 || n == count {
				w.Write(line)
				w.WriteByte('\n')
				line = line[:0]
			}
			q.Mul(q, big.NewInt(10))
			r.Sub(r, e)
			r.Mul(r, big.NewInt(10))
		} else {
			l := big.NewInt(2*k + 1)
			u.Lsh(q, 1)
			u.Add(u, r)
			r.Mul(u, l)
			q.Mul(q, big.NewInt(k))
			t.Mul(t, l)
			k++
		}
	}
	_ = fmt.Sprint
}
