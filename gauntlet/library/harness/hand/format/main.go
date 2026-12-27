// format by hand, each step from a text to a text, as the library's are, and each written into bytes: a number's digits, commas between each
// three, blanks before them (oro/format.oro).
package main

import "library/hand/bench"

func decimal(n int) string {
	var b [20]byte
	i := len(b)
	for {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
		if n == 0 {
			return string(b[i:])
		}
	}
}

func digit(c byte) bool { return '0' <= c && c <= '9' }

// grouped is a numeral with a comma between each three of its digits before the point; what is no numeral is itself.
func grouped(s string) string {
	a := 0
	if len(s) > 0 && s[0] == '-' {
		a = 1
	}
	e := a
	for e < len(s) && digit(s[e]) {
		e++
	}
	if e == a || e < len(s) && s[e] != '.' {
		return s
	}
	for i := e + 1; i < len(s); i++ {
		if !digit(s[i]) {
			return s
		}
	}
	b := make([]byte, 0, len(s)+(e-a)/3)
	for i := 0; i < len(s); i++ {
		if i > a && i < e && (e-i)%3 == 0 {
			b = append(b, ',')
		}
		b = append(b, s[i])
	}
	return string(b)
}

func right(s string, w int) string {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < 128 || s[i] >= 192 {
			n++
		}
	}
	if n >= w {
		return s
	}
	b := make([]byte, 0, w-n+len(s))
	for ; n < w; n++ {
		b = append(b, ' ')
	}
	return string(append(b, s...))
}

func base16(n int) string {
	var b [16]byte
	i := len(b)
	for {
		i--
		b[i] = "0123456789abcdef"[n%16]
		n /= 16
		if n == 0 {
			return string(b[i:])
		}
	}
}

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
