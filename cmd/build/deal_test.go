package build

import (
	"fmt"
	"math/rand/v2"
	"os/exec"
	"strings"
	"testing"
)

type splitMix uint64

func (s *splitMix) Uint64() uint64 {
	*s += 0x9E3779B97F4A7C15
	z := uint64(*s)
	z = (z ^ z>>30) * 0xBF58476D1CE4E5B9
	z = (z ^ z>>27) * 0x94D049BB133111EB
	return z ^ z>>31
}

// examples/num/deal.oro GIVES GO'S rand.New A GENERATOR OF ITS OWN (ADR 0284): a state in the whole unsigned word, and Go's shuffle over it, is what the same generator written in Go deals.
func TestADealIsGos(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "num/deal.oro")
	for _, n := range []uint64{0, 7, 1<<63 + 5, 1<<64 - 1} {
		src := splitMix(n)
		card := make([]int, 52)
		for k := range card {
			card[k] = k
		}
		rand.New(&src).Shuffle(52, func(i, j int) { card[i], card[j] = card[j], card[i] })
		want := ""
		for p, seat := range []string{"North", "East ", "South", "West "} {
			want += seat + " "
			for u := 3; u >= 0; u-- {
				want += " " + "CDHS"[u:u+1] + ":"
				for r := 12; r >= 0; r-- {
					for _, c := range card[13*p : 13*p+13] {
						if c == 4*r+u {
							want += "23456789TJQKA"[r : r+1]
						}
					}
				}
			}
			want += "\n"
		}
		if out, err := exec.Command(exe, fmt.Sprint(n)).CombinedOutput(); err != nil || strings.ReplaceAll(string(out), "\r", "") != want {
			t.Errorf("%d: %v\n%s\nwant\n%s", n, err, out, want)
		}
	}
}
