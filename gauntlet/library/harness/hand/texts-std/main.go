// texts by Go's strings, whose TrimSpace and ToLower are of every alphabet; the lines here are ASCII, where the answers are one (oro/texts.oro).
package main

import (
	"strings"

	"library/hand/bench"
)

func trimmed(s string) string { return strings.TrimSpace(s) }
func small(s string) string   { return strings.ToLower(s) }
func begins(s, p string) bool { return strings.HasPrefix(s, p) }
func ends(s, p string) bool   { return strings.HasSuffix(s, p) }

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
