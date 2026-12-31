// split by hand: the separators counted, the pieces parts of the text, and put together in bytes of the size they need (oro/split.oro). `fits` is the library's law:
// no piece holds the separator, nor makes one with the separator after it.
package main

import "library/hand/bench"

// where p first stands in s from i on, and len(s) where it does not
func next(s, p string, i int) int {
	for ; i <= len(s)-len(p); i++ {
		if s[i:i+len(p)] == p {
			return i
		}
	}
	return len(s)
}

func cut(s, p string) []string {
	n := 1
	for i := next(s, p, 0); i < len(s); i = next(s, p, i+len(p)) {
		n++
	}
	t := make([]string, 0, n)
	a := 0
	for i := next(s, p, 0); i < len(s); i = next(s, p, a) {
		t = append(t, s[a:i])
		a = i + len(p)
	}
	return append(t, s[a:])
}

func fits(t []string, p string) bool {
	for i, x := range t {
		if i == len(t)-1 {
			return next(x, p, 0) == len(x)
		}
		if next(x+p, p, 0) != len(x) {
			return false
		}
	}
	return false
}

func join(t []string, p string) string {
	n := 0
	for _, x := range t {
		n += len(x) + len(p)
	}
	b := make([]byte, 0, n)
	for i, x := range t {
		if i > 0 {
			b = append(b, p...)
		}
		b = append(b, x...)
	}
	return string(b)
}

func main() { bench.Fields(cut, fits, join) }
