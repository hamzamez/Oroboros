package planted

import (
	"math/rand"
	"strconv"
)

// Asked is the body of a random function of a in set, b in 0..2^bits and m in 0..6, whose integers are of any size in between and of which few bits are asked (ADR 0257): products, sums, shifts, bit operations and residues, in loops and in arms.
func Asked(r *rand.Rand, bits string) (set, body string) {
	pick := func(xs ...string) string { return xs[r.Intn(len(xs))] }
	var e func(d int, vs []string) string
	e = func(d int, vs []string) string {
		if d == 0 || r.Intn(6) == 0 {
			if r.Intn(4) == 0 {
				return pick("3", "1103515245", "12345", "(2^40 + 1)", "255")
			}
			return vs[r.Intn(len(vs))]
		}
		a := e(d-1, vs)
		switch r.Intn(14) {
		case 0, 1, 2:
			return "(" + a + pick(" + ", " + ", " - ") + e(d-1, vs) + ")"
		case 3, 4, 5:
			return "(" + a + " * " + e(d-1, vs) + ")"
		case 6:
			return "(" + a + " & " + pick("255", "(2^20 - 1)", e(d-1, vs)) + ")"
		case 7, 8:
			return "(" + a + pick(" ⊕ ", " | ") + e(d-1, vs) + ")"
		case 9:
			return "(" + a + " << " + pick("3", "17") + ")"
		case 10, 11:
			return "(" + a + " >> " + pick("2", "13", "40") + ")"
		case 12:
			return "((" + a + " mod 2^90) / 2^" + pick("3", "20") + ")"
		}
		return "(" + a + " mod 2^" + pick("8", "33", "64", "70") + ")"
	}
	vs := []string{"a", "b"}
	for k := r.Intn(3); k >= 0; k-- {
		x := "x" + strconv.Itoa(len(vs))
		switch r.Intn(4) {
		case 0:
			body += x + " = if (" + e(1, vs) + " mod 4) < 2 { " + e(2, vs) + " } else { " + e(2, vs) + " }; "
		case 1, 2:
			in := append(append([]string{}, vs...), "s", "i")
			body += x + " = loop s = " + e(1, vs) + ", i = 0 { i >= m -> s; else -> again(" + e(3, in) + ", i + 1) }; "
		default:
			body += x + " = " + e(3, vs) + "; "
		}
		vs = append(vs, x)
	}
	x := vs[len(vs)-1]
	return pick("0..2^"+bits, "-2^"+bits+"..2^"+bits, "0..1000"), body +
		pick(x+" mod 2^32", "("+x+" >> 8) mod 2^16", x+" mod 2", "("+x+" & 4095)", "("+x+" mod 2^40) / 3")
}
