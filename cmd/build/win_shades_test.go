package build

import (
	"fmt"
	"math/rand"
	"testing"
)

// hls is a colour's hue, lightness and strength, each of 240, and rgb is the way back: the arithmetic Microsoft published for them (article 29240, "Converting Colors Between RGB and HLS"), every quotient rounded.
func hls(r, g, b int) (h, l, s int) {
	hi, lo := max(r, g, b), min(r, g, b)
	sum, d := hi+lo, hi-lo
	l = (sum*240 + 255) / 510
	if d == 0 {
		return 160, l, 0
	}
	if l <= 120 {
		s = (d*240 + sum/2) / sum
	} else {
		s = (d*240 + (510-sum)/2) / (510 - sum)
	}
	from := func(c int) int { return ((hi-c)*40 + d/2) / d }
	switch hi {
	case r:
		h = from(b) - from(g)
	case g:
		h = 80 + from(r) - from(b)
	default:
		h = 160 + from(g) - from(r)
	}
	return (h + 240) % 240, l, s
}

func rgb(h, l, s int) (r, g, b int) {
	if s == 0 {
		return l * 255 / 240, l * 255 / 240, l * 255 / 240
	}
	m2 := l + s - (l*s+120)/240
	if l <= 120 {
		m2 = (l*(240+s) + 120) / 240
	}
	m1 := 2*l - m2
	at := func(h int) int {
		switch h = (h + 240) % 240; {
		case h < 40:
			h = m1 + ((m2-m1)*h+20)/40
		case h < 120:
			h = m2
		case h < 160:
			h = m1 + ((m2-m1)*(160-h)+20)/40
		default:
			h = m1
		}
		return (h*255 + 120) / 240
	}
	return at(h + 80), at(h), at(h - 80)
}

// SHADES OF A COLOUR BY SHLWAPI (examples/win/shades.oro) ARE THE PUBLISHED ARITHMETIC'S.
func TestShadesAreThePublishedArithmetics(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	args, want := []string{"zz", "12345G"}, "no colour: zz\nno colour: 12345G\n"
	for k := 0; k < 300; k++ {
		c := [3]int{r.Intn(256), r.Intn(256), r.Intn(256)}
		switch k {
		case 0:
			c = [3]int{255, 0, 0}
		case 1:
			c = [3]int{128, 128, 128}
		case 2:
			c = [3]int{0, 0, 0}
		case 3:
			c = [3]int{255, 255, 255}
		}
		args = append(args, fmt.Sprintf("%02X%02x%02X", c[0], c[1], c[2]))
		h, l, s := hls(c[0], c[1], c[2])
		want += fmt.Sprintf("%02x%02x%02x %d %d %d:", c[0], c[1], c[2], h, l, s)
		up := 240 - l
		for _, l := range []int{l * 3 / 5, l * 4 / 5, l, l + up/5, l + up*2/5} {
			r, g, b := rgb(h, l, s)
			want += fmt.Sprintf(" %02x%02x%02x", r, g, b)
		}
		want += "\n"
	}
	for _, target := range []string{"windows", "windows32"} {
		if got := guiRun(t, "shades", target)(".", args...); got != want {
			for i := range want {
				if i >= len(got) || got[i] != want[i] {
					t.Fatalf("%s: differs at %q, want %q", target, got[max(0, i-60):min(len(got), i+40)], want[max(0, i-60):min(len(want), i+40)])
				}
			}
			t.Errorf("%s: more than it should: %q", target, got[len(want):])
		}
	}
}
