package build

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A KIND OF CHARACTER IS ITS NUMBERS (next/chars): each of 0 to 300 asked what it is, as Go's numbers say, and what a digit counts found back from its character.
const charsProgram = `use next/chars
use io
fn one(b) (String) { if b { "y" } else { "n" } }
export fn main() {
    loop i = 0, c = OFF {
        i >= 301 -> ()
        else -> { ignore(io.print_line(decimal(i) ++ " " ++ one(chars.digit(c)) ++ one(chars.small(c)) ++ one(chars.capital(c)) ++ one(chars.letter(c)) ++ one(chars.blank(c)) ++ " " ++
                decimal(chars.lower(c)) ++ " " ++ decimal(chars.upper(c)) ++ " " ++ decimal(chars.value(c)))); again(i + 1, c + 1) }
    }
    loop v = 0, s = "" { v > 35 -> ignore(io.print_line(s)); else -> again(v + 1, s ++ string_of(chars.digit_of(v))) }
}
`

func TestAKindOfCharacterIsItsNumbers(t *testing.T) {
	planted.Beside(t)
	yes := func(b bool) string {
		if b {
			return "y"
		}
		return "n"
	}
	var want strings.Builder
	for c := range 301 {
		is := func(s string) bool { return c < 128 && strings.IndexByte(s, byte(c)) >= 0 }
		const small, capital = "abcdefghijklmnopqrstuvwxyz", "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		lower, upper, value := c, c, 36
		if is(capital) {
			lower += 32
		}
		if is(small) {
			upper -= 32
		}
		if i := strings.IndexByte("0123456789"+small, byte(lower%256)); c < 128 && i >= 0 {
			value = i
		}
		fmt.Fprintf(&want, "%d %s%s%s%s%s %d %d %d\n", c, yes(is("0123456789")), yes(is(small)), yes(is(capital)), yes(is(small+capital)), yes(is("\t\n\v\f\r ")), lower, upper, value)
	}
	want.WriteString("0123456789abcdefghijklmnopqrstuvwxyz\n")
	// 0, which no compiler knows to be 0
	src := strings.ReplaceAll(charsProgram, "OFF", "(if time.unix() < 0 { 1 } else { 0 })")
	src = strings.Replace(src, "use io\n", "use io\nuse time\n", 1)
	relateHolds(t, src, want.String(), "chars.oro",
		[2]string{"ensure r ⇔ c == 32 || 9 <= c && c <= 13 { c == 32 || 9 <= c && c <= 13 }", "ensure r ⇔ c == 32 || 9 <= c && c <= 12 { c == 32 || 9 <= c && c <= 12 }"},
		[2]string{"ensure (capital(c) ⇒ r == c + 32) && (!capital(c) ⇒ r == c) { if capital(c) { c + 32 } else { c } }", "ensure (capital(c) ⇒ r == c + 31) && (!capital(c) ⇒ r == c) { if capital(c) { c + 31 } else { c } }"})
}

// A UNIT IS A SET (next/units; hamza, 2026-12-26): a header says what a number is a number of, a unit no name is given to among them, and what is of another is refused where it is given and where it is answered.
func TestAUnitIsAParametersSet(t *testing.T) {
	t.Parallel()
	src := func(body, arg string) string {
		return "use next/units\nuse num\nuse io\nuse time\nset Cents = set { m ÷ 100 : m ∈ 0..100000 }\nset Speed(S) = units.Of(S, 1, 0, -1)\n" +
			"fn walked(v ∈ Speed(0..10), t ∈ units.Seconds(Cents)) (units.Metres(set { m ÷ 100 : m ∈ 0..1000000 })) { " + body + " }\n" +
			"export fn main() { n = if time.unix() < 0 { 4 } else { 3 }; ignore(io.print_line(num.decimal(walked(units.of(n, 1, 0, -1), " + arg + ").v, 2))) }\n"
	}
	good, seconds := "units.times(v, t)", "units.seconds(5 ÷ 2)"
	answersOn(t, src(good, seconds), "7.50", "go", "windows", "browser")
	answersOn(t, src(good, "units.metres(5 ÷ 2)"), "!walked requires t.m == 0", "go")
	answersOn(t, src("units.over(v, units.seconds(1))", seconds), "!result.s == 0", "go")
	answersOn(t, src("units.plus(v, t)", seconds), "!alike", "go")
}
