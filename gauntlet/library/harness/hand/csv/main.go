// csv by hand, as the library does it: the fields' bytes one after another, where each ends, and up to which field each row goes; written with
// quotes only where they are needed (oro/csv.oro).
package main

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"library/hand/bench"
)

type table struct {
	bytes []byte
	ends  []int
	rows  []int
}

func decode(b []byte, sep byte) (t table, ok bool) {
	n := len(b)
	lines := bytes.Count(b, []byte{'\n'})
	out := make([]byte, n)
	ends := make([]int, 0, bytes.Count(b, []byte{sep})+lines+1)
	rows := make([]int, 0, lines+1)
	p, more := 0, false
	for i := 0; i < n || more; {
		quoted := i < n && b[i] == '"'
		if quoted {
			for i++; ; i++ {
				if i == n {
					return t, false
				}
				if b[i] == '"' {
					i++
					if i == n || b[i] != '"' {
						break
					}
				}
				out[p] = b[i]
				p++
			}
		} else {
			for i < n && b[i] != sep && b[i] != '\n' && b[i] != '\r' && b[i] != '"' {
				out[p] = b[i]
				i++
				p++
			}
		}
		ends = append(ends, p)
		switch {
		case i == n:
			rows = append(rows, len(ends))
			more = false
		case b[i] == sep:
			i++
			more = true
		case b[i] == '\n':
			rows = append(rows, len(ends))
			i++
			more = false
		case b[i] == '\r' && i+1 < n && b[i+1] == '\n':
			rows = append(rows, len(ends))
			i += 2
			more = false
		default:
			return t, false
		}
	}
	return table{out[:p], ends, rows}, utf8.Valid(b)
}

func encode(t table, sep byte) []byte {
	b := t.bytes
	out := make([]byte, 0, len(b)+bytes.Count(b, []byte{'"'})+3*len(t.ends)+len(t.rows))
	k, a := 0, 0
	for _, end := range t.rows {
		first := k
		for ; k < end; k++ {
			h := t.ends[k]
			f := b[a:h]
			a = h
			from := len(out)
			asks := end-first == 1 && len(f) == 0
			for _, c := range f {
				if c == sep || c == '\n' || c == '\r' || c == '"' {
					asks = true
					break
				}
				out = append(out, c)
			}
			if asks {
				out = append(out[:from], '"')
				for _, c := range f {
					if c == '"' {
						out = append(out, '"')
					}
					out = append(out, c)
				}
				out = append(out, '"')
			}
			if k+1 < end {
				out = append(out, sep)
			}
		}
		out = append(out, '\r', '\n')
	}
	return out
}

func again(f []byte) ([]byte, int) {
	t, ok := decode(f, ',')
	if !ok {
		panic("no table")
	}
	return encode(t, ','), len(t.rows)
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
