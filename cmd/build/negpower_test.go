package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// 2^-3 IS AN EIGHTH (ADR 0332): the power goes over from ℕ to ℤ where its base has an inverse, and every number but 0 has one in ℚ. It is a number where both are known as the program is read or staged.
func TestAPowerOfANegativeNumber(t *testing.T) {
	planted.Beside(t)
	say := func(x string) string {
		return "use io\nuse num\npub k = 3\nexport fn main() () { io.print_line(num.decimal(" + x + ", 4)) }\n"
	}
	eighth := say("2^-3")
	for _, c := range []struct{ what, src, want string }{
		{"written", eighth, "0.1250"},
		{"of a negative one", say("(-2)^-3"), "-0.1250"},
		{"before its sign", say("-2^-2"), "-0.2500"},
		{"by a constant", say("2^(0 - k)"), "0.1250"},
		{"of one it is one", "use io\nexport fn main() () { io.print_int(1^-3 + (-1)^-2 - (-1)^-3) }\n", "3"},
		{"an end of a set", "use io\nset U = set { x ∈ F64 : 0 <= x && x < 2^-3 }\nfn g(x ∈ U) (Int) { if x > 0 { 1 } else { 0 } }\nexport fn main() () { io.print_int(g(0.0625)) }\n", "1"},
		{"and outside it", "use io\nset U = set { x ∈ F64 : 0 <= x && x < 2^-3 }\nfn g(x ∈ U) (Int) { if x > 0 { 1 } else { 0 } }\nexport fn main() () { io.print_int(g(0.125)) }\n", "!0.125 is not in it"},
		{"no integer", "fn f(n ∈ 0..9) (Int) { 2^-1 + n }\nexport fn main() () { ignore(f(3)) }\n", "!but Int is required here"},
		{"nothing has the inverse of nothing", "use io\nexport fn main() () { io.print_int(0^-1) }\n", "!`^` requires n >= 0"},
		{"one known when it runs", "use io\nuse os\nfn f(n ∈ 0..9) (Int) { 2^-n }\nexport fn main() () { io.print_int(f(len(os.Args()) % 9)) }\n", "!`^` requires 0 - n >= 0"},
	} {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, "go") })
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &core.PlantNegativePowerUnread, eighth, "0.1250", "go")
}
