package build

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT THE LIBRARY READS OF A TEXT (libtext-2026-12-26), each held on random values to Go's answer, or to its own law where Go has no such function, by one program that works on Go, on Windows and in a page. A fault is one line of the library changed in a copy of it.

// lehmer is the generator the programs here draw from: `next` of drawing.
func lehmer(s int64) int64 { return max(1, s*48271%2147483647) }

// seen plants each fault in a copy of the library, one line of a file changed, and asks that src's answer on Go is another or none.
func seen(t *testing.T, src, want, file string, faults ...[2]string) {
	t.Helper()
	if !planted.Due(t) {
		return
	}
	for _, f := range faults {
		if got := relateRun(t, changedLibrary(t, file, f[0], f[1]), src, "go"); got == want {
			t.Errorf("%s: with %q for %q nothing is seen", file, f[1], f[0])
		} else {
			t.Logf("%q for %q: %s", f[1], f[0], firstDifference(got, want))
		}
	}
}

// A NUMBER READ IS THE NUMBER WRITTEN: every numeral of the set, its ends with them, and texts that are nearly numerals, a digit too many, a sign, a point, a letter, are read as Go's big.Int reads them and refused where it or the set does.
const readProgram = `use int
use num
use io
` + drawing + `
fn piece(k ∈ 0..15) (String) { case k { 10 -> "-"; 11 -> "."; 12 -> "+"; 13 -> "a"; 14 -> " "; 15 -> "é"; _ -> decimal(k) } }
fn said(o) (String) { case o { 'some(n) -> decimal(n); 'none -> "none" } }
fn told(s ∈ String) {
    b = utf8_encode(s)
    ignore(io.print_line(s ++ "|" ++ said(int.read(s, 0..65535)) ++ "|" ++ said(int.read(s, -9007199254740991..9007199254740990)) ++ "|" ++ said(int.read(s, -20..-3)) ++ "|" ++ said(num.scaled(s, 2, -99999..123456)) ++
        "|" ++ (if len(b) > 1 { said(int.read_in(b, 1, int.digits_end(b, 1), 0..999)) } else { "" })))
}
export fn main() {
    told("")
    told("65535"); told("65536"); told("99999"); told("9007199254740990"); told("9007199254740991"); told("-9007199254740991"); told("-9007199254740992")
    told("90071992547409900"); told("18446744073709551616"); told("-3"); told("-2"); told("-20"); told("-21"); told("1234.56"); told("1234.57"); told("-999.99"); told("-1000"); told("-0"); told("000000000000000000000000000007")
    loop i = 0, s = SEED invariant 0 <= i {
        i >= 700 -> ()
        else -> {
            // so many pieces, and most of them digits
            (t, z) = loop j = 0, t = "", z = next(s) invariant 0 <= j { j >= s / 64 % 7 -> (t, z); else -> { y = next(z); again(j + 1, t ++ piece(if z / 64 % 4 > 0 { y / 64 % 10 } else { y / 64 % 16 }), next(y)) } }
            told(if i % 4 == 0 { "-" ++ t } else if i % 4 == 1 { decimal(z / 64 % 70000) } else if i % 4 == 2 { num.decimal((z / 64 % 200000 - 100000) * 0.01, 2) } else { t })
            again(i + 1, next(z))
        }
    }
}
`

func TestANumberIsReadAsItWasWritten(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	whole, point := regexp.MustCompile(`^-?[0-9]+$`), regexp.MustCompile(`^(-?[0-9]+)(?:\.([0-9]{1,2}))?$`)
	in := func(s string, lo, hi int64) string {
		n, ok := new(big.Int).SetString(s, 10)
		if !whole.MatchString(s) || !ok || lo >= 0 && s[0] == '-' || n.Cmp(big.NewInt(lo)) < 0 || n.Cmp(big.NewInt(hi)) > 0 {
			return "none"
		}
		return n.String()
	}
	scaled := func(s string) string {
		m := point.FindStringSubmatch(s)
		if m == nil {
			return "none"
		}
		return in(m[1]+(m[2] + "00")[:2], -99999, 123456)
	}
	var want strings.Builder
	numerals := 0
	told := func(s string) {
		after := ""
		if len(s) > 1 {
			e := 1
			for e < len(s) && '0' <= s[e] && s[e] <= '9' {
				e++
			}
			after = in(s[1:e], 0, 999)
		}
		if in(s, -9007199254740991, 9007199254740990) != "none" {
			numerals++
		}
		fmt.Fprintf(&want, "%s|%s|%s|%s|%s|%s\n", s, in(s, 0, 65535), in(s, -9007199254740991, 9007199254740990), in(s, -20, -3), scaled(s), after)
	}
	for _, s := range strings.Split(",65535,65536,99999,9007199254740990,9007199254740991,-9007199254740991,-9007199254740992,90071992547409900,18446744073709551616,-3,-2,-20,-21,1234.56,1234.57,-999.99,-1000,-0,000000000000000000000000000007", ",") {
		told(s)
	}
	piece := []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "-", ".", "+", "a", " ", "é"}
	s := seed
	for i := range 700 {
		z, u := lehmer(s), ""
		for range s / 64 % 7 {
			y := lehmer(z)
			if z/64%4 > 0 {
				u += piece[y/64%10]
			} else {
				u += piece[y/64%16]
			}
			z = lehmer(y)
		}
		switch i % 4 {
		case 0:
			u = "-" + u
		case 1:
			u = fmt.Sprint(z / 64 % 70000)
		case 2:
			n := z/64%200000 - 100000
			sign := ""
			if n < 0 {
				sign, n = "-", -n
			}
			u = fmt.Sprintf("%s%d.%02d", sign, n/100, n%100)
		}
		told(u)
		s = lehmer(z)
	}
	if numerals < 200 {
		t.Fatalf("from %d only %d texts are numerals", seed, numerals)
	}
	src := strings.ReplaceAll(readProgram, "SEED", fmt.Sprint(seed))
	relateHolds(t, src, want.String(), "../int.oro",
		[2]string{"n > top / 10 || (n == top / 10 && d > top % 10)", "n > top / 10 || (n == top / 10 && d >= top % 10)"},
		[2]string{"d < 0 || d > 9 || n > top", "d < 0 || d > 8 || n > top"},
		[2]string{"if a >= h { 'none } else {\n        loop i = a, n = 0", "if a > h { 'none } else {\n        loop i = a, n = 0"},
		[2]string{"if n < lo { 'none }", "if n <= lo { 'none }"})
	seen(t, src, want.String(), "../num.oro",
		[2]string{"if i == from || places == 0", "if i == from"},
		[2]string{"places < 0 && i > from", "places < 0"},
		[2]string{"places == k ||", "places > k ||"})
}

// WHAT IS READ IS IN THE SET IT WAS READ IN, and is what the digits say: a caller knows both, and one off is refused.
func TestWhatIsReadIsInItsSet(t *testing.T) {
	t.Parallel()
	src := `use int
use io
use time
fn half(s ∈ String) (r ∈ 0..500) { case int.read(s, 0..1000) { 'some(n) -> n / 2; 'none -> 0 } }
fn two(b ∈ Array(0..255)) (r ∈ Int) where len(b) == 2 && b[0] == 52 && b[1] == 50 ensure r == 42 || r == -1 {
    assert int.said(b, 0, 0) == 0
    assert int.said(b, 0, 1) == 4
    case int.read_in(b, 0, 2, 0..99) { 'some(n) -> n; 'none -> -1 }
}
export fn main() { ignore(io.print_line(decimal(half(decimal(time.now() mod 2 + 84))) ++ " " ++ decimal(two(array { 52, 50 })))) }
`
	for _, target := range codecTargets() {
		if got, err := runOnMayFail(t, src, target); err != nil || got != "42 42" {
			t.Errorf("%s: %v, %q", target, err, got)
		}
	}
	refusedWith(t, "half of a thousand below 500", strings.Replace(src, "0..500)", "0..499)", 1), nil, "<= 499")
	refusedWith(t, "42 is 43", strings.Replace(src, "r == 42", "r == 43", 1), nil, "does not establish")
}

// A TEXT'S PARTS ARE WHAT GO'S strings SAYS THEY ARE: trimmed of ASCII's blanks, what it begins and ends with, its small letters, and what `inner` finds taken out by `part`; of texts of blanks, letters of one, two and four bytes, and halves alike.
const partsProgram = `use next/texts
use io
` + drawing + `
fn piece(k ∈ 0..12) (String) { case k { 0 -> " "; 1 -> "\t"; 2 -> "\n"; 3 -> "\r"; 4 -> "\u{A0}"; 5 -> "é"; 6 -> "è"; 7 -> "𝄞"; 8 -> "Z"; 9 -> "A"; 10 -> "z"; 11 -> "@["; _ -> "a" } }
// the bytes as a line, for a text here has ends of lines in it
fn shown(s) (String) { b = utf8_encode(s); loop i = 0, w = "" { i >= len(b) -> w; else -> again(i + 1, w ++ decimal(b[i]) ++ ".") } }
fn yes(q) (String) { if q { "y" } else { "n" } }
fn made(s0, n) { loop j = 0, t = "", z = s0 invariant 0 <= j { j >= n -> (t, z); else -> { y = next(z); again(j + 1, t ++ piece(y / 64 % 13), y) } } }
export fn main() {
    loop i = 0, s = SEED invariant 0 <= i {
        i >= 500 -> ()
        else -> {
            a = next(s)
            (t, b) = made(a, a / 64 % 6)
            (p, c) = made(b, b / 64 % 3)
            u = if i % 3 == 0 { p ++ t } else if i % 3 == 1 { t ++ p } else { t }
            w = utf8_encode(u)
            (lo, hi) = texts.inner(w)
            ignore(io.print_line(shown(texts.trimmed(u)) ++ " " ++ shown(texts.small(u)) ++ " " ++ shown(texts.part(w, lo, len(w))) ++ " " ++ yes(texts.begins(u, p)) ++ yes(texts.ends(u, p)) ++ yes(texts.begins(p, u)) ++ yes(texts.ends(p, u))))
            again(i + 1, next(c))
        }
    }
}
`

func TestATextsPartsAreGos(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	piece := []string{" ", "\t", "\n", "\r", "\u00a0", "é", "è", "𝄞", "Z", "A", "z", "@[", "a"}
	made := func(z, n int64) (string, int64) {
		s := ""
		for range n {
			z = lehmer(z)
			s += piece[z/64%13]
		}
		return s, z
	}
	shown := func(s string) (w string) {
		for i := range len(s) {
			w += fmt.Sprint(s[i]) + "."
		}
		return w
	}
	yes := func(q bool) string {
		if q {
			return "y"
		}
		return "n"
	}
	const blanks = "\t\n\v\f\r "
	small := strings.NewReplacer("A", "a", "Z", "z")
	var want strings.Builder
	s := seed
	for i := range 500 {
		a := lehmer(s)
		u, b := made(a, a/64%6)
		p, c := made(b, b/64%3)
		switch i % 3 {
		case 0:
			u = p + u
		case 1:
			u += p
		}
		fmt.Fprintf(&want, "%s %s %s %s\n", shown(strings.Trim(u, blanks)), shown(small.Replace(u)), shown(strings.TrimLeft(u, blanks)),
			yes(strings.HasPrefix(u, p))+yes(strings.HasSuffix(u, p))+yes(strings.HasPrefix(p, u))+yes(strings.HasSuffix(p, u)))
		s = lehmer(c)
	}
	src := strings.ReplaceAll(partsProgram, "SEED", fmt.Sprint(seed))
	relateHolds(t, src, want.String(), "texts.oro",
		[2]string{"c == 32 || 9 <= c && c <= 13 { c == 32 || 9 <= c && c <= 13 }", "c == 32 || 9 <= c && c <= 12 { c == 32 || 9 <= c && c <= 12 }"},
		[2]string{"65 <= b[i] && b[i] <= 90", "65 <= b[i] && b[i] < 90"},
		[2]string{"{ s } else { part(b, a, h) }", "{ s } else { part(b, a, len(b)) }"},
		[2]string{"{ host.ends(s, p) }", "{ host.begins(s, p) }"})
	if !planted.Due(t) {
		return
	}
	// Windows' cell is a loop of its own
	lib := changedLibrary(t, "texts/windows.oro", "at(a, b, len(a) - len(b))", "at(a, b, 0)")
	if relateRun(t, lib, src, "windows") == want.String() {
		t.Error("an end looked for at the beginning on Windows is not seen")
	}
}
