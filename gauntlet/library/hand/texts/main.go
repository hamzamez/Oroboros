// texts by hand: the blanks of a text left out by where it begins and ends, and its capitals made small in bytes of its own (oro/texts.oro).
package main

import "library/hand/bench"

func blank(c byte) bool { return c == ' ' || 9 <= c && c <= 13 }

func trimmed(s string) string {
	a, h := 0, len(s)
	for a < h && blank(s[a]) {
		a++
	}
	for h > a && blank(s[h-1]) {
		h--
	}
	return s[a:h]
}

func small(s string) string {
	b := make([]byte, len(s))
	for i := range b {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}

func begins(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }
func ends(s, p string) bool   { return len(s) >= len(p) && s[len(s)-len(p):] == p }

func main() {
	n := bench.Size()
	line := make([]string, n)
	s := 1
	for i := range line {
		s = bench.Next(s)
		a, h := s/8%6, 40-s/64%6
		var b [40]byte
		for k := range b {
			switch {
			case k < a || k >= h:
				b[k] = ' '
			case s>>(k%24)%2 == 0:
				b[k] = byte('A' + (s+k)%26)
			default:
				b[k] = byte('a' + (s+k)%26)
			}
		}
		line[i] = string(b[:])
	}
	bench.Times(func(r int) int {
		x := r % 1000
		for _, l := range line {
			t := small(trimmed(l))
			x = x*3 + len(t)
			if len(t) > 7 {
				x += int(t[7])
			}
			if begins(t, "ab") {
				x++
			}
			if ends(t, "yz") {
				x += 2
			}
			x &= bench.Mod31
		}
		return x
	})
}
