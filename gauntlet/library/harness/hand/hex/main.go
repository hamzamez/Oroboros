// hex by hand: a table of sixteen letters one way, a table of 256 the other (oro/hex.oro).
package main

import "library/hand/bench"

const letters = "0123456789abcdef"

func encode(x []byte) []byte {
	y := make([]byte, 2*len(x))
	for i, b := range x {
		y[2*i] = letters[b>>4]
		y[2*i+1] = letters[b&15]
	}
	return y
}

var digits = func() (t [256]byte) {
	for i := range t {
		switch {
		case i >= '0' && i <= '9':
			t[i] = byte(i - '0')
		case i >= 'a' && i <= 'f':
			t[i] = byte(i - 'a' + 10)
		case i >= 'A' && i <= 'F':
			t[i] = byte(i - 'A' + 10)
		default:
			t[i] = 16
		}
	}
	return
}()

// decode reads the letters once, two at a time, as the library and encoding/hex do.
func decode(y []byte) ([]byte, bool) {
	if len(y)%2 != 0 {
		return nil, false
	}
	x := make([]byte, len(y)/2)
	for i := range x {
		d, e := digits[y[2*i]], digits[y[2*i+1]]
		if d > 15 || e > 15 {
			return nil, false
		}
		x[i] = d<<4 | e
	}
	return x, true
}

func main() {
	n := bench.Size()
	t := make([]byte, n)
	for i, x := range bench.Numbers(n) {
		t[i] = byte(x / 256)
	}
	bench.Times(func(r int) int {
		t[r%n] += 7
		y := encode(t)
		b, ok := decode(y)
		if !ok {
			return -1
		}
		return (int(y[r%len(y)])*256 + len(b) + int(b[len(b)/2])) & bench.Mod31
	})
}
