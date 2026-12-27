// csv by Go's encoding/csv, which makes a text of every field: more work than the library's, and what a Go programmer would call (oro/csv.oro).
package main

import (
	"bytes"
	"encoding/csv"
	"strings"

	"library/hand/bench"
)

func again(f []byte) ([]byte, int) {
	t, err := csv.NewReader(bytes.NewReader(f)).ReadAll()
	if err != nil {
		panic(err)
	}
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	w.UseCRLF = true
	if err := w.WriteAll(t); err != nil {
		panic(err)
	}
	return b.Bytes(), len(t)
}

func main() {
	n := bench.Size()
	const row = "000000,word,\"a \"\"b\"\", c\",7,2026-12-27\r\n"
	w := len(row)
	f := []byte(strings.Repeat(row, n))
	s := 1
	for i := 0; i < n; i++ {
		s = bench.Next(s)
		for k, x := 0, s; k < 6; k, x = k+1, x/10 {
			f[i*w+k] = byte('0' + x%10)
		}
	}
	bench.Times(func(r int) int {
		at := r % n * w
		f[at] = '0' + (f[at]+3)%10
		b, rows := again(f)
		return (len(b) + 100*rows + int(b[len(b)/2])) & bench.Mod31
	})
}
