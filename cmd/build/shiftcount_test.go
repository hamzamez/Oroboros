package build

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A QUOTIENT BY 2^k IS ITS SHIFT ONLY WHERE THE HOST'S COUNT IS k (ir/shift.go; shiftcount-2026-12-13): JavaScript reads a count modulo 32, and `m / 2^32` at m ∈ 0..2^31-1 was
// `m >> 32`, which is m. Every power at the ends of four sets, the integers' own answers the oracle.
func TestAQuotientByAPowerPastTheShift(t *testing.T) {
	sets := []struct {
		set string
		at  []int64
	}{
		{"0..2^31-1", []int64{0, 1, 7, 1<<31 - 1}},
		{"0..2^32-1", []int64{0, 5, 1 << 31, 1<<32 - 1}},
		{"-2^31..2^31-1", []int64{-1 << 31, -1, 3, 1<<31 - 1}},
		{"0..2^53-1", []int64{0, 9, 1 << 40, 1<<53 - 1}},
	}
	var src strings.Builder
	var want, calls []string
	src.WriteString("use io\n")
	for i, s := range sets {
		// each set's numbers read out of a table, so that what is known of one while compiling is the set
		var prints, ats []string
		rows := make([][]string, len(s.at))
		for j := 0; j < 52; j += 13 { // thirteen powers a line, each weighted so that no two wrong answers cancel
			for _, op := range []string{"/", "%"} {
				var e []string
				for n := 0; n < 13; n++ {
					e = append(e, fmt.Sprintf("(m %s 2^%d) * %d", op, j+n+1, 2*n+1))
				}
				prints = append(prints, "ignore(io.print_int("+strings.Join(e, " + ")+"))")
				for a, at := range s.at {
					total := new(big.Int)
					for n := 0; n < 13; n++ {
						c := new(big.Int).Lsh(big.NewInt(1), uint(j+n+1))
						q, r := new(big.Int).QuoRem(big.NewInt(at), c, new(big.Int))
						if op == "%" {
							q = r
						}
						total.Add(total, q.Mul(q, big.NewInt(int64(2*n+1))))
					}
					rows[a] = append(rows[a], total.String())
				}
			}
		}
		for a, at := range s.at {
			ats = append(ats, fmt.Sprint(at))
			want = append(want, rows[a]...)
		}
		fmt.Fprintf(&src, "fn f%d(m ∈ %s) () { %s }\n", i, s.set, strings.Join(prints, "; "))
		calls = append(calls, fmt.Sprintf("t%d = array { %s }; loop j = 0 { j > %d -> (); else -> { f%d(t%d[j]); again(j + 1) } }", i, strings.Join(ats, ", "), len(s.at)-1, i, i))
	}
	program := src.String() + "export fn main() () { " + strings.Join(calls, "; ") + " }\n"
	for _, target := range []string{"browser", "go", "windows"} {
		got, err := runOn(t, program, target)
		if fs := strings.Fields(got); err != nil || strings.Join(fs, " ") != strings.Join(want, " ") {
			t.Errorf("%s: %v\ngot  %v\nwant %v", target, err, fs, want)
		}
	}
	ir.PlantShiftPastTheWidth = true
	got, err := runOn(t, program, "browser")
	ir.PlantShiftPastTheWidth = false
	if err != nil || strings.Join(strings.Fields(got), " ") == strings.Join(want, " ") {
		t.Errorf("planted: a count past 31 should answer wrong on the browser: %v", err)
	}
}
