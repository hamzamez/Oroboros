package build

import "strings"

// wordText is a number's text written by a program, digit by digit, as windows' io.print_int was until it was the language's `decimal` (ADR 0234): its arm above the words, its arm for
// the least word, and a field of twenty digits for the rest, each digit computed on a word. `decimal` takes an integer of any size and asks nothing of it, so a fault that loses what is
// known of a word is seen through a reader that asks, and this is one.
const wordText = `fn show(n ∈ Int) {
    case {
        n < -9223372036854775808 -> ignore(io.print_line(decimal(n)))
        n > 9223372036854775807 && n / 2 > 9223372036854775807 -> ignore(io.print_line(decimal(n)))
        n < -9223372036854775807 -> ignore(io.print_line("-9223372036854775808"))
        else -> {
            (b, start) = {
                var b := array { 48 : _ ∈ 0..21 }
                loop m = if n < 0 { 0 - n } else { n }, k = 0, p = 20 {
                    k > 19 && m > 0 -> (b, 0 - 1)
                    k > 19 && n < 0 -> { b[p] := 45; (b, p) }
                    k > 19 -> (b, p + 1)
                    else -> { b[21 - k] := 48 + m % 10; again(m / 10, k + 1, if m > 0 { 20 - k } else { p }) }
                }
            }
            if start < 0 || start > 21 { abandon("more than 20 digits") } else { ignore(io.print_line(ascii(b, start, 22 - start))) }
        }
    }
}
`

// byDigits is src printing each number by wordText.
func byDigits(src string) string {
	if !strings.Contains("\n"+src, "\nuse io\n") {
		i := strings.Index("\n"+src, "\nuse ")
		src = src[:i] + "use io\n" + src[i:]
	}
	i := strings.Index("\n"+src, "\nuse io\n") + len("use io\n")
	for strings.HasPrefix(src[i:], "use ") {
		i += strings.Index(src[i:], "\n") + 1
	}
	return src[:i] + wordText + strings.NewReplacer("io.print_int(", "show(", "print.print_int(", "show(").Replace(src[i:])
}
