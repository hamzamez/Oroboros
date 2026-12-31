// letters by hand: each kind a comparison or two (oro/letters.oro).
package main

import "library/hand/bench"

func small(c byte) bool   { return 'a' <= c && c <= 'z' }
func capital(c byte) bool { return 'A' <= c && c <= 'Z' }
func letter(c byte) bool  { return small(c) || capital(c) }
func blank(c byte) bool   { return c == ' ' || 9 <= c && c <= 13 }

func upper(c byte) byte {
	if small(c) {
		return c - 32
	}
	return c
}

func value(c byte) int {
	switch {
	case '0' <= c && c <= '9':
		return int(c - '0')
	case small(c):
		return int(c - 'a' + 10)
	case capital(c):
		return int(c - 'A' + 10)
	}
	return 36
}

func main() {
	n := bench.Size()
	t := make([]byte, n)
	for i, x := range bench.Numbers(n) {
		t[i] = byte(x / 256 % 128)
	}
	bench.Times(func(r int) int {
		t[r%n] = (t[r%n] + 7) % 128
		letters, blanks, sum, up := 0, 0, 0, byte(0)
		for _, c := range t {
			if letter(c) {
				letters++
			}
			if blank(c) {
				blanks++
			}
			sum = (sum + value(c)) & bench.Mod31
			up ^= upper(c)
		}
		return (letters + 3*blanks + sum + int(up)) & bench.Mod31
	})
}
