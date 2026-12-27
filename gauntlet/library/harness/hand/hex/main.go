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

// decode asks of every letter whether it is one and then reads them, as the library does; encoding/hex does both at once.
func decode(y []byte) ([]byte, bool) {
	if len(y)%2 != 0 {
		return nil, false
	}
	for _, c := range y {
		if digits[c] > 15 {
			return nil, false
		}
	}
	x := make([]byte, len(y)/2)
	for i := range x {
		x[i] = digits[y[2*i]]<<4 | digits[y[2*i+1]]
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
