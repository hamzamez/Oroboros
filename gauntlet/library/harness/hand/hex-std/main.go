// hex by Go's encoding/hex (oro/hex.oro).
package main

import (
	"encoding/hex"

	"library/hand/bench"
)

func encode(x []byte) []byte {
	y := make([]byte, hex.EncodedLen(len(x)))
	hex.Encode(y, x)
	return y
}

func decode(y []byte) ([]byte, bool) {
	x := make([]byte, hex.DecodedLen(len(y)))
	_, err := hex.Decode(x, y)
	return x, err == nil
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
